package repository

import (
	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/model"

	"gorm.io/gorm"
)

type TagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

func (r *TagRepository) ListAll() ([]model.Tag, error) {
	var tags []model.Tag
	err := r.db.Order("name ASC").Find(&tags).Error
	return tags, err
}

func (r *TagRepository) ListWithCount() ([]dto.TagItem, error) {
	var tags []dto.TagItem
	err := r.db.Model(&model.Tag{}).
		Select("tags.id, tags.name, tags.slug, COUNT(article_tags.article_id) AS article_count").
		Joins("LEFT JOIN article_tags ON article_tags.tag_id = tags.id").
		Joins("LEFT JOIN articles ON articles.id = article_tags.article_id AND articles.status = ?", "published").
		Group("tags.id, tags.name, tags.slug").
		Order("tags.name ASC").
		Scan(&tags).Error
	return tags, err
}

func (r *TagRepository) Count() (int64, error) {
	var total int64
	err := r.db.Model(&model.Tag{}).Count(&total).Error
	return total, err
}

func (r *TagRepository) FindByIDs(ids []uint64) ([]model.Tag, error) {
	if len(ids) == 0 {
		return []model.Tag{}, nil
	}
	var tags []model.Tag
	err := r.db.Where("id IN ?", ids).Find(&tags).Error
	return tags, err
}

func (r *TagRepository) GetByID(id uint64) (*model.Tag, error) {
	var tag model.Tag
	if err := r.db.First(&tag, id).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

func (r *TagRepository) Create(tag *model.Tag) error {
	return r.db.Create(tag).Error
}

func (r *TagRepository) Update(tag *model.Tag) error {
	return r.db.Save(tag).Error
}

func (r *TagRepository) Delete(id uint64) error {
	return r.db.Delete(&model.Tag{}, id).Error
}

func (r *TagRepository) ArticleCount(id uint64) (int64, error) {
	var total int64
	err := r.db.Table("article_tags").Where("tag_id = ?", id).Count(&total).Error
	return total, err
}
