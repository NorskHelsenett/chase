package internal

import (
	"testing"

	"github.com/go-rod/rod/lib/proto"
	"github.com/ysmood/gson"
)

func TestParseContact(t *testing.T) {
	cases := map[string]string{
		"":                                  "",
		"security@example.org":              "security@example.org",
		"Chase Team <security@example.org>": "security@example.org",
		"not an email":                      "",
		"a@b.c\r\nX-Injected: 1":            "",
	}
	for in, want := range cases {
		if got := parseContact(in); got != want {
			t.Errorf("parseContact(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSameSite(t *testing.T) {
	cases := []struct {
		host, target string
		want         bool
	}{
		{"example.org", "example.org", true},
		{"www.example.org", "example.org", true},
		{"example.org", "WWW.Example.org", true},
		{"cdn.example.org", "example.org", false},
		{"tracker.example", "example.org", false},
		{"example.org", "", false},
	}
	for _, c := range cases {
		if got := sameSite(c.host, c.target); got != c.want {
			t.Errorf("sameSite(%q, %q) = %v, want %v", c.host, c.target, got, c.want)
		}
	}
}

func TestWithFromHeaderKeepsExistingHeaders(t *testing.T) {
	in := proto.NetworkHeaders{
		"User-Agent": gson.New("ua"),
		"Accept":     gson.New("text/html"),
		"from":       gson.New("old@example.org"),
	}
	got := map[string]string{}
	for _, e := range withFromHeader(in, "security@example.org") {
		got[e.Name] = e.Value
	}
	if len(got) != 3 || got["User-Agent"] != "ua" || got["Accept"] != "text/html" || got["From"] != "security@example.org" {
		t.Fatalf("unexpected headers: %v", got)
	}
}
