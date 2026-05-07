package model

type Tag struct {
	BaseModel
	Name     string    `gorm:"size:64;not null;uniqueIndex"`
	Slug     string    `gorm:"size:64;not null;uniqueIndex"`
	Articles []Article `gorm:"many2many:article_tags;"`
}

func (Tag) TableName() string {
	return "tags"
}
