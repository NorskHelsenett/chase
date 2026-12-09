package servers

import (
	"net/http"
	"strings"
	"testing"
)

func TestExtractServerHeadersIIS(t *testing.T) {
	h := http.Header{}
	h.Set("Server", "Microsoft-IIS/10.0")
	h.Set("X-Powered-By", "ASP.NET")
	h.Set("X-AspNet-Version", "4.0.30319")
	h.Set("X-AspNetMvc-Version", "5.2")

	got := extractServerHeaders(h)
	if got.Server != "Microsoft-IIS/10.0" || got.PoweredBy != "ASP.NET" ||
		got.AspNetVersion != "4.0.30319" || got.AspNetMvcVersion != "5.2" {
		t.Fatalf("unexpected headers: %+v", got)
	}
}

func TestExtractServerHeadersTruncatesLongValues(t *testing.T) {
	h := http.Header{}
	h.Set("Server", strings.Repeat("x", maxHeaderValueLen+100))

	if got := extractServerHeaders(h); len(got.Server) != maxHeaderValueLen {
		t.Fatalf("expected %d chars, got %d", maxHeaderValueLen, len(got.Server))
	}
}

func TestSaveServerHeadersSkipsWithoutResponse(t *testing.T) {
	// A ping that got no HTTP response must not touch the stored row;
	// a nil db proves no query is attempted.
	if err := saveServerHeaders(nil, 1, &PingResult{}); err != nil {
		t.Fatalf("expected no-op, got %v", err)
	}
}
