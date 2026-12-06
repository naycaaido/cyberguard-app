package scans

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"
)

var (
	ErrInvalidURL        = errors.New("url tidak valid")
	ErrNotFound          = errors.New("hasil pemeriksaan tidak ditemukan")
	ErrExpired           = errors.New("hasil pemeriksaan kedaluwarsa")
	ErrClientUnavailable = errors.New("layanan pemeriksaan tidak tersedia")
	ErrUpstream          = errors.New("layanan pemeriksaan gagal")
)

type Service struct {
	repo   *repository
	client Client
}

func newService(db *sql.DB, client Client) *Service {
	return &Service{repo: newRepository(db), client: client}
}

func (s *Service) Get(ctx context.Context, id string) (scan, error) {
	result, err := s.repo.byPublicID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return scan{}, ErrNotFound
	}
	if err != nil {
		return scan{}, err
	}
	if !time.Now().UTC().Before(result.ExpiresAt) {
		return scan{}, ErrExpired
	}
	return result, nil
}

func (s *Service) Create(ctx context.Context, inputURL string) (scan, error) {
	raw, hostname, err := validateURL(inputURL)
	if err != nil {
		return scan{}, ErrInvalidURL
	}

	now := time.Now().UTC()
	cached, err := s.repo.findCached(ctx, hostname, raw, now)
	if err == nil {
		cached.FromCache = true
		return cached, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return scan{}, err
	}

	if s.client == nil {
		return scan{}, ErrClientUnavailable
	}
	outcome, err := s.client.Lookup(ctx, raw)
	if err != nil || !validOutcome(outcome) {
		return scan{}, ErrUpstream
	}

	id, err := newID()
	if err != nil {
		return scan{}, err
	}
	params := createParams{
		id:                 id,
		hostname:           hostname,
		url:                raw,
		analysisID:         outcome.AnalysisID,
		status:             outcome.Status,
		result:             outcome.Result,
		scannedAt:          now,
		externalAnalyzedAt: outcome.ExternalAnalyzedAt,
		expiresAt:          now.Add(lifetime),
	}
	if outcome.Status == "completed" {
		params.completedAt = &now
	}
	if err = s.repo.insert(ctx, params); err != nil {
		return scan{}, err
	}
	return s.repo.byPublicID(ctx, id)
}

func (s *Service) Refresh(ctx context.Context, id string) (scan, error) {
	current, err := s.Get(ctx, id)
	if err != nil {
		return scan{}, err
	}
	if current.Status != "pending" {
		return current, nil
	}
	if s.client == nil || !current.analysisID.Valid {
		return scan{}, ErrClientUnavailable
	}
	outcome, err := s.client.Analysis(ctx, current.analysisID.String)
	if err != nil || !validOutcome(outcome) {
		return scan{}, ErrUpstream
	}
	if outcome.Status == "completed" {
		if err = s.repo.markCompleted(ctx, current.ID, outcome.Result, time.Now().UTC(), outcome.ExternalAnalyzedAt); err != nil {
			return scan{}, err
		}
	}
	return s.Get(ctx, current.ID)
}

func validOutcome(o Outcome) bool {
	return o.Status == "completed" && o.Result != nil || o.Status == "pending" && o.AnalysisID != ""
}

func newID() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
