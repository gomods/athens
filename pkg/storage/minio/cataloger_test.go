package minio

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/gomods/athens/pkg/config"
	"github.com/gomods/athens/pkg/paths"
	minio "github.com/minio/minio-go/v6"
	"github.com/stretchr/testify/require"
)

// TestCatalogPagination ensures that Catalog can walk a bucket that holds more
// objects than fit in one ListObjectsV2 response, both within a single call and
// across calls that resume from the returned token.
func TestCatalogPagination(t *testing.T) {
	const (
		// listLimit is the maximum number of keys S3 returns per response.
		listLimit  = 1000
		numModules = listLimit + 100
	)
	s := getCatalogStorage(t)

	put := func(key string) {
		_, err := s.minioClient.PutObject(s.bucketName, key, bytes.NewReader([]byte("{}")), 2, minio.PutObjectOptions{})
		require.NoError(t, err)
	}
	// These sort first and fill the whole first response with keys that are
	// not .info files.
	for i := range listLimit + 1 {
		put(fmt.Sprintf("a.example/incomplete/v1.0.%04d/go.mod", i))
	}
	want := make([]paths.AllPathParams, 0, numModules)
	for i := range numModules {
		version := fmt.Sprintf("v1.0.%04d", i)
		put(fmt.Sprintf("b.example/mod/%s/%s.info", version, version))
		want = append(want, paths.AllPathParams{Module: "b.example/mod", Version: version})
	}

	for _, pageSize := range []int{99, listLimit, numModules, numModules + 1} {
		t.Run(fmt.Sprintf("page size %d", pageSize), func(t *testing.T) {
			got := make([]paths.AllPathParams, 0, numModules)
			token := ""
			for range numModules/pageSize + 2 {
				res, next, err := s.Catalog(t.Context(), token, pageSize)
				require.NoError(t, err)
				require.LessOrEqual(t, len(res), pageSize)
				got = append(got, res...)
				token = next
				if token == "" {
					break
				}
			}
			require.Empty(t, token, "catalog did not reach the end")
			require.Equal(t, want, got)
		})
	}
}

// getCatalogStorage returns a storage with its own bucket, which is emptied and
// removed when the test ends.
func getCatalogStorage(t *testing.T) *storageImpl {
	t.Helper()
	endpoint := TrimHTTP(os.Getenv("ATHENS_MINIO_ENDPOINT"))
	if endpoint == "" {
		t.SkipNow()
	}

	backend, err := NewStorage(&config.MinioConfig{
		Endpoint: endpoint,
		Key:      "minio",
		Secret:   "minio123",
		Bucket:   "gomods-catalog",
	}, config.GetTimeoutDuration(300))
	require.NoError(t, err)
	s := backend.(*storageImpl)

	t.Cleanup(func() {
		done := make(chan struct{})
		defer close(done)
		for object := range s.minioClient.ListObjectsV2(s.bucketName, "", true, done) {
			require.NoError(t, object.Err)
			require.NoError(t, s.minioClient.RemoveObject(s.bucketName, object.Key))
		}
		require.NoError(t, s.minioClient.RemoveBucket(s.bucketName))
	})
	return s
}
