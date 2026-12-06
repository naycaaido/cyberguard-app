package community

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"
)

const defaultPageSize = 10

type Service struct {
	repo *repository
}

func newService(db *sql.DB) *Service {
	return &Service{repo: newRepository(db)}
}

func normalizePage(page int) int {
	if page < 1 {
		return 1
	}
	if page > 1000000 {
		return 1000000
	}
	return page
}

func (s *Service) CreateReport(ctx context.Context, userID int64, in reportInput, isAdmin bool) (report, error) {
	fields, domain := validateReport(in)
	if len(fields) > 0 {
		return report{}, &ValidationError{Fields: fields}
	}
	in.ReportedURL = strings.TrimSpace(in.ReportedURL)
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)

	exists, err := s.repo.categoryExists(ctx, in.CategoryID)
	if err != nil {
		return report{}, err
	}
	if !exists {
		return report{}, &ValidationError{Fields: map[string]string{"category_id": "Kategori tidak ada."}}
	}

	status := "pending"
	if isAdmin && (in.Status == "approved" || in.Status == "rejected") {
		status = in.Status
	}
	id, err := s.repo.create(ctx, createReportParams{
		userID:      userID,
		hostname:    domain,
		categoryID:  in.CategoryID,
		reportedURL: in.ReportedURL,
		title:       in.Title,
		description: in.Description,
		status:      status,
	})
	if err != nil {
		return report{}, err
	}
	return s.GetAdmin(ctx, id)
}

func (s *Service) UpdateReport(ctx context.Context, userID, id int64, in reportInput, isAdmin bool) (report, error) {
	var owner *int64
	if !isAdmin {
		owner = &userID
	}
	found, err := s.repo.exists(ctx, id, owner)
	if err != nil {
		return report{}, err
	}
	if !found {
		return report{}, ErrNotFound
	}

	fields, domain := validateReport(in)
	if len(fields) > 0 {
		return report{}, &ValidationError{Fields: fields}
	}
	in.ReportedURL = strings.TrimSpace(in.ReportedURL)
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)

	exists, err := s.repo.categoryExists(ctx, in.CategoryID)
	if err != nil {
		return report{}, err
	}
	if !exists {
		return report{}, &ValidationError{Fields: map[string]string{"category_id": "Kategori tidak ada."}}
	}

	ok, err := s.repo.update(ctx, updateReportParams{
		id:           id,
		owner:        owner,
		hostname:     domain,
		categoryID:   in.CategoryID,
		reportedURL:  in.ReportedURL,
		title:        in.Title,
		description:  in.Description,
		resetPending: !isAdmin,
	})
	if err != nil {
		return report{}, err
	}
	if !ok {
		return report{}, ErrNotFound
	}
	if isAdmin {
		return s.GetAdmin(ctx, id)
	}
	return s.GetMine(ctx, id, userID)
}

func (s *Service) DeleteReport(ctx context.Context, userID, id int64, isAdmin bool) error {
	var owner *int64
	if !isAdmin {
		owner = &userID
	}
	found, err := s.repo.delete(ctx, id, owner)
	if err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return nil
}

func (s *Service) Moderate(ctx context.Context, id int64, status string) (report, error) {
	if err := s.repo.setStatus(ctx, id, status); err != nil {
		return report{}, err
	}
	return s.GetAdmin(ctx, id)
}

func (s *Service) GetPublic(ctx context.Context, id int64) (report, error) {
	return s.get(ctx, func() (report, error) { return s.repo.approvedByID(ctx, id) })
}

func (s *Service) GetMine(ctx context.Context, id, userID int64) (report, error) {
	return s.get(ctx, func() (report, error) { return s.repo.byIDForUser(ctx, id, userID) })
}

func (s *Service) GetAdmin(ctx context.Context, id int64) (report, error) {
	return s.get(ctx, func() (report, error) { return s.repo.byID(ctx, id) })
}

func (s *Service) get(ctx context.Context, load func() (report, error)) (report, error) {
	result, err := load()
	if errors.Is(err, sql.ErrNoRows) {
		return report{}, ErrNotFound
	}
	if err != nil {
		return report{}, err
	}
	return result, nil
}

func (s *Service) PublicReports(ctx context.Context, page int) ([]report, int, error) {
	return s.repo.list(ctx, listFilter{published: true, order: publicOrder, page: normalizePage(page), perPage: defaultPageSize})
}

func (s *Service) WebsiteReports(ctx context.Context, domain string, page int) ([]report, int, error) {
	return s.repo.list(ctx, listFilter{published: true, domain: strings.ToLower(domain), order: publicOrder, page: normalizePage(page), perPage: defaultPageSize})
}

