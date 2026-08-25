package httpreplay

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

type staticTripper struct {
	status int
	body   string
}

func (s staticTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: s.status,
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Header:     make(http.Header),
	}, nil
}

func TestBug03_RecorderFlushHonorsCancel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tape.jsonl")
	c, err := OpenCassette(Options{Name: "demo", StorePath: path})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	rec := NewRecorder(c, Options{RealTransport: staticTripper{status: 200, body: "ok"}})
	req, _ := http.NewRequest(http.MethodGet, "http://example.com/", nil)
	if _, err := rec.RoundTrip(req); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := rec.Flush(ctx); err == nil {
		t.Fatal("expected cancel error")
	}
}
