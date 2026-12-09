package utils

import (
	"log"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"sync"
)

// chaseProduct is the product token every outbound request carries, so site
// operators can recognise and filter Chase traffic.
const chaseProduct = "ChaseMonitor/1.0"

const defaultChaseInfoURL = "https://github.com/NorskHelsenett/chase"

// ChaseUserAgent returns the User-Agent for an outbound request to target:
//
//	ChaseMonitor/1.0 (+<CHASE_HOSTNAME or repo URL>) Automated Security Scanner for <target>
//
// The info URL tells operators where the traffic comes from; the target tells
// them which of their hosts is being checked.
func ChaseUserAgent(target string) string {
	infoURL := os.Getenv("CHASE_HOSTNAME")
	if infoURL == "" {
		infoURL = defaultChaseInfoURL
	}
	return chaseProduct + " (+" + infoURL + ") Automated Security Scanner for " + target
}

var (
	contactOnce sync.Once
	contact     string
)

// ChaseContact returns the address from CHASE_CONTACT, for the HTTP From
// header (RFC 9110 section 10.1.2), or "" when it is unset or not a valid
// email address. An invalid value is logged once and then ignored.
func ChaseContact() string {
	contactOnce.Do(func() {
		contact = parseContact(os.Getenv("CHASE_CONTACT"))
	})
	return contact
}

func parseContact(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	addr, err := mail.ParseAddress(raw)
	if err != nil {
		log.Printf("CHASE_CONTACT %q is not a valid email address; not sending a From header", raw)
		return ""
	}
	return addr.Address
}

// SetChaseHeaders identifies a request as coming from Chase: it sets the
// User-Agent (unless the caller already set one) and, when CHASE_CONTACT is
// configured, the From header with that contact address.
func SetChaseHeaders(req *http.Request, target string) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", ChaseUserAgent(target))
	}
	if c := ChaseContact(); c != "" {
		req.Header.Set("From", c)
	}
}
