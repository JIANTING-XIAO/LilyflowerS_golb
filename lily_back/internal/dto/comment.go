package dto

type CommentItem struct {
	ID        uint64 `json:"id"`
	ArticleID uint64 `json:"articleId"`
	ParentID  uint64 `json:"parentId"`
	Nickname  string `json:"nickname"`
	Website   string `json:"website,omitempty"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

type CreateCommentRequest struct {
	ParentID uint64 `json:"parentId"`
	Nickname string `json:"nickname" binding:"required"`
	Email    string `json:"email"`
	Website  string `json:"website"`
	Content  string `json:"content" binding:"required"`
}
