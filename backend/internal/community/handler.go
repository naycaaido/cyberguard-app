package community

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cyberguard/internal/response"
)

type handler struct {
	svc *Service
}

func userID(c *gin.Context) int64 {
	v, _ := c.Get("userID")
	id, _ := v.(int64)
	return id
}

func authenticated(c *gin.Context) {
	if userID(c) <= 0 {
		response.Error(c, http.StatusUnauthorized, "Silakan login terlebih dahulu.", nil)
		return
	}
	c.Next()
}

func admin(c *gin.Context) {
	if userID(c) <= 0 {
		response.Error(c, http.StatusUnauthorized, "Silakan login terlebih dahulu.", nil)
		return
	}
	if role, _ := c.Get("role"); role != "admin" {
		response.Error(c, http.StatusForbidden, "Hanya admin yang boleh mengakses.", nil)
		return
	}
	c.Next()
}

func writeError(c *gin.Context, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		response.Error(c, http.StatusUnprocessableEntity, "Input tidak valid.", ve.Fields)
	case errors.Is(err, ErrNotFound):
		response.Error(c, http.StatusNotFound, "Data tidak ditemukan.", nil)
	case errors.Is(err, ErrCategoryInUse):
		response.Error(c, http.StatusConflict, "Kategori masih dipakai laporan, tidak bisa dihapus.", nil)
	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan.", nil)
	}
}

func idParam(c *gin.Context) (int64, bool) {
	n, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

func queryInt(c *gin.Context, key string, fallback int) int {
	n, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return fallback
	}
	return n
}

func (h *handler) categories(c *gin.Context) {
	list, err := h.svc.Categories(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, list)
}

func (h *handler) publicReports(c *gin.Context) {
	page := normalizePage(queryInt(c, "page", 1))
	items, total, err := h.svc.PublicReports(c.Request.Context(), page)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Page(c, items, page, defaultPageSize, total)
}

func (h *handler) websiteReports(c *gin.Context) {
	page := normalizePage(queryInt(c, "page", 1))
	items, total, err := h.svc.WebsiteReports(c.Request.Context(), c.Param("domain"), page)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Page(c, items, page, defaultPageSize, total)
}

func (h *handler) publicReport(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		writeError(c, ErrNotFound)
		return
	}
	result, err := h.svc.GetPublic(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *handler) myReports(c *gin.Context) {
	items, err := h.svc.MyReports(c.Request.Context(), userID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, items)
}

func (h *handler) getReport(isAdmin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := idParam(c)
		if !ok {
			writeError(c, ErrNotFound)
			return
		}
		var result report
		var err error
		if isAdmin {
			result, err = h.svc.GetAdmin(c.Request.Context(), id)
		} else {
			result, err = h.svc.GetMine(c.Request.Context(), id, userID(c))
		}
		if err != nil {
			writeError(c, err)
			return
		}
		response.OK(c, result)
	}
}

func (h *handler) createReport(isAdmin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in reportInput
		if c.ShouldBindJSON(&in) != nil {
			response.Error(c, http.StatusUnprocessableEntity, "Input tidak valid.", nil)
			return
		}
		result, err := h.svc.CreateReport(c.Request.Context(), userID(c), in, isAdmin)
		if err != nil {
			writeError(c, err)
			return
		}
		response.OK(c, result)
	}
}

func (h *handler) editReport(isAdmin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := idParam(c)
		if !ok {
			writeError(c, ErrNotFound)
			return
		}
		var in reportInput
		if c.ShouldBindJSON(&in) != nil {
			response.Error(c, http.StatusUnprocessableEntity, "Input tidak valid.", nil)
			return
		}
		result, err := h.svc.UpdateReport(c.Request.Context(), userID(c), id, in, isAdmin)
		if err != nil {
			writeError(c, err)
			return
		}
		response.OK(c, result)
	}
}

func (h *handler) deleteReport(isAdmin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := idParam(c)
		if !ok {
			writeError(c, ErrNotFound)
			return
		}
		if err := h.svc.DeleteReport(c.Request.Context(), userID(c), id, isAdmin); err != nil {
			writeError(c, err)
			return
		}
		response.OK(c, nil)
	}
}

