package widgets

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newsWith(n int) *news {
	w := newNews(Options{}).(*news)
	for i := range n {
		w.items = append(w.items, story{title: fmt.Sprintf("story %d", i), source: "src"})
	}
	return w
}

func TestNewsPaging(t *testing.T) {
	ctx := context.Background()
	w := newsWith(30) // 40x9 box: 4 stories a page, 8 pages
	header := func() string { return w.Draw(40, 9, nil)[0] }
	if h := header(); !strings.Contains(h, "1/8") || !strings.Contains(h, "germ-widget:next") || !strings.Contains(h, "germ-widget:prev") {
		t.Fatalf("header = %q, want page 1/8 with arrows", h)
	}
	w.Click(ctx, "next")
	if h := header(); !strings.Contains(h, "2/8") {
		t.Fatalf("after next: %q", h)
	}
	w.Type(ctx, []byte("\x1b[D"))
	w.Type(ctx, []byte("\x1b[A")) // wheel up: wraps to the last page
	if h := header(); !strings.Contains(h, "8/8") {
		t.Fatalf("after two back: %q", h)
	}
	w.Type(ctx, []byte("\x1b[B"))
	if h := header(); !strings.Contains(h, "1/8") {
		t.Fatalf("after wheel down: %q", h)
	}
	// Turning a page by hand holds it past the rotation period...
	if !w.turn.After(time.Now().Add(newsRotate)) {
		t.Fatalf("turn %v not held", w.turn)
	}
	// ...then it rotates again.
	w.turn = time.Now().Add(-time.Second)
	if h := header(); !strings.Contains(h, "2/8") {
		t.Fatalf("after rotation: %q", h)
	}
}

func TestNewsOnePageNoArrows(t *testing.T) {
	w := newsWith(2)
	if h := w.Draw(40, 20, nil)[0]; strings.Contains(h, "germ-widget:") {
		t.Fatalf("single page shows arrows: %q", h)
	}
}

// Feeds are fetched at once: two slow feeds take as long as one.
func TestNewsFetchesFeedsInParallel(t *testing.T) {
	feed := func(name string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(300 * time.Millisecond)
			fmt.Fprintf(w, `<rss><channel><title>%s</title><item><title>%s story</title><link>http://x/%s</link></item></channel></rss>`, name, name, name)
		}))
	}
	a, b := feed("Alpha"), feed("Beta")
	defer a.Close()
	defer b.Close()
	w := newNews(Options{"feeds": a.URL + "," + b.URL}).(*news)
	start := time.Now()
	if err := w.Update(context.Background()); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 550*time.Millisecond {
		t.Errorf("Update took %v: feeds fetched one after another?", d)
	}
	if len(w.items) != 2 {
		t.Fatalf("items = %+v, want one from each feed", w.items)
	}
}
