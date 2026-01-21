package httpcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Тестируем удачный результат
// сервер отдает статус 200 и тело "Hello world"
func TestChecker_200OK_ContainsAndSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("Hello, World"))
	}))
	defer srv.Close()

	ch := NewChecker(2*time.Second, "World")
	res := ch.Check(context.Background(), srv.URL)

	if !res.OK {
		t.Fatalf("expected OK=true, got false (status=%d, err=%q)", res.Status, res.Error)
	}
	if res.Status != 200 {
		t.Fatalf("expected status 200, got %d ", res.Status)
	}
	if res.SizeBytes != int64(len("Hello, World")) {
		t.Fatalf("expected size %d, got %d ", len("hello, World"), res.SizeBytes)
	}
	if res.Match != true {
		t.Fatalf("expected match=true, got false")
	}
	if res.TTFBMs < 0 {
		t.Fatalf("expected non-negative ttfb ms, got %d ", res.TTFBMs)
	}
}

func TestChecker_302_LocationsCaptured(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://example.com/next")
		w.WriteHeader(302)
	}))
	defer srv.Close()

	ch := NewChecker(2*time.Second, "")
	res := ch.Check(context.Background(), srv.URL)

	if res.Status != 302 {
		t.Fatalf("expected status 302, got %d", res.Status)
	}
	if res.Location == "" {
		t.Fatalf("expected non-empty location")
	}
	if res.Location != "https://example.com/next" {
		t.Fatalf("expected location %q, got %q", "https://example.com/next", res.Location)
	}
}

func TestChecker_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte("late"))
	}))
	defer srv.Close()

	ch := NewChecker(50*time.Millisecond, "")
	res := ch.Check(context.Background(), srv.URL)

	if res.Error == "" {
		t.Fatalf("expected non-empty error on timeout")
	}
	if !strings.Contains(res.Error, "context deadline exceeded") {
		t.Fatalf("expected context deadline exceeded, got: %q", res.Error)
	}
}
