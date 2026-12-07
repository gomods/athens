package actions

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gomods/athens/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/mod/sumdb/dirhash"
)

func TestValidateVerifyFlags(t *testing.T) {
	cases := []struct {
		name          string
		verifyStorage bool
		purge         bool
		wantErr       bool
	}{
		{"neither", false, false, false},
		{"verify only", true, false, false},
		{"verify and purge", true, true, false},
		{"purge without verify", false, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateVerifyFlags(tc.verifyStorage, tc.purge)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestRunVerifyUsesS3OriginWithCDNConfigured(t *testing.T) {
	const mod, ver = "example.com/module", "v1.0.0"
	const file, repaired = mod + "@" + ver + "/a.go", "package repaired\n"
	zipWithContents := func(content string) []byte {
		t.Helper()
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		f, err := zw.Create(file)
		require.NoError(t, err)
		_, err = io.WriteString(f, content)
		require.NoError(t, err)
		require.NoError(t, zw.Close())
		return buf.Bytes()
	}

	originZip := zipWithContents(repaired)
	staleZip := zipWithContents("package stale\n")
	canonical, err := dirhash.Hash1([]string{file}, func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(repaired)), nil
	})
	require.NoError(t, err)

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.True(t, strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 "))
		switch {
		case r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = io.WriteString(w, `<ListBucketResult><IsTruncated>false</IsTruncated>
				<Contents><Key>example.com/module/@v/v1.0.0.info</Key></Contents></ListBucketResult>`)
		case r.Method == http.MethodGet && r.URL.Path == "/test-bucket/example.com/module/@v/v1.0.0.zip":
			_, _ = w.Write(originZip)
		case r.Method == http.MethodHead:
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodDelete:
			t.Errorf("purge tried to delete a repaired object: %s", r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected S3 request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer origin.Close()

	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write(staleZip)
		}
	}))
	defer cdn.Close()

	sumDB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/lookup/"+mod+"@"+ver, r.URL.Path)
		_, _ = fmt.Fprintln(w, mod, ver, canonical)
	}))
	defer sumDB.Close()

	conf := &config.Config{
		TimeoutConf: config.TimeoutConf{Timeout: 30},
		StorageType: "s3",
		Storage: &config.Storage{S3: &config.S3Config{
			Bucket:         "test-bucket",
			Region:         "us-east-1",
			Key:            "test-key",
			Secret:         "test-secret",
			Endpoint:       origin.URL,
			CDNEndpoint:    cdn.URL,
			ForcePathStyle: true,
		}},
		SumDBs: []string{sumDB.URL},
	}
	var report bytes.Buffer
	require.NoError(t, RunVerify(conf, true, &report))
	assert.Contains(t, report.String(), "matched=1 mismatched=0 purged=0")
	assert.Equal(t, cdn.URL, conf.Storage.S3.CDNEndpoint)
}
