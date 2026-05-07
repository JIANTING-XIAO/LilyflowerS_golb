package repository

import (
	"time"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/model"

	"gorm.io/gorm"
)

type ArticleRepository struct {
	db *gorm.DB
}

type articleStatusCount struct {
	Status string
	Total  int64
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) ListPublished(filter dto.ArticleFilter) ([]model.Article, int64, error) {
	return r.list(filter, true)
}

func (r *ArticleRepository) ListAll(filter dto.ArticleFilter) ([]model.Article, int64, error) {
	return r.list(filter, false)
}

func (r *ArticleRepository) list(filter dto.ArticleFilter, publishedOnly bool) ([]model.Article, int64, error) {
	var (
		articles []model.Article
		total    int64
	)

	cond := r.applyArticleFilters(r.db.Model(&model.Article{}), filter, publishedOnly)
	if err := cond.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	query := r.applyArticleFilters(
		r.db.Preload("Category").Preload("Author").Preload("Tags").Model(&model.Article{}),
		filter,
		publishedOnly,
	)

	err := query.Order("is_sticky DESC").Order("published_at DESC").Offset((filter.Page - 1) * filter.PageSize).Limit(filter.PageSize).Find(&articles).Error
	if err != nil {
		return nil, 0, err
	}
	return articles, total, nil
}

func (r *ArticleRepository) applyArticleFilters(query *gorm.DB, filter dto.ArticleFilter, publishedOnly bool) *gorm.DB {
	if publishedOnly {
		query = query.Where("articles.status = ?", "published")
	} else if filter.Status != "" {
		query = query.Where("articles.status = ?", filter.Status)
	}

	if filter.Query != "" {
		like := "%" + filter.Query + "%"
		query = query.Where("articles.title LIKE ? OR articles.summary LIKE ? OR articles.content LIKE ?", like, like, like)
	}
	if filter.Category != "" {
		query = query.Joins("JOIN categories ON categories.id = articles.category_id").Where("categories.slug = ?", filter.Category)
	}
	if filter.Tag != "" {
		query = query.Joins("JOIN article_tags ON article_tags.article_id = articles.id").
			Joins("JOIN tags ON tags.id = article_tags.tag_id").
			Where("tags.slug = ?", filter.Tag)
	}

	return query
}

func (r *ArticleRepository) GetPublishedByID(id uint64) (*model.Article, error) {
	return r.getByID(id, true)
}

func (r *ArticleRepository) GetByID(id uint64) (*model.Article, error) {
	return r.getByID(id, false)
}

func (r *ArticleRepository) getByID(id uint64, publishedOnly bool) (*model.Article, error) {
	var article model.Article
	query := r.db.Preload("Category").Preload("Author").Preload("Tags").Where("articles.id = ?", id)
	if publishedOnly {
		query = query.Where("articles.status = ?", "published")
	}
	if err := query.First(&article).Error; err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *ArticleRepository) IncreaseViewCount(id uint64) error {
	return r.db.Model(&model.Article{}).Where("id = ?", id).UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

func (r *ArticleRepository) ListArchive() ([]model.Article, error) {
	var articles []model.Article
	err := r.db.Preload("Tags").Where("status = ?", "published").Order("published_at DESC").Find(&articles).Error
	if err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *ArticleRepository) ListCalendar(year, month int) ([]model.Article, error) {
	var articles []model.Article
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 1, 0)
	err := r.db.Where("status = ? AND published_at >= ? AND published_at < ?", "published", start, end).Order("published_at ASC").Find(&articles).Error
	if err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *ArticleRepository) CountPublished() (int64, error) {
	var total int64
	err := r.db.Model(&model.Article{}).Where("status = ?", "published").Count(&total).Error
	return total, err
}

func (r *ArticleRepository) CountByStatus() (map[string]int64, error) {
	var rows []articleStatusCount
	if err := r.db.Model(&model.Article{}).
		Select("status, COUNT(*) AS total").
		Group("status").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	result := make(map[string]int64, len(rows))
	for _, row := range rows {
		result[row.Status] = row.Total
	}
	return result, nil
}

func (r *ArticleRepository) SumViews() (int64, error) {
	var total int64
	err := r.db.Model(&model.Article{}).Select("COALESCE(SUM(view_count), 0)").Scan(&total).Error
	return total, err
}

func (r *ArticleRepository) TopViewed(limit int) ([]dto.TopArticleStat, error) {
	var items []dto.TopArticleStat
	err := r.db.Model(&model.Article{}).
		Select("id, title, view_count").
		Order("view_count DESC").
		Order("published_at DESC").
		Limit(limit).
		Scan(&items).Error
	return items, err
}

func (r *ArticleRepository) Create(article *model.Article) error {
	return r.db.Create(article).Error
}

func (r *ArticleRepository) Update(article *model.Article) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(article).Omit("Tags").Updates(article).Error; err != nil {
			return err
		}
		return tx.Model(article).Association("Tags").Replace(article.Tags)
	})
}

func (r *ArticleRepository) Delete(id uint64) error {
	return r.db.Delete(&model.Article{}, id).Error
}
