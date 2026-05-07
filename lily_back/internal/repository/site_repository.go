package repository

import (
	"lily_blog/lily_back/internal/model"

	"gorm.io/gorm"
)

type SiteRepository struct {
	db *gorm.DB
}

func NewSiteRepository(db *gorm.DB) *SiteRepository {
	return &SiteRepository{db: db}
}

func (r *SiteRepository) GetConfigMap() (map[string]string, error) {
	var configs []model.SiteConfig
	if err := r.db.Find(&configs).Error; err != nil {
		return nil, err
	}

	result := make(map[string]string, len(configs))
	for _, item := range configs {
		result[item.ConfigKey] = item.ConfigValue
	}

	return result, nil
}
