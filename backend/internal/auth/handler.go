package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"cyberguard/internal/response"
)

type handler struct {
	svc *Service
}

func (h *handler) cookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: cookieName, Value: token, Path: "/", MaxAge: maxAge, HttpOnly: true, Secure: h.svc.secure, SameSite: http.SameSiteLaxMode})
}

func (h *handler) csrf(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token, st, err := h.svc.EnsureSession(c.Request.Context(), stateFrom(c))
	if err != nil {
		fail(c, 500, "Terjadi kesalahan.")
		return
	}
	if token != "" {
		h.cookie(c, token, int(lifetime.Seconds()))
		c.Set("authState", &requestState{token, st})
	}
	response.OK(c, gin.H{"token": st.CSRF})
}

func (h *handler) register(c *gin.Context) {
	var in credentials
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "Data tidak valid.")
		return
	}
	username, err := h.svc.Register(c.Request.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			fail(c, 400, "Username atau password tidak valid.")
		case errors.Is(err, ErrUsernameTaken):
			fail(c, 409, "Username sudah digunakan.")
		default:
			fail(c, 500, "Terjadi kesalahan.")
		}
		return
	}
	response.Data(c, http.StatusCreated, gin.H{"username": username})
}

func (h *handler) login(c *gin.Context) {
	var in credentials
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "Data tidak valid.")
		return
	}
	oldToken := ""
	if old := stateFrom(c); old != nil {
		oldToken = old.token
	}
	u, token, st, err := h.svc.Login(c.Request.Context(), in, oldToken)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			fail(c, 400, "Data tidak valid.")
		case errors.Is(err, ErrInvalidCredentials):
			fail(c, 401, "Username atau password salah.")
		default:
			fail(c, 500, "Terjadi kesalahan.")
		}
		return
	}
	h.cookie(c, token, int(lifetime.Seconds()))
	c.Set("authState", &requestState{token, st})
	response.OK(c, u)
}

func (h *handler) logout(c *gin.Context) {
	token := ""
	if st := stateFrom(c); st != nil {
		token = st.token
	}
	if err := h.svc.Logout(c.Request.Context(), token); err != nil {
		fail(c, 500, "Terjadi kesalahan.")
		return
	}
	h.cookie(c, "", -1)
	c.Status(204)
}

func (h *handler) me(c *gin.Context) {
	u, _ := c.Get("authUser")
	response.OK(c, u)
}

func RegisterRoutes(r *gin.RouterGroup, s *Service) {
	h := &handler{svc: s}
	r.GET("/csrf", h.csrf)
	r.POST("/auth/register", h.register)
	r.POST("/auth/login", h.login)
	r.POST("/auth/logout", h.logout)
	r.GET("/auth/me", s.RequireUser, h.me)
}
