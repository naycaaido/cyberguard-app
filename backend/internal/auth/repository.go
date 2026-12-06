package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
)

var ErrUsernameTaken = errors.New("username sudah digunakan")

type repository struct {
	db *sql.DB
}

func newRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func (r *repository) sessionData(ctx context.Context, token string) ([]byte, error) {
	var data []byte
	err := r.db.QueryRowContext(ctx, "SELECT data FROM sessions WHERE token=? AND expiry > UTC_TIMESTAMP(6)", token).Scan(&data)
	return data, err
}

func (r *repository) replaceSession(ctx context.Context, oldToken, newToken string, data []byte, expiry time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if oldToken != "" {
		if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE token=?", oldToken); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO sessions (token,data,expiry) VALUES (?,?,?)", newToken, data, expiry); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *repository) deleteSession(ctx context.Context, token string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE token=?", token)
	return err
}

func (r *repository) userByID(ctx context.Context, id int64) (user, error) {
	var u user
	err := r.db.QueryRowContext(ctx, "SELECT id,username,role FROM users WHERE id=?", id).Scan(&u.ID, &u.Username, &u.Role)
	return u, err
}

func (r *repository) userByUsername(ctx context.Context, username string) (user, string, error) {
	var u user
	var hash string
	err := r.db.QueryRowContext(ctx, "SELECT id,username,password,role FROM users WHERE username=?", username).Scan(&u.ID, &u.Username, &hash, &u.Role)
	return u, hash, err
}

func (r *repository) createUser(ctx context.Context, username, hash string) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO users (username,password,role) VALUES (?,?,'user')", username, hash)
	if err != nil {
		var e *mysql.MySQLError
		if errors.As(err, &e) && e.Number == 1062 {
			return ErrUsernameTaken
		}
	}
	return err
}
