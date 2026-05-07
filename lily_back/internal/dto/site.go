package dto

type SiteProfile struct {
	Name     string       `json:"name"`
	Subtitle string       `json:"subtitle,omitempty"`
	Avatar   string       `json:"avatar,omitempty"`
	Bio      string       `json:"bio,omitempty"`
	Socials  []SocialLink `json:"socials,omitempty"`
	Stats    []StatBlock  `json:"stats,omitempty"`
	Notice   NoticeBlock  `json:"notice"`
	SiteName string       `json:"siteName,omitempty"`
	Hero     HeroBlock    `json:"hero"`
}

type SocialLink struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Icon string `json:"icon,omitempty"`
}

type StatBlock struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type NoticeBlock struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Button  string `json:"button,omitempty"`
}

type HeroBlock struct {
	Title           string `json:"title"`
	Subtitle        string `json:"subtitle"`
	BackgroundImage string `json:"backgroundImage,omitempty"`
}

type AboutResponse struct {
	Name     string         `json:"name"`
	Title    string         `json:"title"`
	Avatar   string         `json:"avatar,omitempty"`
	Bio      string         `json:"bio"`
	Socials  []SocialLink   `json:"socials,omitempty"`
	Skills   []SkillItem    `json:"skills,omitempty"`
	Timeline []TimelineItem `json:"timeline,omitempty"`
	Projects []ProjectItem  `json:"projects,omitempty"`
}

type SkillItem struct {
	Label    string `json:"label"`
	Progress int    `json:"progress"`
}

type TimelineItem struct {
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Date        string `json:"date"`
	Description string `json:"description"`
}

type ProjectItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Stars       int    `json:"stars"`
}

type SiteStatsResponse struct {
	ArticleCount  int64 `json:"articleCount"`
	CategoryCount int64 `json:"categoryCount"`
	TagCount      int64 `json:"tagCount"`
	CommentCount  int64 `json:"commentCount"`
}

type TagItem struct {
	ID           uint64 `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	ArticleCount int64  `json:"articleCount,omitempty"`
}

type TagOption struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CategoryItem struct {
	ID           uint64 `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Description  string `json:"description,omitempty"`
	ArticleCount int64  `json:"articleCount,omitempty"`
}