func (h *handler) moderate(status string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := idParam(c)
		if !ok {
			writeError(c, ErrNotFound)
			return
		}
		result, err := h.svc.Moderate(c.Request.Context(), id, status)
		if err != nil {
			writeError(c, err)
			return
		}
		response.OK(c, result)
	}
}

func (h *handler) adminReports(c *gin.Context) {
	page := normalizePage(queryInt(c, "page", 1))
	items, total, err := h.svc.AdminReports(c.Request.Context(), c.Query("status"), page)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Page(c, items, page, defaultPageSize, total)
}

func (h *handler) createCategory(c *gin.Context) {
	var in categoryInput
	if c.ShouldBindJSON(&in) != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Input tidak valid.", nil)
		return
	}
	result, err := h.svc.CreateCategory(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *handler) editCategory(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		writeError(c, ErrNotFound)
		return
	}
	var in categoryInput
	if c.ShouldBindJSON(&in) != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Input tidak valid.", nil)
		return
	}
	result, err := h.svc.EditCategory(c.Request.Context(), id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *handler) deleteCategory(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		writeError(c, ErrNotFound)
		return
	}
	if err := h.svc.DeleteCategory(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *handler) stats(c *gin.Context) {
	result, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	list := []gin.H{}
	for _, item := range result.PerCategory {
		list = append(list, gin.H{"name": item.Name, "total": item.Total})
	}
	response.OK(c, gin.H{"total": result.Total, "total_user": result.TotalUser, "per_status": result.PerStatus, "per_kategori": list})
}

// RegisterRoutes registers endpoints relative to r; pass an /api group and non-nil authentication middlewares.
// Middlewares must populate Gin context keys userID (int64) and role (string).
func RegisterRoutes(r gin.IRoutes, db *sql.DB, requireUser gin.HandlerFunc, requireAdmin gin.HandlerFunc) {
	h := &handler{svc: newService(db)}
	if requireUser == nil {
		requireUser = func(c *gin.Context) {
			response.Error(c, http.StatusUnauthorized, "Silakan login terlebih dahulu.", nil)
		}
	}
	if requireAdmin == nil {
		requireAdmin = requireUser
	}
	public := func(method, path string, fn gin.HandlerFunc) { r.Handle(method, path, fn) }
	protected := func(method, path string, mw gin.HandlerFunc, guard gin.HandlerFunc, fn gin.HandlerFunc) {
		r.Handle(method, path, mw, guard, fn)
	}
	public("GET", "/categories", h.categories)
	public("GET", "/reports", h.publicReports)
	public("GET", "/reports/:id", h.publicReport)
	public("GET", "/websites/:domain/reports", h.websiteReports)
	protected("POST", "/reports", requireUser, authenticated, h.createReport(false))
	protected("GET", "/me/reports", requireUser, authenticated, h.myReports)
	protected("GET", "/me/reports/:id", requireUser, authenticated, h.getReport(false))
	protected("PATCH", "/me/reports/:id", requireUser, authenticated, h.editReport(false))
	protected("DELETE", "/me/reports/:id", requireUser, authenticated, h.deleteReport(false))
	protected("GET", "/admin/reports", requireAdmin, admin, h.adminReports)
	protected("POST", "/admin/reports", requireAdmin, admin, h.createReport(true))
	protected("GET", "/admin/reports/:id", requireAdmin, admin, h.getReport(true))
	protected("PATCH", "/admin/reports/:id", requireAdmin, admin, h.editReport(true))
	protected("DELETE", "/admin/reports/:id", requireAdmin, admin, h.deleteReport(true))
	protected("POST", "/admin/reports/:id/approve", requireAdmin, admin, h.moderate("approved"))
	protected("POST", "/admin/reports/:id/reject", requireAdmin, admin, h.moderate("rejected"))
	protected("POST", "/admin/categories", requireAdmin, admin, h.createCategory)
	protected("PATCH", "/admin/categories/:id", requireAdmin, admin, h.editCategory)
	protected("DELETE", "/admin/categories/:id", requireAdmin, admin, h.deleteCategory)
	protected("GET", "/admin/stats", requireAdmin, admin, h.stats)
}
