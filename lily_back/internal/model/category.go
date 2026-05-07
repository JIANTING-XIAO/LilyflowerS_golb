package model

type Category struct {
	BaseModel
	Name        string    `gorm:"size:64;not null;uniqueIndex"`
	Slug        string    `gorm:"size:64;not null;uniqueIndex"`
	Description string    `gorm:"size:255"`
	Sort        int       `gorm:"not null;default:0"`
	Articles    []Article `gorm:"foreignKey:CategoryID"`
}

func (Category) TableName() string {
	return "categories"
}
