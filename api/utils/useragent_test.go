package utils

import (
	"net/http"
	"strings"
	"testing"
)

func TestParseContact(t *testing.T) {
	cases := map[string]string{
		"":                                  "",
		"   ":                               "",
		"security@example.org":              "security@example.org",
		" security@example.org ":            "security@example.org",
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

func TestChaseUserAgent(t *testing.T) {
	t.Setenv("CHASE_HOSTNAME", "https://chase.example.org")
	got := ChaseUserAgent("https://target.example")
	want := "ChaseMonitor/1.0 (+https://chase.example.org) Automated Security Scanner for https://target.example"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	t.Setenv("CHASE_HOSTNAME", "")
	if got := ChaseUserAgent("x"); !strings.Contains(got, defaultChaseInfoURL) {
		t.Fatalf("expected default info URL, got %q", got)
	}
}

func TestSetChaseHeaders(t *testing.T) {
	// ChaseContact is cached per process; set it directly for this test.
	contactOnce.Do(func() {})
	contact = "security@example.org"
	t.Cleanup(func() { contact = "" })

	req, _ := http.NewRequest(http.MethodGet, "https://target.example", nil)
	SetChaseHeaders(req, "https://target.example")
	if !strings.HasPrefix(req.Header.Get("User-Agent"), chaseProduct) {
		t.Fatalf("missing Chase User-Agent: %q", req.Header.Get("User-Agent"))
	}
	if req.Header.Get("From") != "security@example.org" {
		t.Fatalf("missing From header: %q", req.Header.Get("From"))
	}

	// A caller-supplied User-Agent is kept.
	req2, _ := http.NewRequest(http.MethodGet, "https://target.example", nil)
	req2.Header.Set("User-Agent", "custom")
	SetChaseHeaders(req2, "https://target.example")
	if req2.Header.Get("User-Agent") != "custom" {
		t.Fatalf("caller User-Agent overwritten: %q", req2.Header.Get("User-Agent"))
	}

	// No From header when no contact is configured.
	contact = ""
	req3, _ := http.NewRequest(http.MethodGet, "https://target.example", nil)
	SetChaseHeaders(req3, "https://target.example")
	if _, ok := req3.Header["From"]; ok {
		t.Fatal("From header set without a contact")
	}
}
