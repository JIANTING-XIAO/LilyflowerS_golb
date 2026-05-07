package service

import (
	"errors"
	"math"
	"strings"
	"time"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/model"
	"lily_blog/lily_back/internal/repository"

	"gorm.io/gorm"
)

type ArticleService struct {
	repo         *repository.ArticleRepository
	categoryRepo *repository.CategoryRepository
	tagRepo      *repository.TagRepository
}

func NewArticleService(
	repo *repository.ArticleRepository,
	categoryRepo *repository.CategoryRepository,
	tagRepo *repository.TagRepository,
) *ArticleService {
	return &ArticleService{repo: repo, categoryRepo: categoryRepo, tagRepo: tagRepo}
}

func (s *ArticleService) List(filter dto.ArticleFilter) (*dto.ArticleListResponse, error) {
	articles, total, err := s.repo.ListPublished(filter)
	if err != nil {
		return nil, err
	}

	items := make([]dto.ArticleListItem, 0, len(articles))
	for _, article := range articles {
		items = append(items, toArticleListItem(article))
	}

	totalPages := 0
	if filter.PageSize > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(filter.PageSize)))
	}

	return &dto.ArticleListResponse{
		List:       items,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *ArticleService) Detail(id uint64) (*dto.ArticleDetail, error) {
	article, err := s.repo.GetPublishedByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if err := s.repo.IncreaseViewCount(id); err != nil {
		return nil, err
	}

	return toArticleDetail(article, article.ViewCount+1), nil
}

func (s *ArticleService) Archive() ([]dto.ArticleArchiveItem, error) {
	articles, err := s.repo.ListArchive()
	if err != nil {
		return nil, err
	}

	result := make([]dto.ArticleArchiveItem, 0, len(articles))
	for _, article := range articles {
		result = append(result, dto.ArticleArchiveItem{
			ID:          article.ID,
			Title:       article.Title,
			Slug:        article.Slug,
			PublishedAt: formatTime(article.PublishedAt),
			Tags:        extractTagNames(article.Tags),
		})
	}

	return result, nil
}

func (s *ArticleService) Calendar(year, month int) ([]dto.ArticleCalendarItem, error) {
	articles, err := s.repo.ListCalendar(year, month)
	if err != nil {
		return nil, err
	}

	result := make([]dto.ArticleCalendarItem, 0, len(articles))
	for _, article := range articles {
		if article.PublishedAt == nil {
			continue
		}
		result = append(result, dto.ArticleCalendarItem{
			ID:          article.ID,
			Title:       article.Title,
			PublishedAt: formatTime(article.PublishedAt),
			Day:         article.PublishedAt.Day(),
		})
	}

	return result, nil
}

func (s *ArticleService) AdminList(filter dto.ArticleFilter) (*dto.AdminArticleListResponse, error) {
	articles, total, err := s.repo.ListAll(filter)
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminArticleItem, 0, len(articles))
	for _, article := range articles {
		items = append(items, toAdminArticleItem(article))
	}

	totalPages := 0
	if filter.PageSize > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(filter.PageSize)))
	}

	return &dto.AdminArticleListResponse{
		List:       items,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *ArticleService) Create(req dto.SaveArticleRequest, userID uint64) (*dto.AdminArticleItem, error) {
	if ok, err := s.categoryRepo.Exists(req.CategoryID); err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrInvalidInput
	}

	tags, err := s.tagRepo.FindByIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}

	article := &model.Article{
		Title:        strings.TrimSpace(req.Title),
		Slug:         strings.TrimSpace(req.Slug),
		Summary:      strings.TrimSpace(req.Summary),
		Content:      req.Content,
		CoverImage:   strings.TrimSpace(req.CoverImage),
		AuthorID:     userID,
		CategoryID:   req.CategoryID,
		Status:       defaultStatus(req.Status),
		IsSticky:     req.IsSticky,
		AllowComment: req.AllowComment,
		WordCount:    countWords(req.Content),
		PublishedAt:  parsePublishedAt(req.PublishedAt),
		Tags:         tags,
	}

	if err := s.repo.Create(article); err != nil {
		return nil, err
	}

	created, err := s.repo.GetByID(article.ID)
	if err != nil {
		return nil, err
	}

	result := toAdminArticleItem(*created)
	return &result, nil
}

