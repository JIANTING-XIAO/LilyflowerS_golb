package model

type User struct {
	BaseModel
	Username     string    `gorm:"size:64;not null;uniqueIndex"`
	PasswordHash string    `gorm:"size:255;not null"`
	Nickname     string    `gorm:"size:64;not null"`
	Avatar       string    `gorm:"size:255"`
	Bio          string    `gorm:"size:255"`
	Email        string    `gorm:"size:128"`
	Role         string    `gorm:"size:32;not null;default:author"`
	Status       int8      `gorm:"not null;default:1"`
	Articles     []Article `gorm:"foreignKey:AuthorID"`
}

func (User) TableName() string {
	return "users"
}
