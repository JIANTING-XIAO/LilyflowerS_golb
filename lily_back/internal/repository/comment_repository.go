package repository

import (
	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/model"

	"gorm.io/gorm"
)

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) CountApproved() (int64, error) {
	var total int64
	err := r.db.Model(&model.Comment{}).Where("status = ?", "approved").Count(&total).Error
	return total, err
}

func (r *CommentRepository) ListApprovedByArticleID(articleID uint64) ([]model.Comment, error) {
	var comments []model.Comment
	err := r.db.Where("article_id = ? AND status = ?", articleID, "approved").Order("created_at ASC").Find(&comments).Error
	return comments, err
}

func (r *CommentRepository) Create(comment *model.Comment) error {
	return r.db.Create(comment).Error
}

func (r *CommentRepository) CountAll() (int64, error) {
	var total int64
	err := r.db.Model(&model.Comment{}).Count(&total).Error
	return total, err
}

func (r *CommentRepository) CountRevoked() (int64, error) {
	var total int64
	err := r.db.Model(&model.Comment{}).Where("status = ?", "revoked").Count(&total).Error
	return total, err
}

func (r *CommentRepository) ListAll(filter dto.CommentFilter) ([]model.Comment, int64, error) {
	var (
		comments []model.Comment
		total    int64
	)

	query := r.db.Model(&model.Comment{})
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.ArticleID > 0 {
		query = query.Where("article_id = ?", filter.ArticleID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("created_at DESC").
		Offset((filter.Page - 1) * filter.PageSize).
		Limit(filter.PageSize).
		Find(&comments).Error
	if err != nil {
		return nil, 0, err
	}
	return comments, total, nil
}

func (r *CommentRepository) GetByID(id uint64) (*model.Comment, error) {
	var comment model.Comment
	if err := r.db.First(&comment, id).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

func (r *CommentRepository) UpdateStatus(id uint64, status string) error {
	return r.db.Model(&model.Comment{}).Where("id = ?", id).Update("status", status).Error
}
