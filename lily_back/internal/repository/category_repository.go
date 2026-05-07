package repository

import (
	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/model"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Count() (int64, error) {
	var total int64
	err := r.db.Model(&model.Category{}).Count(&total).Error
	return total, err
}

func (r *CategoryRepository) ListAll() ([]dto.CategoryItem, error) {
	var categories []dto.CategoryItem
	err := r.db.Model(&model.Category{}).
		Select("categories.id, categories.name, categories.slug, categories.description, COUNT(articles.id) AS article_count").
		Joins("LEFT JOIN articles ON articles.category_id = categories.id AND articles.status = ?", "published").
		Group("categories.id, categories.name, categories.slug, categories.description").
		Order("categories.sort ASC, categories.id ASC").
		Scan(&categories).Error
	return categories, err
}

func (r *CategoryRepository) Exists(id uint64) (bool, error) {
	var count int64
	if err := r.db.Model(&model.Category{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CategoryRepository) GetByID(id uint64) (*model.Category, error) {
	var category model.Category
	if err := r.db.First(&category, id).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepository) Create(category *model.Category) error {
	return r.db.Create(category).Error
}

func (r *CategoryRepository) Update(category *model.Category) error {
	return r.db.Save(category).Error
}

func (r *CategoryRepository) Delete(id uint64) error {
	return r.db.Delete(&model.Category{}, id).Error
}

func (r *CategoryRepository) ArticleCount(id uint64) (int64, error) {
	var total int64
	err := r.db.Model(&model.Article{}).Where("category_id = ?", id).Count(&total).Error
	return total, err
}
