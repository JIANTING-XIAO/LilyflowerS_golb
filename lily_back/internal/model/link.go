package model

type Link struct {
	BaseModel
	Name        string `gorm:"size:64;not null"`
	URL         string `gorm:"size:255;not null"`
	Description string `gorm:"size:255"`
	Logo        string `gorm:"size:255"`
	Sort        int    `gorm:"not null;default:0"`
	Status      int8   `gorm:"not null;default:1"`
}

func (Link) TableName() string {
	return "links"
}
