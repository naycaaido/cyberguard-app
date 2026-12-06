package scans

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

const selectScan = `SELECT s.public_id,s.url,w.domain,s.status,s.result,s.scanned_at,s.completed_at,s.external_analyzed_at,s.expires_at,s.external_analysis_id,(SELECT COUNT(*) FROM reports r WHERE r.website_id=s.website_id AND r.status='approved') FROM scans s JOIN websites w ON w.id=s.website_id `

type rowScanner interface {
	Scan(dest ...any) error
}

type repository struct {
	db *sql.DB
}

func newRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func scanRow(row rowScanner) (scan, error) {
	var s scan
	var raw []byte
	var complete, external sql.NullTime
	err := row.Scan(&s.ID, &s.URL, &s.Hostname, &s.Status, &raw, &s.ScannedAt, &complete, &external, &s.ExpiresAt, &s.analysisID, &s.ReportCount)
	if err != nil {
		return s, err
	}
	if len(raw) > 0 {
		var stats Stats
		if err = json.Unmarshal(raw, &stats); err != nil {
			return s, err
		}
		s.Result = &stats
	}
	s.ScannedAt = s.ScannedAt.UTC()
	s.ExpiresAt = s.ExpiresAt.UTC()
	if complete.Valid {
		t := complete.Time.UTC()
		s.CompletedAt = &t
	}
	if external.Valid {
		t := external.Time.UTC()
		s.ExternalAnalyzedAt = &t
	}
	return s, nil
}

func (r *repository) byPublicID(ctx context.Context, id string) (scan, error) {
	return scanRow(r.db.QueryRowContext(ctx, selectScan+`WHERE s.public_id=?`, id))
}

func (r *repository) findCached(ctx context.Context, hostname, raw string, now time.Time) (scan, error) {
	return scanRow(r.db.QueryRowContext(ctx, selectScan+`WHERE w.domain=? AND BINARY s.url=BINARY ? AND s.status='completed' AND s.expires_at>? AND s.public_id IS NOT NULL ORDER BY s.expires_at DESC LIMIT 1`, hostname, raw, now))
}

type createParams struct {
	id                 string
	hostname           string
	url                string
	analysisID         string
	status             string
	result             *Stats
	scannedAt          time.Time
	completedAt        *time.Time
	externalAnalyzedAt *time.Time
	expiresAt          time.Time
}

func (r *repository) insert(ctx context.Context, p createParams) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err = tx.ExecContext(ctx, `INSERT INTO websites (domain) VALUES (?) ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)`, p.hostname); err != nil {
		return err
	}
	var websiteID int64
	if err = tx.QueryRowContext(ctx, `SELECT id FROM websites WHERE domain=?`, p.hostname).Scan(&websiteID); err != nil {
		return err
	}

	var result any
	if p.result != nil {
		b, marshalErr := json.Marshal(p.result)
		if marshalErr != nil {
			return marshalErr
		}
		result = string(b)
	}
	var analysis any
	if p.analysisID != "" {
		analysis = p.analysisID
	}
	var completed any
	if p.completedAt != nil {
		completed = *p.completedAt
	}

	if _, err = tx.ExecContext(ctx, `INSERT INTO scans (public_id,website_id,url,external_analysis_id,status,result,scanned_at,completed_at,external_analyzed_at,expires_at) VALUES (?,?,?,?,?,?,?,?,?,?)`, p.id, websiteID, p.url, analysis, p.status, result, p.scannedAt, completed, p.externalAnalyzedAt, p.expiresAt); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *repository) markCompleted(ctx context.Context, id string, stats *Stats, now time.Time, externalAnalyzedAt *time.Time) error {
	b, err := json.Marshal(stats)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `UPDATE scans SET status='completed',result=?,completed_at=?,external_analyzed_at=?,expires_at=? WHERE public_id=? AND status='pending' AND expires_at>?`, string(b), now, externalAnalyzedAt, now.Add(lifetime), id, now)
	return err
}

// CleanupExpired removes rows whose explicit retention period has elapsed.
func CleanupExpired(ctx context.Context, db *sql.DB) (int64, error) {
	r, err := db.ExecContext(ctx, `DELETE FROM scans WHERE expires_at IS NOT NULL AND expires_at<=?`, time.Now().UTC())
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
