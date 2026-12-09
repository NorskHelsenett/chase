package servers

import (
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// maxHeaderValueLen caps stored header values so a misbehaving server cannot
// bloat the table.
const maxHeaderValueLen = 256

// ServerHeaders holds the technology-revealing response headers last seen for
// a server. There is one row per server, overwritten on every ping that gets
// an HTTP response, so it holds only the current state and no history.
type ServerHeaders struct {
	ServerID         uint      `json:"server_id" gorm:"primaryKey;autoIncrement:false"`
	Server           string    `json:"server,omitempty" gorm:"index"`
	PoweredBy        string    `json:"powered_by,omitempty" gorm:"index"`
	AspNetVersion    string    `json:"aspnet_version,omitempty"`
	AspNetMvcVersion string    `json:"aspnet_mvc_version,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// extractServerHeaders copies the headers of interest from a response.
func extractServerHeaders(h http.Header) ServerHeaders {
	get := func(name string) string {
		v := strings.TrimSpace(h.Get(name))
		if len(v) > maxHeaderValueLen {
			v = v[:maxHeaderValueLen]
		}
		return v
	}
	return ServerHeaders{
		Server:           get("Server"),
		PoweredBy:        get("X-Powered-By"),
		AspNetVersion:    get("X-AspNet-Version"),
		AspNetMvcVersion: get("X-AspNetMvc-Version"),
	}
}

// saveServerHeaders upserts the headers captured by a ping. It does nothing
// when the ping got no HTTP response, so a network failure keeps the last
// known values instead of wiping them.
func saveServerHeaders(db *gorm.DB, serverID uint, result *PingResult) error {
	if result.headers == nil {
		return nil
	}
	row := *result.headers
	row.ServerID = serverID
	row.UpdatedAt = time.Now()
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "server_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"server", "powered_by", "asp_net_version", "asp_net_mvc_version", "updated_at"}),
	}).Create(&row).Error
}

// loadServerHeaders returns the stored headers for every server, keyed by
// server ID, in one query.
func loadServerHeaders(db *gorm.DB) map[uint]ServerHeaders {
	var rows []ServerHeaders
	out := make(map[uint]ServerHeaders)
	if err := db.Find(&rows).Error; err != nil {
		return out
	}
	for _, r := range rows {
		out[r.ServerID] = r
	}
	return out
}
