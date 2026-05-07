package model

type SiteConfig struct {
	BaseModel
	ConfigKey   string `gorm:"size:64;not null;uniqueIndex"`
	ConfigValue string `gorm:"type:text;not null"`
	Description string `gorm:"size:255"`
}

func (SiteConfig) TableName() string {
	return "site_configs"
}
