package community

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/go-sql-driver/mysql"
)

const reportSelect = `SELECT r.id,r.user_id,r.category_id,r.reported_url,w.domain,r.title,r.description,r.status,r.published_at,r.created_at,r.updated_at,c.name,u.username FROM reports r JOIN websites w ON w.id=r.website_id JOIN threat_categories c ON c.id=r.category_id JOIN users u ON u.id=r.user_id `

const defaultOrder = "r.created_at DESC, r.id DESC"
const publicOrder = "COALESCE(r.published_at,r.created_at) DESC, r.id DESC"

type rowScanner interface {
	Scan(dest ...any) error
}

type repository struct {
	db *sql.DB
}

func newRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

func scanReport(s rowScanner) (report, error) {
	var r report
	var p, created, updated any
	err := s.Scan(&r.ID, &r.UserID, &r.CategoryID, &r.ReportedURL, &r.Domain, &r.Title, &r.Description, &r.Status, &p, &created, &updated, &r.CategoryName, &r.Username)
	r.PublishedAt = normalizeTime(p)
	r.CreatedAt = normalizeTime(created)
	r.UpdatedAt = normalizeTime(updated)
	return r, err
}

func normalizeTime(v any) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}

func (f listFilter) where() (string, []any) {
	conds := []string{}
	args := []any{}
	if f.published {
		conds = append(conds, "r.status='approved'")
	}
	if f.status != "" {
		conds = append(conds, "r.status=?")
		args = append(args, f.status)
	}
	if f.domain != "" {
		conds = append(conds, "w.domain=?")
		args = append(args, f.domain)
	}
	if f.userID > 0 {
		conds = append(conds, "r.user_id=?")
		args = append(args, f.userID)
	}
	if len(conds) == 0 {
		conds = append(conds, "1=1")
	}
	return strings.Join(conds, " AND "), args
}

