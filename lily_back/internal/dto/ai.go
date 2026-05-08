package dto

type GenerateArticleDraftRequest struct {
	Topic    string   `json:"topic" binding:"required"`
	Keywords []string `json:"keywords"`
	Tone     string   `json:"tone"`
	Category string   `json:"category"`
}

type GenerateArticleDraftResponse struct {
	Title             string   `json:"title"`
	Slug              string   `json:"slug"`
	Summary           string   `json:"summary"`
	Content           string   `json:"content"`
	SuggestedCategory string   `json:"suggestedCategory,omitempty"`
	SuggestedTags     []string `json:"suggestedTags,omitempty"`
}
