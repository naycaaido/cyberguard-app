package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput       = errors.New("data tidak valid")
	ErrInvalidCredentials = errors.New("username atau password salah")
)

// dummyHash is verified for unknown usernames so timing does not reveal
// whether an account exists.
const dummyHash = "$2y$10$DoBchC5Vd2sqPmaMVb8o4.Ft5cLX5m8RtGlcVk54JTCcKbQHKOyAW"

type Service struct {
	repo   *repository
	secure bool
}

func New(db *sql.DB, secure bool) *Service {
	return &Service{repo: newRepository(db), secure: secure}
}

func random() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

// Load returns the session state for token, or nil when the token is unknown or
// expired.
func (s *Service) Load(ctx context.Context, token string) (*requestState, error) {
	data, err := s.repo.sessionData(ctx, token)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var st state
	if json.Unmarshal(data, &st) != nil {
		return nil, nil
	}
	return &requestState{token: token, data: st}, nil
}

// Save persists a new session (replacing oldToken when provided) and returns the
// new token.
func (s *Service) Save(ctx context.Context, oldToken string, st state) (string, error) {
	token, err := random()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(st)
	if err != nil {
		return "", err
	}
	if err = s.repo.replaceSession(ctx, oldToken, token, data, time.Now().UTC().Add(lifetime)); err != nil {
		return "", err
	}
	return token, nil
}

// EnsureSession returns a CSRF state, creating a pre-login session when the
// request has no session yet.
func (s *Service) EnsureSession(ctx context.Context, current *requestState) (string, state, error) {
	if current != nil {
		return "", current.data, nil
	}
	csrf, err := random()
	if err != nil {
		return "", state{}, err
	}
	st := state{CSRF: csrf}
	token, err := s.Save(ctx, "", st)
	if err != nil {
		return "", state{}, err
	}
	return token, st, nil
}

func (s *Service) Register(ctx context.Context, in credentials) (string, error) {
	in.Username = strings.TrimSpace(in.Username)
	if utf8.RuneCountInString(in.Username) < 3 || utf8.RuneCountInString(in.Username) > 50 || len(in.Password) < 8 || len(in.Password) > 72 {
		return "", ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	if err = s.repo.createUser(ctx, in.Username, string(hash)); err != nil {
		return "", err
	}
	return in.Username, nil
}

func (s *Service) Login(ctx context.Context, in credentials, oldToken string) (user, string, state, error) {
	if len(in.Password) > 72 {
		return user{}, "", state{}, ErrInvalidInput
	}
	u, hash, err := s.repo.userByUsername(ctx, strings.TrimSpace(in.Username))
	if errors.Is(err, sql.ErrNoRows) {
		hash = dummyHash
	} else if err != nil {
		return user{}, "", state{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		return user{}, "", state{}, ErrInvalidCredentials
	}
	csrf, err := random()
	if err != nil {
		return user{}, "", state{}, err
	}
	st := state{CSRF: csrf, UserID: u.ID}
	token, err := s.Save(ctx, oldToken, st)
	if err != nil {
		return user{}, "", state{}, err
	}
	return u, token, st, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.repo.deleteSession(ctx, token)
}
