package stash

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gomods/athens/pkg/config"
	s3storage "github.com/gomods/athens/pkg/storage/s3"
	"github.com/stretchr/testify/require"
)

func TestS3LockWaitingForCompleteCache(t *testing.T) {
	const mod, ver = "example.com/module", "v1.0.0"
	var lockWrites, lockDeletes, missingZip atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodHead && strings.Trim(r.URL.Path, "/") == "test-bucket":
			w.WriteHeader(http.StatusOK)
		case strings.HasPrefix(r.URL.Path, "/test-bucket/lock/"):
			switch r.Method {
			case http.MethodPut:
				lockWrites.Add(1)
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusPreconditionFailed)
				_, _ = w.Write([]byte("<Error><Code>PreconditionFailed</Code></Error>"))
			case http.MethodHead:
				w.Header().Set("ETag", `"other-writer"`)
				w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
			case http.MethodDelete:
				lockDeletes.Add(1)
				w.WriteHeader(http.StatusNoContent)
			default:
				t.Errorf("unexpected lock operation: %s", r.Method)
				w.WriteHeader(http.StatusBadRequest)
			}
		case r.Method == http.MethodHead && strings.HasPrefix(r.URL.Path, "/test-bucket/"+mod+"/@v/"+ver+"."):
			if strings.HasSuffix(r.URL.Path, ".zip") && lockWrites.Load() == 1 {
				missingZip.Add(1)
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected test S3 operation: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	conf := &config.S3Config{
		Key: "test", Secret: "test", Bucket: "test-bucket", Region: "us-east-1",
		Endpoint: server.URL, ForcePathStyle: true,
	}
	backend, err := s3storage.New(conf, time.Second)
	require.NoError(t, err)
	wrap, err := WithS3Lock(conf, &config.S3{TTL: 900, Timeout: 8, MaxRetries: 5}, backend)
	require.NoError(t, err)
	waiter := wrap(nil) // A waiter may not invoke a second fetch or write.
	got, err := waiter.Stash(t.Context(), mod, ver)
	require.NoError(t, err)
	require.Equal(t, ver, got)
	require.EqualValues(t, 1, missingZip.Load())
	require.EqualValues(t, 2, lockWrites.Load())
	require.Zero(t, lockDeletes.Load())
}
