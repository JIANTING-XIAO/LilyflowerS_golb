package service

import (
	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/repository"
)

type MetaService struct {
	categoryRepo *repository.CategoryRepository
	tagRepo      *repository.TagRepository
}

func NewMetaService(categoryRepo *repository.CategoryRepository, tagRepo *repository.TagRepository) *MetaService {
	return &MetaService{categoryRepo: categoryRepo, tagRepo: tagRepo}
}

func (s *MetaService) Categories() ([]dto.CategoryItem, error) {
	return s.categoryRepo.ListAll()
}

func (s *MetaService) Tags() ([]dto.TagItem, error) {
	return s.tagRepo.ListWithCount()
}
