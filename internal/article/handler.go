package article

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

// ListArticles handles GET /api/v1/newsh/articles (scope: "List Articles").
func (h *Handler) ListArticles(c *gin.Context) {
	items := h.store.List()
	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"api":    c.GetString("oauth_api"),
		"client": c.GetString("oauth_subject"),
		"total":  len(items),
		"data":   items,
	})
}

// GetArticle handles GET /api/v1/newsh/articles/:articleId (scope: "Get Article Detail").
func (h *Handler) GetArticle(c *gin.Context) {
	id := strings.TrimSpace(c.Param("articleId"))
	art, found := h.store.GetByID(id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  false,
			"message": fmt.Sprintf("article %s not found", id),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"api":    c.GetString("oauth_api"),
		"client": c.GetString("oauth_subject"),
		"data":   art,
	})
}

// PublishArticle handles POST /api/v1/newsh/articles (scope: "Publish Article").
func (h *Handler) PublishArticle(c *gin.Context) {
	var req PublishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "title and content are required",
		})
		return
	}

	created := h.store.Create(req)
	c.JSON(http.StatusCreated, gin.H{
		"status":  true,
		"message": "article published successfully",
		"client":  c.GetString("oauth_subject"),
		"data":    created,
	})
}

// DeleteArticle handles DELETE /api/v1/newsh/articles/:articleId (scope: "Delete Article").
func (h *Handler) DeleteArticle(c *gin.Context) {
	id := strings.TrimSpace(c.Param("articleId"))
	deletedID, found := h.store.Delete(id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  false,
			"message": fmt.Sprintf("article %s not found", id),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": fmt.Sprintf("article %s deleted", deletedID),
		"client":  c.GetString("oauth_subject"),
	})
}
