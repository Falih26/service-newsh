package article

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type Store struct {
	mu       sync.RWMutex
	seq      int
	articles []Article
}

func NewStore() *Store {
	return &Store{
		seq: 2,
		articles: []Article{
			{
				ID:          "ART-001",
				Title:       "Introducing Unified OAuth 2.0 Authentication for FABD APIs",
				Category:    "Platform Update",
				Author:      "FABD Engineering",
				Content:     "Developers can now issue standardized JWT tokens with fine-grained scope enforcement across every product in the ecosystem.",
				PublishedAt: "2026-11-30T08:00:00Z",
			},
			{
				ID:          "ART-002",
				Title:       "Best Practices for Securing API Access Scopes",
				Category:    "Security",
				Author:      "Security Team",
				Content:     "Apply least-privilege scopes so each application token only grants access to the exact endpoints it needs.",
				PublishedAt: "2026-11-30T09:30:00Z",
			},
		},
	}
}

func (s *Store) List() []Article {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]Article, len(s.articles))
	copy(items, s.articles)
	return items
}

func (s *Store) GetByID(id string) (*Article, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, art := range s.articles {
		if strings.EqualFold(art.ID, id) {
			copyArt := art
			return &copyArt, true
		}
	}
	return nil, false
}

func (s *Store) Create(req PublishRequest) Article {
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "General"
	}
	author := strings.TrimSpace(req.Author)
	if author == "" {
		author = "Editorial Author"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	created := Article{
		ID:          fmt.Sprintf("ART-%03d", s.seq),
		Title:       strings.TrimSpace(req.Title),
		Category:    category,
		Author:      author,
		Content:     strings.TrimSpace(req.Content),
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
	}
	s.articles = append(s.articles, created)
	return created
}

func (s *Store) Delete(id string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, art := range s.articles {
		if strings.EqualFold(art.ID, id) {
			deletedID := art.ID
			s.articles = append(s.articles[:i], s.articles[i+1:]...)
			return deletedID, true
		}
	}
	return "", false
}
