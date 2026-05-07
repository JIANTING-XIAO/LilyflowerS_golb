package dto

type DashboardSummary struct {
	PublishedArticleCount int64 `json:"publishedArticleCount"`
	DraftArticleCount     int64 `json:"draftArticleCount"`
	RevokedCommentCount   int64 `json:"revokedCommentCount"`
	TotalCommentCount     int64 `json:"totalCommentCount"`
	TotalArticleViews     int64 `json:"totalArticleViews"`
	TotalVisitors         int64 `json:"totalVisitors"`
	TodayVisitors         int64 `json:"todayVisitors"`
}

type DailyVisitorStat struct {
	Date           string `json:"date"`
	UniqueVisitors int64  `json:"uniqueVisitors"`
	RequestCount   int64  `json:"requestCount"`
}

type TopArticleStat struct {
	ID        uint64 `json:"id"`
	Title     string `json:"title"`
	ViewCount int64  `json:"viewCount"`
}

type DashboardResponse struct {
	Summary       DashboardSummary   `json:"summary"`
	DailyVisitors []DailyVisitorStat `json:"dailyVisitors"`
	TopArticles   []TopArticleStat   `json:"topArticles"`
}

type CommentFilter struct {
	Page      int
	PageSize  int
	Status    string
	ArticleID uint64
}

type AdminCommentItem struct {
	ID           uint64 `json:"id"`
	ArticleID    uint64 `json:"articleId"`
	ArticleTitle string `json:"articleTitle"`
	ParentID     uint64 `json:"parentId"`
	Nickname     string `json:"nickname"`
	Email        string `json:"email,omitempty"`
	Website      string `json:"website,omitempty"`
	Content      string `json:"content"`
	IP           string `json:"ip,omitempty"`
	Status       string `json:"status"`
	CreatedAt    string `json:"createdAt"`
}

type AdminCommentListResponse struct {
	List       []AdminCommentItem `json:"list"`
	Page       int                `json:"page"`
	PageSize   int                `json:"pageSize"`
	Total      int64              `json:"total"`
	TotalPages int                `json:"totalPages"`
}

type ReviewCommentRequest struct {
	Status string `json:"status" binding:"required"`
}

type SaveCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug" binding:"required"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
}

type SaveTagRequest struct {
	Name string `json:"name" binding:"required"`
	Slug string `json:"slug" binding:"required"`
}