func (s *ArticleService) Update(id uint64, req dto.SaveArticleRequest) (*dto.AdminArticleItem, error) {
	article, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if ok, err := s.categoryRepo.Exists(req.CategoryID); err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrInvalidInput
	}

	tags, err := s.tagRepo.FindByIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}

	article.Title = strings.TrimSpace(req.Title)
	article.Slug = strings.TrimSpace(req.Slug)
	article.Summary = strings.TrimSpace(req.Summary)
	article.Content = req.Content
	article.CoverImage = strings.TrimSpace(req.CoverImage)
	article.CategoryID = req.CategoryID
	article.Status = defaultStatus(req.Status)
	article.IsSticky = req.IsSticky
	article.AllowComment = req.AllowComment
	article.WordCount = countWords(req.Content)
	article.PublishedAt = parsePublishedAt(req.PublishedAt)
	article.Tags = tags

	if err := s.repo.Update(article); err != nil {
		return nil, err
	}

	updated, err := s.repo.GetByID(article.ID)
	if err != nil {
		return nil, err
	}

	result := toAdminArticleItem(*updated)
	return &result, nil
}

func (s *ArticleService) Delete(id uint64) error {
	if _, err := s.repo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	return s.repo.Delete(id)
}

func toArticleListItem(article model.Article) dto.ArticleListItem {
	item := dto.ArticleListItem{
		ID:          article.ID,
		Title:       article.Title,
		Slug:        article.Slug,
		Summary:     article.Summary,
		CoverImage:  article.CoverImage,
		Category:    article.Category.Name,
		Tags:        extractTagNames(article.Tags),
		WordCount:   article.WordCount,
		PublishedAt: formatTime(article.PublishedAt),
		IsSticky:    article.IsSticky,
	}
	if article.Author.ID != 0 {
		item.Author = toAuthorCard(article.Author)
	}
	return item
}

func toArticleDetail(article *model.Article, viewCount int) *dto.ArticleDetail {
	return &dto.ArticleDetail{
		ID:           article.ID,
		Title:        article.Title,
		Slug:         article.Slug,
		Summary:      article.Summary,
		Content:      article.Content,
		CoverImage:   article.CoverImage,
		Category:     article.Category.Name,
		Tags:         extractTagNames(article.Tags),
		WordCount:    article.WordCount,
		PublishedAt:  formatTime(article.PublishedAt),
		IsSticky:     article.IsSticky,
		AllowComment: article.AllowComment,
		ViewCount:    viewCount,
		LikeCount:    article.LikeCount,
		Author:       toAuthorCard(article.Author),
	}
}

func toAdminArticleItem(article model.Article) dto.AdminArticleItem {
	tags := make([]dto.TagOption, 0, len(article.Tags))
	for _, tag := range article.Tags {
		tags = append(tags, dto.TagOption{ID: tag.ID, Name: tag.Name, Slug: tag.Slug})
	}
	return dto.AdminArticleItem{
		ID:           article.ID,
		Title:        article.Title,
		Slug:         article.Slug,
		Summary:      article.Summary,
		Content:      article.Content,
		CoverImage:   article.CoverImage,
		CategoryID:   article.CategoryID,
		Category:     article.Category.Name,
		Tags:         tags,
		Author:       toAuthorCard(article.Author),
		Status:       article.Status,
		IsSticky:     article.IsSticky,
		AllowComment: article.AllowComment,
		WordCount:    article.WordCount,
		PublishedAt:  formatTime(article.PublishedAt),
		CreatedAt:    article.CreatedAt.Format("2006-01-02 15:04"),
		UpdatedAt:    article.UpdatedAt.Format("2006-01-02 15:04"),
	}
}

func toAuthorCard(user model.User) *dto.AuthorCard {
	if user.ID == 0 {
		return nil
	}
	return &dto.AuthorCard{Name: user.Nickname, Avatar: user.Avatar, Bio: user.Bio}
}

func extractTagNames(tags []model.Tag) []string {
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		result = append(result, tag.Name)
	}
	return result
}

func defaultStatus(status string) string {
	if status == "" {
		return "draft"
	}
	return status
}

func parsePublishedAt(raw string) *time.Time {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	layouts := []string{"2006-01-02", "2006-01-02 15:04", time.RFC3339}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return &parsed
		}
	}
	return nil
}

func countWords(content string) int {
	return len([]rune(strings.TrimSpace(content)))
}

func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}
