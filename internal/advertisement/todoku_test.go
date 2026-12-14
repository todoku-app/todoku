package advertisement

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
)

// todoku: 標準では、本家のお知らせ・広告を読みに行かない。
func TestTodokuDoesNotFetchUpstreamAds(t *testing.T) {
	if SourceURL != "" {
		t.Fatalf("SourceURL must be empty, got %q", SourceURL)
	}
	called := false
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		called = true
		return nil, http.ErrHandlerTimeout
	})}
	ads := New([]byte(`{"version":1,"ads":[]}`)).Get(context.Background(), filepath.Join(t.TempDir(), "ads.json"), client)
	if called || len(ads) != 0 {
		t.Fatalf("fetched=%v ads=%d", called, len(ads))
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
