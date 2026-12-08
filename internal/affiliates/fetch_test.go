package affiliates

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchPageHTMLOnce_userAgentFallback(t *testing.T) {
	const ogImage = `https://down-ph.img.susercontent.com/file/ph-test-fallback-image`
	page := `<!DOCTYPE html><html><head><meta property="og:image" content="` + ogImage + `"/></head></html>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua := r.Header.Get("User-Agent")
		if strings.Contains(ua, "facebookexternalhit") {
			http.Error(w, "blocked", http.StatusForbidden)
			return
		}
		if ua == "WhatsApp/2.0" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(page))
			return
		}
		http.Error(w, "unexpected ua", http.StatusBadRequest)
	}))
	defer srv.Close()

	old := fetchClient
	fetchClient = srv.Client()
	t.Cleanup(func() { fetchClient = old })

	html, err := fetchPageHTMLOnce(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("fetchPageHTMLOnce: %v", err)
	}
	thumb := extractMetaImage(html)
	if thumb != ogImage {
		t.Fatalf("extractMetaImage got %q want %q", thumb, ogImage)
	}
}

func TestFetchThumbnailFromProductURL_batchCSVSample(t *testing.T) {
	if testing.Short() {
		t.Skip("live Shopee fetch")
	}
	// First product from BatchProductLinks20261208215525 CSV (viki mall fan).
	const productURL = "https://shopee.ph/product/1031217642/24337452583"
	thumb, err := FetchThumbnailFromProductURL(context.Background(), productURL)
	if err != nil {
		t.Fatalf("FetchThumbnailFromProductURL: %v", err)
	}
	if thumb == "" {
		t.Fatal("expected non-empty thumbnail URL")
	}
	if !strings.Contains(thumb, "susercontent.com/file/") {
		t.Fatalf("unexpected thumbnail URL: %s", thumb)
	}
}
