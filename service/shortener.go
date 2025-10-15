package service

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/Raghukingmaker/url-shortener/cache"
	"github.com/Raghukingmaker/url-shortener/model"
	"github.com/Raghukingmaker/url-shortener/repository"
	"github.com/Raghukingmaker/url-shortener/utils"
)

var (
	ErrInvalidURL = errors.New("invalid URL")
	ErrNotFound   = errors.New("URL not found")
	ErrRateLimit  = errors.New("rate limit exceeded")
)

type Service struct {
	repo  *repository.Repository
	cache *cache.Cache
}

type ShortenOptions struct {
	CustomAlias string
	CreatedBy   string
}

type ListOptions struct {
	Page     int
	PageSize int
}

func NewService(repo *repository.Repository, cache *cache.Cache) *Service {
	return &Service{repo: repo, cache: cache}
}

func (s *Service) Shorten(longURL string, opts ShortenOptions) (*model.URL, error) {
	ctx := context.Background()

	// validate
	_, err := url.ParseRequestURI(longURL)
	if err != nil {
		return nil, ErrInvalidURL
	}

	// check existing from cache first, then database
	cacheKey := "url:" + longURL
	if existing, err := s.cache.Get(ctx, cacheKey); err == nil && existing != nil {
		return existing, nil
	}

	existing, _ := s.repo.GetByOriginalURL(longURL)
	if existing != nil {
		// Cache the result for future requests
		s.cache.Set(ctx, cacheKey, existing, 24*time.Hour)
		return existing, nil
	}

	code := opts.CustomAlias
	if code == "" {
		code = utils.GenerateShortCode(6)
	}

	urlModel := &model.URL{
		ShortCode:   code,
		CustomAlias: opts.CustomAlias,
		OriginalURL: longURL,
		CreatedAt:   time.Now(),
		CreatedBy:   opts.CreatedBy,
	}

	if err := s.repo.Create(urlModel); err != nil {
		return nil, err
	}

	// Cache the new URL
	s.cache.Set(ctx, cacheKey, urlModel, 24*time.Hour)
	s.cache.Set(ctx, "code:"+code, urlModel, 24*time.Hour)

	return urlModel, nil
}

func (s *Service) Resolve(code string, ip string) (*model.URL, error) {
	ctx := context.Background()

	// Check rate limit (100 requests per minute per IP)
	allowed, err := s.repo.CheckRateLimit(ip, 100, time.Minute)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrRateLimit
	}

	// Try cache first
	cacheKey := "code:" + code
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != nil {
		return cached, nil
	}

	// If not in cache, get from database
	u, err := s.repo.GetByShortCode(code)
	if err != nil || u == nil {
		return nil, ErrNotFound
	}

	// Cache the result
	s.cache.Set(ctx, cacheKey, u, 24*time.Hour)
	return u, nil
}

func (s *Service) List(opts ListOptions) ([]model.URL, error) {
	return s.repo.List(repository.ListOptions{
		Page:     opts.Page,
		PageSize: opts.PageSize,
	})
}

func (s *Service) GetStats(from, to time.Time) (int64, error) {
	return s.repo.GetClickStats(from, to)
}
