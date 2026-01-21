package input

import "testing"

func TestNormilizeURL_ADDHTTPSWhenMissingScheme(t *testing.T) {
	got := NormalizeURL("example.com")
	want := "https://example.com"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
