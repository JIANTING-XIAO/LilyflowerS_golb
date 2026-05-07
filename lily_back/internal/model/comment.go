package model

type Comment struct {
	BaseModel
	ArticleID uint64 `gorm:"not null;index"`
	ParentID  uint64 `gorm:"not null;default:0;index"`
	Nickname  string `gorm:"size:64;not null"`
	Email     string `gorm:"size:128"`
	Website   string `gorm:"size:255"`
	Content   string `gorm:"type:text;not null"`
	IP        string `gorm:"size:64"`
	Status    string `gorm:"size:32;not null;default:approved"`
}

func (Comment) TableName() string {
	return "comments"
}
