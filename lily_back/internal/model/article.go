package model

import "time"

type Article struct {
	BaseModel
	Title        string     `gorm:"size:255;not null"`
	Slug         string     `gorm:"size:255;not null;uniqueIndex"`
	Summary      string     `gorm:"size:500"`
	Content      string     `gorm:"type:longtext;not null"`
	CoverImage   string     `gorm:"size:255"`
	AuthorID     uint64     `gorm:"not null;index"`
	Author       User       `gorm:"foreignKey:AuthorID"`
	CategoryID   uint64     `gorm:"not null;index"`
	Category     Category   `gorm:"foreignKey:CategoryID"`
	Status       string     `gorm:"size:32;not null;default:draft;index"`
	IsSticky     bool       `gorm:"not null;default:false;index"`
	AllowComment bool       `gorm:"not null;default:true"`
	WordCount    int        `gorm:"not null;default:0"`
	ViewCount    int        `gorm:"not null;default:0"`
	LikeCount    int        `gorm:"not null;default:0"`
	PublishedAt  *time.Time `gorm:"index"`
	Tags         []Tag      `gorm:"many2many:article_tags;"`
	Comments     []Comment  `gorm:"foreignKey:ArticleID"`
}

func (Article) TableName() string {
	return "articles"
}
