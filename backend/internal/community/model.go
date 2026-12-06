package community

import "errors"

var (
	ErrNotFound          = errors.New("data tidak ditemukan")
	ErrCategoryInUse     = errors.New("kategori masih dipakai laporan")
	ErrDuplicateCategory = errors.New("nama kategori sudah ada")
)

// ValidationError carries per-field messages that map to HTTP 422.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "input tidak valid" }

type reportInput struct {
	ReportedURL string `json:"reported_url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CategoryID  int64  `json:"category_id"`
	Status      string `json:"status"`
}

type categoryInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type report struct {
	ID           int64  `json:"id"`
	UserID       int64  `json:"user_id"`
	CategoryID   int64  `json:"category_id"`
	ReportedURL  string `json:"reported_url"`
	Domain       string `json:"domain"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Status       string `json:"status"`
	PublishedAt  any    `json:"published_at"`
	CreatedAt    any    `json:"created_at"`
	UpdatedAt    any    `json:"updated_at"`
	CategoryName string `json:"category_name"`
	Username     string `json:"username"`
}

type category struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type categoryCount struct {
	Name  string
	Total int
}

type statsResult struct {
	Total       int
	TotalUser   int
	PerStatus   map[string]int
	PerCategory []categoryCount
}

type listFilter struct {
	published bool
	domain    string
	userID    int64
	status    string
	order     string
	page      int
	perPage   int
}

type createReportParams struct {
	userID      int64
	hostname    string
	categoryID  int64
	reportedURL string
	title       string
	description string
	status      string
}

type updateReportParams struct {
	id           int64
	owner        *int64
	hostname     string
	categoryID   int64
	reportedURL  string
	title        string
	description  string
	resetPending bool
}