func (s *Service) MyReports(ctx context.Context, userID int64) ([]report, error) {
	items, _, err := s.repo.list(ctx, listFilter{userID: userID, order: defaultOrder})
	return items, err
}

func (s *Service) AdminReports(ctx context.Context, status string, page int) ([]report, int, error) {
	return s.repo.list(ctx, listFilter{status: status, order: defaultOrder, page: normalizePage(page), perPage: defaultPageSize})
}

func (s *Service) Categories(ctx context.Context) ([]category, error) {
	return s.repo.listCategories(ctx)
}

func (s *Service) CreateCategory(ctx context.Context, in categoryInput) (category, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if fields := validateCategory(in); len(fields) > 0 {
		return category{}, &ValidationError{Fields: fields}
	}
	id, err := s.repo.createCategory(ctx, in.Name, categoryDesc(in))
	if errors.Is(err, ErrDuplicateCategory) {
		return category{}, &ValidationError{Fields: map[string]string{"name": "Nama kategori sudah ada."}}
	}
	if err != nil {
		return category{}, err
	}
	return s.categoryByID(ctx, id)
}

func (s *Service) EditCategory(ctx context.Context, id int64, in categoryInput) (category, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if fields := validateCategory(in); len(fields) > 0 {
		return category{}, &ValidationError{Fields: fields}
	}
	err := s.repo.updateCategory(ctx, id, in.Name, categoryDesc(in))
	if errors.Is(err, ErrDuplicateCategory) {
		return category{}, &ValidationError{Fields: map[string]string{"name": "Nama kategori sudah ada."}}
	}
	if err != nil {
		return category{}, err
	}
	return s.categoryByID(ctx, id)
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) error {
	found, err := s.repo.deleteCategory(ctx, id)
	if errors.Is(err, ErrCategoryInUse) {
		return err
	}
	if err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return nil
}

func (s *Service) categoryByID(ctx context.Context, id int64) (category, error) {
	v, err := s.repo.categoryByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return category{}, ErrNotFound
	}
	return v, err
}

func (s *Service) Stats(ctx context.Context) (statsResult, error) {
	total, err := s.repo.reportCount(ctx)
	if err != nil {
		return statsResult{}, err
	}
	users, err := s.repo.userCount(ctx)
	if err != nil {
		return statsResult{}, err
	}
	perStatus, err := s.repo.countsByStatus(ctx)
	if err != nil {
		return statsResult{}, err
	}
	perCategory, err := s.repo.countsByCategory(ctx)
	if err != nil {
		return statsResult{}, err
	}
	for _, status := range []string{"pending", "approved", "rejected"} {
		if _, ok := perStatus[status]; !ok {
			perStatus[status] = 0
		}
	}
	return statsResult{Total: total, TotalUser: users, PerStatus: perStatus, PerCategory: perCategory}, nil
}

func validateReport(in reportInput) (map[string]string, string) {
	f := map[string]string{}
	raw := strings.TrimSpace(in.ReportedURL)
	u, err := url.Parse(raw)
	domain := ""
	if err != nil || len(raw) > 2048 || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		f["reported_url"] = "URL tidak valid."
	} else {
		domain = strings.ToLower(u.Hostname())
		if len(domain) > 255 {
			f["reported_url"] = "Hostname terlalu panjang."
		}
		q, e := url.ParseQuery(u.RawQuery)
		if e != nil {
			f["reported_url"] = "URL tidak valid."
		}
		for k := range q {
			switch strings.ToLower(k) {
			case "token", "key", "apikey", "password", "pass", "session", "auth", "code":
				f["reported_url"] = "URL berisi parameter sensitif."
			}
		}
	}
	n := utf8.RuneCountInString(strings.TrimSpace(in.Title))
	if n < 10 || n > 150 {
		f["title"] = "Judul wajib 10–150 karakter."
	}
	n = utf8.RuneCountInString(strings.TrimSpace(in.Description))
	if n < 20 || n > 2000 {
		f["description"] = "Deskripsi wajib 20–2000 karakter."
	}
	if in.CategoryID <= 0 {
		f["category_id"] = "Kategori wajib dipilih."
	}
	return f, domain
}

func validateCategory(in categoryInput) map[string]string {
	f := map[string]string{}
	n := utf8.RuneCountInString(in.Name)
	if n < 3 || n > 100 {
		f["name"] = "Nama kategori wajib 3–100 karakter."
	}
	if utf8.RuneCountInString(in.Description) > 500 {
		f["description"] = "Deskripsi maksimal 500 karakter."
	}
	return f
}

func categoryDesc(in categoryInput) any {
	if in.Description == "" {
		return nil
	}
	return in.Description
}
