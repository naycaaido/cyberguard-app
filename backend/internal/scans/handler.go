package scans

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"cyberguard/internal/response"
)

type handler struct {
	svc *Service
}

// RegisterRoutes registers scan endpoints on the API group. Authentication and
// CSRF middleware should be applied by the caller as appropriate.
func RegisterRoutes(group *gin.RouterGroup, db *sql.DB, client Client) {
	h := &handler{svc: newService(db, client)}
	group.POST("/scans", h.create)
	group.GET("/scans/:id", h.get)
	group.POST("/scans/:id/refresh", h.refresh)
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidURL):
		response.Error(c, 422, "Input tidak valid.", map[string]string{"url": "URL tidak valid atau mengandung informasi sensitif."})
	case errors.Is(err, ErrNotFound):
		response.Error(c, 404, "Hasil pemeriksaan tidak ditemukan.", nil)
	case errors.Is(err, ErrExpired):
		response.Error(c, 410, "Hasil pemeriksaan sudah kedaluwarsa. Silakan periksa ulang.", nil)
	case errors.Is(err, ErrClientUnavailable):
		response.Error(c, 503, "Layanan pemeriksaan tidak tersedia.", nil)
	case errors.Is(err, ErrUpstream):
		response.Error(c, 502, "Layanan pemeriksaan gagal.", nil)
	default:
		response.Error(c, 500, "Gagal memuat hasil pemeriksaan.", nil)
	}
}

func (h *handler) get(c *gin.Context) {
	result, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *handler) create(c *gin.Context) {
	var input struct {
		URL string `json:"url"`
	}
	if c.ShouldBindJSON(&input) != nil {
		response.Error(c, 422, "Input tidak valid.", nil)
		return
	}
	result, err := h.svc.Create(c.Request.Context(), input.URL)
	if err != nil {
		writeError(c, err)
		return
	}
	status := http.StatusCreated
	if result.FromCache {
		status = http.StatusOK
	}
	response.Data(c, status, result)
}

func (h *handler) refresh(c *gin.Context) {
	result, err := h.svc.Refresh(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, result)
}
