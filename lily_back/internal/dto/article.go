package dto

type ArticleListItem struct {
	ID          uint64      `json:"id"`
	Title       string      `json:"title"`
	Slug        string      `json:"slug"`
	Summary     string      `json:"summary"`
	CoverImage  string      `json:"coverImage,omitempty"`
	Category    string      `json:"category"`
	Tags        []string    `json:"tags"`
	WordCount   int         `json:"wordCount"`
	PublishedAt string      `json:"publishedAt"`
	IsSticky    bool        `json:"isSticky"`
	Author      *AuthorCard `json:"author,omitempty"`
	ImageType   string      `json:"imageType,omitempty"`
}

type ArticleDetail struct {
	ID           uint64      `json:"id"`
	Title        string      `json:"title"`
	Slug         string      `json:"slug"`
	Summary      string      `json:"summary"`
	Content      string      `json:"content"`
	CoverImage   string      `json:"coverImage,omitempty"`
	Category     string      `json:"category"`
	Tags         []string    `json:"tags"`
	WordCount    int         `json:"wordCount"`
	PublishedAt  string      `json:"publishedAt"`
	IsSticky     bool        `json:"isSticky"`
	AllowComment bool        `json:"allowComment"`
	ViewCount    int         `json:"viewCount"`
	LikeCount    int         `json:"likeCount"`
	Author       *AuthorCard `json:"author,omitempty"`
}

type AuthorCard struct {
	Name   string `json:"name"`
	Avatar string `json:"avatar,omitempty"`
	Bio    string `json:"bio,omitempty"`
}

type ArticleArchiveItem struct {
	ID          uint64   `json:"id"`
	Title       string   `json:"title"`
	Slug        string   `json:"slug"`
	PublishedAt string   `json:"publishedAt"`
	Tags        []string `json:"tags"`
}

type ArticleCalendarItem struct {
	ID          uint64 `json:"id"`
	Title       string `json:"title"`
	PublishedAt string `json:"publishedAt"`
	Day         int    `json:"day"`
}

type ArticleListResponse struct {
	List       []ArticleListItem `json:"list"`
	Page       int               `json:"page"`
	PageSize   int               `json:"pageSize"`
	Total      int64             `json:"total"`
	TotalPages int               `json:"totalPages"`
}

type ArticleFilter struct {
	Page     int
	PageSize int
	Query    string
	Category string
	Tag      string
	Status   string
}

type AdminArticleItem struct {
	ID           uint64      `json:"id"`
	Title        string      `json:"title"`
	Slug         string      `json:"slug"`
	Summary      string      `json:"summary"`
	Content      string      `json:"content"`
	CoverImage   string      `json:"coverImage,omitempty"`
	CategoryID   uint64      `json:"categoryId"`
	Category     string      `json:"category"`
	Tags         []TagOption `json:"tags"`
	Author       *AuthorCard `json:"author,omitempty"`
	Status       string      `json:"status"`
	IsSticky     bool        `json:"isSticky"`
	AllowComment bool        `json:"allowComment"`
	WordCount    int         `json:"wordCount"`
	PublishedAt  string      `json:"publishedAt"`
	CreatedAt    string      `json:"createdAt"`
	UpdatedAt    string      `json:"updatedAt"`
}

type AdminArticleListResponse struct {
	List       []AdminArticleItem `json:"list"`
	Page       int                `json:"page"`
	PageSize   int                `json:"pageSize"`
	Total      int64              `json:"total"`
	TotalPages int                `json:"totalPages"`
}

type SaveArticleRequest struct {
	Title        string   `json:"title" binding:"required"`
	Slug         string   `json:"slug" binding:"required"`
	Summary      string   `json:"summary"`
	Content      string   `json:"content" binding:"required"`
	CoverImage   string   `json:"coverImage"`
	CategoryID   uint64   `json:"categoryId" binding:"required"`
	TagIDs       []uint64 `json:"tagIds"`
	Status       string   `json:"status"`
	IsSticky     bool     `json:"isSticky"`
	AllowComment bool     `json:"allowComment"`
	PublishedAt  string   `json:"publishedAt"`
}

type AIDraftGenerateRequest struct {
	Topic        string   `json:"topic" binding:"required"`
	CategoryID   uint64   `json:"categoryId" binding:"required"`
	TagIDs       []uint64 `json:"tagIds"`
	Keywords     []string `json:"keywords"`
	Tone         string   `json:"tone"`
	Audience     string   `json:"audience"`
	Outline      []string `json:"outline"`
	SummaryHint  string   `json:"summaryHint"`
	CoverImage   string   `json:"coverImage"`
	AllowComment *bool    `json:"allowComment"`
}

type AIDraftGenerateResponse struct {
	Article       AdminArticleItem `json:"article"`
	Provider      string           `json:"provider"`
	Model         string           `json:"model"`
	PromptPreview string           `json:"promptPreview"`
}
