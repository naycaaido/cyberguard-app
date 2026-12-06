package auth

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"cyberguard/internal/response"
)

func fail(c *gin.Context, status int, message string) {
	response.Error(c, status, message, nil)
}

func stateFrom(c *gin.Context) *requestState {
	v, ok := c.Get("authState")
	if !ok {
		return nil
	}
	s, _ := v.(*requestState)
	return s
}

func (s *Service) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(cookieName)
		if err == nil && len(token) == 43 {
			st, err := s.Load(c.Request.Context(), token)
			if err != nil {
				fail(c, 500, "Terjadi kesalahan.")
				return
			}
			if st != nil {
				c.Set("authState", st)
			}
		}
		c.Next()
	}
}

// CSRF requires the synchronizer token associated with the current server-side session.
func CSRF(_ bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case "GET", "HEAD", "OPTIONS":
			c.Next()
			return
		}
		st := stateFrom(c)
		token := c.GetHeader("X-CSRF-Token")
		if st == nil || st.data.CSRF == "" || subtle.ConstantTimeCompare([]byte(token), []byte(st.data.CSRF)) != 1 {
			fail(c, 403, "Token CSRF tidak valid.")
			return
		}
		c.Next()
	}
}

func (s *Service) RequireUser(c *gin.Context) {
	st := stateFrom(c)
	if st == nil || st.data.UserID <= 0 {
		fail(c, 401, "Silakan login terlebih dahulu.")
		return
	}
	u, err := s.repo.userByID(c.Request.Context(), st.data.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		fail(c, 401, "Silakan login terlebih dahulu.")
		return
	}
	if err != nil {
		fail(c, 500, "Terjadi kesalahan.")
		return
	}
	c.Set("userID", u.ID)
	c.Set("role", u.Role)
	c.Set("authUser", u)
}

func (s *Service) RequireAdmin(c *gin.Context) {
	s.RequireUser(c)
	if c.IsAborted() {
		return
	}
	if role, _ := c.Get("role"); role != "admin" {
		fail(c, http.StatusForbidden, "Hanya admin yang boleh mengakses.")
		return
	}
}
