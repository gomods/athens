package azureblob

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestWithSASToken(t *testing.T) {
	base, err := url.Parse("https://acct.blob.core.windows.net")
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"sv=2022-11-02&sig=abc", "?sv=2022-11-02&sig=abc"} {
		got := WithSASToken(base, token)
		if got.RawQuery != "sv=2022-11-02&sig=abc" {
			t.Errorf("token %q: got query %q", token, got.RawQuery)
		}
	}
	if base.RawQuery != "" {
		t.Errorf("base URL was modified: %q", base.RawQuery)
	}
}

func TestSASTokenIsSentWithRequests(t *testing.T) {
	var gotQuery, gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	cl, err := newBlobStoreClient(u, "acct", "", "?sv=2022-11-02&sig=abc", "", "", "container")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := cl.BlobExists(t.Context(), "some/blob")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected blob to exist")
	}
	if gotPath != "/container/some/blob" {
		t.Errorf("unexpected path %q", gotPath)
	}
	q, err := url.ParseQuery(gotQuery)
	if err != nil {
		t.Fatal(err)
	}
	if q.Get("sv") != "2022-11-02" || q.Get("sig") != "abc" {
		t.Errorf("SAS token missing from request query: %q", gotQuery)
	}
	if gotAuth != "" {
		t.Errorf("expected no Authorization header with a SAS token, got %q", gotAuth)
	}
}
