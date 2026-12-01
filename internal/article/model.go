package article

type Article struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Author      string `json:"author"`
	Content     string `json:"content"`
	PublishedAt string `json:"published_at"`
}

type PublishRequest struct {
	Title    string `json:"title" binding:"required"`
	Category string `json:"category"`
	Author   string `json:"author"`
	Content  string `json:"content" binding:"required"`
}