func (r *repository) list(ctx context.Context, f listFilter) ([]report, int, error) {
	where, args := f.where()
	total := 0
	if f.perPage > 0 {
		if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM reports r JOIN websites w ON w.id=r.website_id WHERE "+where, args...).Scan(&total); err != nil {
			return nil, 0, err
		}
	}
	order := f.order
	if order == "" {
		order = defaultOrder
	}
	query := reportSelect + " WHERE " + where + " ORDER BY " + order
	queryArgs := append([]any(nil), args...)
	if f.perPage > 0 {
		query += " LIMIT ? OFFSET ?"
		queryArgs = append(queryArgs, f.perPage, (f.page-1)*f.perPage)
	}
	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []report{}
	for rows.Next() {
		item, err := scanReport(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repository) byID(ctx context.Context, id int64) (report, error) {
	return scanReport(r.db.QueryRowContext(ctx, reportSelect+" WHERE r.id=?", id))
}

func (r *repository) approvedByID(ctx context.Context, id int64) (report, error) {
	return scanReport(r.db.QueryRowContext(ctx, reportSelect+" WHERE r.id=? AND r.status='approved'", id))
}

func (r *repository) byIDForUser(ctx context.Context, id, userID int64) (report, error) {
	return scanReport(r.db.QueryRowContext(ctx, reportSelect+" WHERE r.id=? AND r.user_id=?", id, userID))
}

func (r *repository) exists(ctx context.Context, id int64, owner *int64) (bool, error) {
	where := "id=?"
	args := []any{id}
	if owner != nil {
		where += " AND user_id=?"
		args = append(args, *owner)
	}
	var x int
	err := r.db.QueryRowContext(ctx, "SELECT 1 FROM reports WHERE "+where, args...).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func upsertWebsite(ctx context.Context, tx *sql.Tx, hostname string) (int64, error) {
	if _, err := tx.ExecContext(ctx, "INSERT INTO websites (domain) VALUES (?) ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)", hostname); err != nil {
		return 0, err
	}
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM websites WHERE domain=?", hostname).Scan(&id)
	return id, err
}

func (r *repository) create(ctx context.Context, p createReportParams) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	websiteID, err := upsertWebsite(ctx, tx, p.hostname)
	if err != nil {
		return 0, err
	}
	result, err := tx.ExecContext(ctx, "INSERT INTO reports (user_id,website_id,category_id,reported_url,title,description,status,published_at) VALUES (?,?,?,?,?,?,?,IF(?='approved',CURRENT_TIMESTAMP,NULL))", p.userID, websiteID, p.categoryID, p.reportedURL, p.title, p.description, p.status, p.status)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *repository) update(ctx context.Context, p updateReportParams) (bool, error) {
	where := "id=?"
	args := []any{p.id}
	if p.owner != nil {
		where += " AND user_id=?"
		args = append(args, *p.owner)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	websiteID, err := upsertWebsite(ctx, tx, p.hostname)
	if err != nil {
		return false, err
	}
	statusUpdate := ""
	if p.resetPending {
		statusUpdate = ",status='pending',published_at=NULL"
	}
	vals := []any{websiteID, p.categoryID, p.reportedURL, p.title, p.description}
	vals = append(vals, args...)
	result, err := tx.ExecContext(ctx, "UPDATE reports SET website_id=?,category_id=?,reported_url=?,title=?,description=?"+statusUpdate+",updated_at=CURRENT_TIMESTAMP WHERE "+where, vals...)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		// MySQL can report zero for an unchanged row; confirm ownership inside transaction.
		var x int
		e := tx.QueryRowContext(ctx, "SELECT 1 FROM reports WHERE "+where, args...).Scan(&x)
		if errors.Is(e, sql.ErrNoRows) {
			return false, nil
		}
		if e != nil {
			return false, e
		}
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (r *repository) delete(ctx context.Context, id int64, owner *int64) (bool, error) {
	where := "id=?"
	args := []any{id}
	if owner != nil {
		where += " AND user_id=?"
		args = append(args, *owner)
	}
	result, err := r.db.ExecContext(ctx, "DELETE FROM reports WHERE "+where, args...)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

func (r *repository) setStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE reports SET status=?,published_at=IF(?='approved',CURRENT_TIMESTAMP,NULL),updated_at=CURRENT_TIMESTAMP WHERE id=?", status, status, id)
	return err
}

func (r *repository) categoryExists(ctx context.Context, id int64) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM threat_categories WHERE id=?", id).Scan(&n)
	return n > 0, err
}

func (r *repository) listCategories(ctx context.Context) ([]category, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id,name,description FROM threat_categories ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []category{}
	for rows.Next() {
		var v category
		if err = rows.Scan(&v.ID, &v.Name, &v.Description); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *repository) categoryByID(ctx context.Context, id int64) (category, error) {
	var v category
	err := r.db.QueryRowContext(ctx, "SELECT id,name,description FROM threat_categories WHERE id=?", id).Scan(&v.ID, &v.Name, &v.Description)
	return v, err
}

func categoryWriteError(err error) error {
	var e *mysql.MySQLError
	if errors.As(err, &e) {
		switch e.Number {
		case 1062:
			return ErrDuplicateCategory
		case 1451:
			return ErrCategoryInUse
		}
	}
	return err
}

func (r *repository) createCategory(ctx context.Context, name string, description any) (int64, error) {
	result, err := r.db.ExecContext(ctx, "INSERT INTO threat_categories (name,description) VALUES (?,?)", name, description)
	if err != nil {
		return 0, categoryWriteError(err)
	}
	return result.LastInsertId()
}

func (r *repository) updateCategory(ctx context.Context, id int64, name string, description any) error {
	_, err := r.db.ExecContext(ctx, "UPDATE threat_categories SET name=?,description=? WHERE id=?", name, description, id)
	return categoryWriteError(err)
}

func (r *repository) deleteCategory(ctx context.Context, id int64) (bool, error) {
	result, err := r.db.ExecContext(ctx, "DELETE FROM threat_categories WHERE id=?", id)
	if err != nil {
		return false, categoryWriteError(err)
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

func (r *repository) reportCount(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM reports").Scan(&n)
	return n, err
}

func (r *repository) userCount(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

func (r *repository) countsByStatus(ctx context.Context) (map[string]int, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT status,COUNT(*) FROM reports GROUP BY status")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err = rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		counts[status] = n
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

func (r *repository) countsByCategory(ctx context.Context) ([]categoryCount, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT c.name,COUNT(r.id) FROM threat_categories c LEFT JOIN reports r ON r.category_id=c.id GROUP BY c.id,c.name ORDER BY c.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []categoryCount{}
	for rows.Next() {
		var item categoryCount
		if err = rows.Scan(&item.Name, &item.Total); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}
