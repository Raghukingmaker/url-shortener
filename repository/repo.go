package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Raghukingmaker/url-shortener/model"
	"github.com/jackc/pgx/v4"
)

var (
	ErrNotFound  = errors.New("record not found")
	ErrDuplicate = errors.New("duplicate short code")
)

type Repository struct {
	db *pgx.Conn
}

type ListOptions struct {
	Page     int
	PageSize int
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByOriginalURL(url string) (*model.URL, error) {
	var u model.URL
	err := r.db.QueryRow(context.Background(),
		`SELECT id, original_url, short_code, custom_alias, click_count, 
		created_at, last_accessed_at, created_by 
		FROM urls WHERE original_url = $1`,
		url).Scan(&u.ID, &u.OriginalURL, &u.ShortCode, &u.CustomAlias,
		&u.ClickCount, &u.CreatedAt, &u.LastAccessedAt, &u.CreatedBy)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func (r *Repository) GetByShortCode(code string) (*model.URL, error) {
	var u model.URL
	now := time.Now()
	tx, err := r.db.Begin(context.Background())
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())

	err = tx.QueryRow(context.Background(),
		`SELECT id, original_url, short_code, custom_alias, click_count, 
		created_at, last_accessed_at, created_by 
		FROM urls WHERE short_code = $1 OR custom_alias = $1`,
		code).Scan(&u.ID, &u.OriginalURL, &u.ShortCode, &u.CustomAlias,
		&u.ClickCount, &u.CreatedAt, &u.LastAccessedAt, &u.CreatedBy)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Update click count and last accessed time
	_, err = tx.Exec(context.Background(),
		`UPDATE urls SET click_count = click_count + 1, last_accessed_at = $1 
		WHERE id = $2`,
		now, u.ID)
	if err != nil {
		return nil, err
	}

	err = tx.Commit(context.Background())
	if err != nil {
		return nil, err
	}

	u.ClickCount++
	u.LastAccessedAt = &now
	return &u, nil
}

func (r *Repository) Create(u *model.URL) error {
	return r.db.QueryRow(context.Background(),
		`INSERT INTO urls (original_url, short_code, custom_alias, created_at, created_by)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		u.OriginalURL, u.ShortCode, u.CustomAlias, u.CreatedAt, u.CreatedBy).Scan(&u.ID)
}

func (r *Repository) List(opts ListOptions) ([]model.URL, error) {
	if opts.PageSize <= 0 {
		opts.PageSize = 10
	}
	if opts.Page <= 0 {
		opts.Page = 1
	}
	offset := (opts.Page - 1) * opts.PageSize

	rows, err := r.db.Query(context.Background(),
		`SELECT id, original_url, short_code, custom_alias, click_count, 
		created_at, last_accessed_at, created_by 
		FROM urls ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		opts.PageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []model.URL
	for rows.Next() {
		var u model.URL
		err := rows.Scan(&u.ID, &u.OriginalURL, &u.ShortCode, &u.CustomAlias,
			&u.ClickCount, &u.CreatedAt, &u.LastAccessedAt, &u.CreatedBy)
		if err != nil {
			return nil, err
		}
		urls = append(urls, u)
	}
	return urls, nil
}

func (r *Repository) GetClickStats(from, to time.Time) (int64, error) {
	var total int64
	err := r.db.QueryRow(context.Background(),
		`SELECT COALESCE(SUM(click_count), 0) FROM urls 
		WHERE last_accessed_at BETWEEN $1 AND $2`,
		from, to).Scan(&total)
	return total, err
}

func (r *Repository) CheckRateLimit(ip string, limit int, window time.Duration) (bool, error) {
	tx, err := r.db.Begin(context.Background())
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())

	var count int
	var windowStart time.Time
	now := time.Now()
	windowCutoff := now.Add(-window)

	err = tx.QueryRow(context.Background(),
		`SELECT request_count, window_start FROM rate_limits WHERE ip_address = $1`,
		ip).Scan(&count, &windowStart)

	if err == pgx.ErrNoRows {
		_, err = tx.Exec(context.Background(),
			`INSERT INTO rate_limits (ip_address, request_count, window_start) 
			VALUES ($1, 1, $2)`,
			ip, now)
		if err != nil {
			return false, err
		}
		return true, tx.Commit(context.Background())
	}
	if err != nil {
		return false, err
	}

	if windowStart.Before(windowCutoff) {
		// Reset window
		_, err = tx.Exec(context.Background(),
			`UPDATE rate_limits SET request_count = 1, window_start = $1 
			WHERE ip_address = $2`,
			now, ip)
		if err != nil {
			return false, err
		}
		return true, tx.Commit(context.Background())
	}

	if count >= limit {
		return false, tx.Commit(context.Background())
	}

	_, err = tx.Exec(context.Background(),
		`UPDATE rate_limits SET request_count = request_count + 1 
		WHERE ip_address = $1`,
		ip)
	if err != nil {
		return false, err
	}

	return true, tx.Commit(context.Background())
}
