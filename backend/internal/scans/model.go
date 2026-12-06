package scans

import (
	"database/sql"
	"time"
)

const lifetime = 24 * time.Hour

type scan struct {
	ID                 string     `json:"id"`
	URL                string     `json:"url"`
	Hostname           string     `json:"hostname"`
	Status             string     `json:"status"`
	Result             *Stats     `json:"result"`
	ScannedAt          time.Time  `json:"scanned_at"`
	CompletedAt        *time.Time `json:"completed_at"`
	ExternalAnalyzedAt *time.Time `json:"external_analyzed_at"`
	ExpiresAt          time.Time  `json:"expires_at"`
	ReportCount        int        `json:"jumlah_laporan_hostname"`
	FromCache          bool       `json:"dari_cache"`
	analysisID         sql.NullString
}
