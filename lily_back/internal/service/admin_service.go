package service

import (
	"errors"
	"strings"
	"time"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/model"
	"lily_blog/lily_back/internal/repository"

	"gorm.io/gorm"
)

type AdminService struct {
	articleRepo  *repository.ArticleRepository
	commentRepo  *repository.CommentRepository
	categoryRepo *repository.CategoryRepository
	tagRepo      *repository.TagRepository
	visitRepo    *repository.VisitRepository
}

func NewAdminService(
	articleRepo *repository.ArticleRepository,
	commentRepo *repository.CommentRepository,
	categoryRepo *repository.CategoryRepository,
	tagRepo *repository.TagRepository,
	visitRepo *repository.VisitRepository,
) *AdminService {
	return &AdminService{
		articleRepo:  articleRepo,
		commentRepo:  commentRepo,
		categoryRepo: categoryRepo,
		tagRepo:      tagRepo,
		visitRepo:    visitRepo,
	}
}

func (s *AdminService) Dashboard() (*dto.DashboardResponse, error) {
	statusCount, err := s.articleRepo.CountByStatus()
	if err != nil {
		return nil, err
	}
	revokedComments, err := s.commentRepo.CountRevoked()
	if err != nil {
		return nil, err
	}
	totalComments, err := s.commentRepo.CountAll()
	if err != nil {
		return nil, err
	}
	totalViews, err := s.articleRepo.SumViews()
	if err != nil {
		return nil, err
	}
	totalVisitors, err := s.visitRepo.CountDistinctVisitors()
	if err != nil {
		return nil, err
	}
	todayVisitors, err := s.visitRepo.CountTodayDistinctVisitors(time.Now())
	if err != nil {
		return nil, err
	}
	dailyVisitors, err := s.visitRepo.DailyStats(7)
	if err != nil {
		return nil, err
	}
	topArticles, err := s.articleRepo.TopViewed(5)
	if err != nil {
		return nil, err
	}

	return &dto.DashboardResponse{
		Summary: dto.DashboardSummary{
			PublishedArticleCount: statusCount["published"],
			DraftArticleCount:     statusCount["draft"],
			RevokedCommentCount:   revokedComments,
			TotalCommentCount:     totalComments,
			TotalArticleViews:     totalViews,
			TotalVisitors:         totalVisitors,
			TodayVisitors:         todayVisitors,
		},
		DailyVisitors: dailyVisitors,
		TopArticles:   topArticles,
	}, nil
}

func (s *AdminService) CreateCategory(req dto.SaveCategoryRequest) (*dto.CategoryItem, error) {
	category := &model.Category{
		Name:        strings.TrimSpace(req.Name),
		Slug:        strings.TrimSpace(req.Slug),
		Description: strings.TrimSpace(req.Description),
		Sort:        req.Sort,
	}
	if category.Name == "" || category.Slug == "" {
		return nil, ErrInvalidInput
	}
	if err := s.categoryRepo.Create(category); err != nil {
		return nil, err
	}
	return &dto.CategoryItem{
		ID:          category.ID,
		Name:        category.Name,
		Slug:        category.Slug,
		Description: category.Description,
	}, nil
}

func (s *AdminService) UpdateCategory(id uint64, req dto.SaveCategoryRequest) (*dto.CategoryItem, error) {
	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	category.Name = strings.TrimSpace(req.Name)
	category.Slug = strings.TrimSpace(req.Slug)
	category.Description = strings.TrimSpace(req.Description)
	category.Sort = req.Sort
	if category.Name == "" || category.Slug == "" {
		return nil, ErrInvalidInput
	}
	if err := s.categoryRepo.Update(category); err != nil {
		return nil, err
	}
	return &dto.CategoryItem{
		ID:          category.ID,
		Name:        category.Name,
		Slug:        category.Slug,
		Description: category.Description,
	}, nil
}

func (s *AdminService) DeleteCategory(id uint64) error {
	if _, err := s.categoryRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	articleCount, err := s.categoryRepo.ArticleCount(id)
	if err != nil {
		return err
	}
	if articleCount > 0 {
		return ErrConflict
	}
	return s.categoryRepo.Delete(id)
}

func (s *AdminService) CreateTag(req dto.SaveTagRequest) (*dto.TagItem, error) {
	tag := &model.Tag{Name: strings.TrimSpace(req.Name), Slug: strings.TrimSpace(req.Slug)}
	if tag.Name == "" || tag.Slug == "" {
		return nil, ErrInvalidInput
	}
	if err := s.tagRepo.Create(tag); err != nil {
		return nil, err
	}
	return &dto.TagItem{ID: tag.ID, Name: tag.Name, Slug: tag.Slug}, nil
}

func (s *AdminService) UpdateTag(id uint64, req dto.SaveTagRequest) (*dto.TagItem, error) {
	tag, err := s.tagRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	tag.Name = strings.TrimSpace(req.Name)
	tag.Slug = strings.TrimSpace(req.Slug)
	if tag.Name == "" || tag.Slug == "" {
		return nil, ErrInvalidInput
	}
	if err := s.tagRepo.Update(tag); err != nil {
		return nil, err
	}
	articleCount, err := s.tagRepo.ArticleCount(tag.ID)
	if err != nil {
		return nil, err
	}
	return &dto.TagItem{ID: tag.ID, Name: tag.Name, Slug: tag.Slug, ArticleCount: articleCount}, nil
}

func (s *AdminService) DeleteTag(id uint64) error {
	if _, err := s.tagRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	articleCount, err := s.tagRepo.ArticleCount(id)
	if err != nil {
		return err
	}
	if articleCount > 0 {
		return ErrConflict
	}
	return s.tagRepo.Delete(id)
}

func (s *AdminService) TrackVisit(ip, path, method, userAgent string) {
	if ip == "" || path == "" {
		return
	}
	_ = s.visitRepo.Create(&model.VisitLog{
		IP:        ip,
		Path:      path,
		Method:    method,
		UserAgent: userAgent,
	})
}
