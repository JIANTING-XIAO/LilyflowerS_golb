package service

import (
	"errors"
	"math"
	"strings"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/model"
	"lily_blog/lily_back/internal/repository"

	"gorm.io/gorm"
)

type CommentService struct {
	commentRepo *repository.CommentRepository
	articleRepo *repository.ArticleRepository
}

func NewCommentService(commentRepo *repository.CommentRepository, articleRepo *repository.ArticleRepository) *CommentService {
	return &CommentService{commentRepo: commentRepo, articleRepo: articleRepo}
}

func (s *CommentService) ListByArticleID(articleID uint64) ([]dto.CommentItem, error) {
	if _, err := s.articleRepo.GetPublishedByID(articleID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	comments, err := s.commentRepo.ListApprovedByArticleID(articleID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.CommentItem, 0, len(comments))
	for _, comment := range comments {
		result = append(result, dto.CommentItem{
			ID:        comment.ID,
			ArticleID: comment.ArticleID,
			ParentID:  comment.ParentID,
			Nickname:  comment.Nickname,
			Website:   comment.Website,
			Content:   comment.Content,
			Status:    comment.Status,
			CreatedAt: comment.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return result, nil
}

func (s *CommentService) Create(articleID uint64, req dto.CreateCommentRequest) (*dto.CommentItem, error) {
	article, err := s.articleRepo.GetPublishedByID(articleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !article.AllowComment {
		return nil, ErrInvalidInput
	}

	comment := &model.Comment{
		ArticleID: articleID,
		ParentID:  req.ParentID,
		Nickname:  req.Nickname,
		Email:     req.Email,
		Website:   req.Website,
		Content:   req.Content,
		Status:    "approved",
	}
	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}

	return &dto.CommentItem{
		ID:        comment.ID,
		ArticleID: comment.ArticleID,
		ParentID:  comment.ParentID,
		Nickname:  comment.Nickname,
		Website:   comment.Website,
		Content:   comment.Content,
		Status:    comment.Status,
		CreatedAt: comment.CreatedAt.Format("2006-01-02 15:04"),
	}, nil
}

func (s *CommentService) AdminList(filter dto.CommentFilter) (*dto.AdminCommentListResponse, error) {
	comments, total, err := s.commentRepo.ListAll(filter)
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminCommentItem, 0, len(comments))
	for _, comment := range comments {
		title := ""
		if article, err := s.articleRepo.GetByID(comment.ArticleID); err == nil {
			title = article.Title
		}
		items = append(items, dto.AdminCommentItem{
			ID:           comment.ID,
			ArticleID:    comment.ArticleID,
			ArticleTitle: title,
			ParentID:     comment.ParentID,
			Nickname:     comment.Nickname,
			Email:        comment.Email,
			Website:      comment.Website,
			Content:      comment.Content,
			IP:           comment.IP,
			Status:       comment.Status,
			CreatedAt:    comment.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	totalPages := 0
	if filter.PageSize > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(filter.PageSize)))
	}

	return &dto.AdminCommentListResponse{
		List:       items,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *CommentService) Review(id uint64, status string) error {
	normalizedStatus := normalizeCommentStatus(status)
	switch normalizedStatus {
	case "approved", "revoked":
		status = normalizedStatus
	default:
		return ErrInvalidInput
	}

	if _, err := s.commentRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	return s.commentRepo.UpdateStatus(id, status)
}

func normalizeCommentStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "approved", "visible", "commented":
		return "approved"
	case "revoked", "hidden", "rejected":
		return "revoked"
	default:
		return ""
	}
}
