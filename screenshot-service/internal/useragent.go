package internal

import (
	"log"
	"net/mail"
	"os"
	"strings"
	"sync"
)

// UserAgent returns the User-Agent used for crawling and preflight requests.
//
// The Chrome token is preserved so target pages still render as they would for
// a real browser, but a ChaseMonitor identifier is appended so site operators
// can see that the request originates from Chase. CHASE_HOSTNAME overrides the
// contact URL, falling back to the project repository.
func UserAgent() string {
	host := os.Getenv("CHASE_HOSTNAME")
	if host == "" {
		host = "https://github.com/NorskHelsenett/chase"
	}
	return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 ChaseMonitor/1.0 (+" + host + ")"
}

var (
	contactOnce sync.Once
	contact     string
)

// Contact returns the address from CHASE_CONTACT, for the HTTP From header,
// or "" when it is unset or not a valid email address. An invalid value is
// logged once and then ignored. It mirrors utils.ChaseContact in the API,
// which lives in a separate Go module.
func Contact() string {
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
