package external

import (
	"archive/zip"
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gomods/athens/pkg/storage/mem"
)

// TestSaveAcceptsLargeModules guards against capping the .save request body
// below the zip.MaxZipFile limit that x/mod/zip enforces on mod.zip itself.
// See https://github.com/gomods/athens/issues/2198.
func TestSaveAcceptsLargeModules(t *testing.T) {
	strg, err := mem.NewStorage()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewServer(strg))
	defer srv.Close()

	const targetSize = 2 << 20 // larger than the old 1 MiB body cap
	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	// Store keeps the payload uncompressed: a deflate stream of zero bytes
	// would shrink the zip below the old 1 MiB cap and make the test pass
	// against the bug.
	entry, err := zw.CreateHeader(&zip.FileHeader{
		Name:   "big.txt",
		Method: zip.Store,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(make([]byte, targetSize)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for name, data := range map[string][]byte{
		"mod.info": []byte("123"),
		"mod.mod":  []byte("module example.com/big\n"),
		"mod.zip":  zipBuf.Bytes(),
	} {
		part, err := mw.CreateFormFile(name, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}

	url := fmt.Sprintf("%s/github.com/gomods/athens/@v/big.save", srv.URL)
	req, err := http.NewRequest(http.MethodPost, url, &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("POST .save returned %d, want 200. Body: %s", res.StatusCode, mustReadAll(res.Body))
	}
}

func mustReadAll(r interface{ Read([]byte) (int, error) }) string {
	var b bytes.Buffer
	for {
		buf := make([]byte, 512)
		n, err := r.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return b.String()
}
