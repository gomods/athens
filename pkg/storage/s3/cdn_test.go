package s3

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gomods/athens/pkg/config"
	"github.com/gomods/athens/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCDNReadFallsBackToS3(t *testing.T) {
	const mod, ver = "example.com/module", "v1.0.0"
	const info = `{"Version":"v1.0.0"}`

	var mu sync.Mutex
	objects := make(map[string][]byte)
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.True(t, strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 "))
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if !assert.NoError(t, err) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			objects[r.URL.Path] = body
			w.Header().Set("ETag", `"test-object"`)
		case http.MethodGet:
			body, ok := objects[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
				return
			}
			_, _ = w.Write(body)
		default:
			t.Errorf("unexpected origin request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer origin.Close()

	for _, status := range []int{http.StatusNotFound, http.StatusForbidden, http.StatusBadGateway} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Empty(t, r.Header.Get("Authorization"))
				w.WriteHeader(status)
			}))
			defer cdn.Close()
			backend := newCDNTestStorage(t, origin.URL, cdn.URL)

			mu.Lock()
			clear(objects)
			mu.Unlock()
			_, err := backend.Info(t.Context(), mod, ver)
			require.True(t, errors.IsNotFoundErr(err), "expected origin not found, got %v", err)
			require.NoError(t, backend.Save(t.Context(), mod, ver, nil, bytes.NewBufferString("zip"), nil, []byte(info)))
			data, err := backend.Info(t.Context(), mod, ver)
			require.NoError(t, err)
			assert.Equal(t, info, string(data))
		})
	}
}

func TestCDNDoesNotGateS3Delete(t *testing.T) {
	const mod, ver = "example.com/module", "v1.0.0"
	var mu sync.Mutex
	objects := map[string]bool{
		"/test-bucket/example.com/module/@v/v1.0.0.info": true,
		"/test-bucket/example.com/module/@v/v1.0.0.mod":  true,
		"/test-bucket/example.com/module/@v/v1.0.0.zip":  true,
	}
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodHead:
			if !objects[r.URL.Path] {
				w.WriteHeader(http.StatusNotFound)
			}
		case http.MethodDelete:
			delete(objects, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected origin request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer origin.Close()
	cdn := httptest.NewServer(http.NotFoundHandler())
	defer cdn.Close()
	backend := newCDNTestStorage(t, origin.URL, cdn.URL)

	require.NoError(t, backend.Delete(t.Context(), mod, ver))
	mu.Lock()
	defer mu.Unlock()
	assert.Empty(t, objects)
}

func TestCDNHeaderTimeoutFallsBackToS3(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "origin info")
	}))
	defer origin.Close()
	cdn := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer cdn.Close()
	backend := newCDNTestStorage(t, origin.URL, cdn.URL)
	backend.timeout = 100 * time.Millisecond

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	data, err := backend.Info(ctx, "example.com/module", "v1.0.0")
	require.NoError(t, err)
	assert.Equal(t, "origin info", string(data))
}

func TestCDNZipStreamsAfterHeaderTimeout(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected origin request for a CDN hit")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer origin.Close()
	release := make(chan struct{})
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "3")
		w.WriteHeader(http.StatusOK)
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
			return
		}
		select {
		case <-release:
			_, _ = io.WriteString(w, "zip")
		case <-r.Context().Done():
		}
	}))
	defer cdn.Close()
	backend := newCDNTestStorage(t, origin.URL, cdn.URL)
	backend.timeout = 250 * time.Millisecond

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	body, err := backend.Zip(ctx, "example.com/module", "v1.0.0")
	require.NoError(t, err)
	defer body.Close()
	time.Sleep(2 * backend.timeout)
	close(release)
	data, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Equal(t, "zip", string(data))
}

func newCDNTestStorage(t *testing.T, originURL, cdnURL string) *Storage {
	t.Helper()
	backend, err := New(&config.S3Config{
		Bucket:         "test-bucket",
		Region:         "us-east-1",
		Key:            "test-key",
		Secret:         "test-secret",
		Endpoint:       originURL,
		CDNEndpoint:    cdnURL,
		ForcePathStyle: true,
	}, 30*time.Second)
	require.NoError(t, err)
	return backend
}
