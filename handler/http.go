package handler

import (
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Raghukingmaker/url-shortener/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

type shortenRequest struct {
	URL         string `json:"url" binding:"required"`
	CustomAlias string `json:"custom_alias,omitempty"`
}

func (h *Handler) Shorten(c *gin.Context) {
	var req shortenRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	// You can get user info from auth context in a real app
	createdBy := c.GetString("user_id") // Will be empty if not authenticated

	u, err := h.svc.Shorten(req.URL, service.ShortenOptions{
		CustomAlias: req.CustomAlias,
		CreatedBy:   createdBy,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build short URL from BASE_URL if provided, otherwise fallback to localhost:PORT
	base := os.Getenv("BASE_URL")
	if base == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		base = "http://localhost:" + port
	}

	c.JSON(http.StatusOK, gin.H{
		"short_url":     base + "/" + u.ShortCode,
		"original":      u.OriginalURL,
		"custom_alias":  u.CustomAlias,
		"click_count":   u.ClickCount,
		"created_at":    u.CreatedAt,
		"last_accessed": u.LastAccessedAt,
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")
	clientIP := c.ClientIP()

	u, err := h.svc.Resolve(code, clientIP)
	if err != nil {
		status := http.StatusNotFound
		if err == service.ErrRateLimit {
			status = http.StatusTooManyRequests
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, u.OriginalURL)
}

func (h *Handler) ListURLs(c *gin.Context) {
	// This could be protected by authentication middleware
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))

	urls, err := h.svc.List(service.ListOptions{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list URLs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"urls": urls})
}

func (h *Handler) GetStats(c *gin.Context) {
	// This could be protected by authentication middleware
	fromStr := c.DefaultQuery("from", time.Now().AddDate(0, 0, -1).Format(time.RFC3339))
	toStr := c.DefaultQuery("to", time.Now().Format(time.RFC3339))

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from date"})
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid to date"})
		return
	}

	clicks, err := h.svc.GetStats(from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"period": map[string]string{
			"from": from.Format(time.RFC3339),
			"to":   to.Format(time.RFC3339),
		},
		"total_clicks": clicks,
	})
}
