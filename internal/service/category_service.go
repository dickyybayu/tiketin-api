package service

import (
	"errors"

	"github.com/dickyybayu/tiketin-api/internal/dto"
	"github.com/dickyybayu/tiketin-api/internal/model"
	"github.com/dickyybayu/tiketin-api/internal/repository"
	"github.com/gosimple/slug"
	"gorm.io/gorm"
)

type CategoryService interface {
	Create(req dto.CreateCategoryRequest) (*dto.CategoryResponse, error)
	FindAll() ([]dto.CategoryResponse, error)
	FindByID(id uint) (*dto.CategoryResponse, error)
	Update(id uint, req dto.UpdateCategoryRequest) (*dto.CategoryResponse, error)
	Delete(id uint) error
}

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

func (s *categoryService) Create(req dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	existingCategory, err := s.categoryRepo.FindByName(req.Name)
	if err == nil && existingCategory != nil {
		return nil, errors.New("category name already exists")
	}

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	category := &model.Category{
		Name: req.Name,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	return &dto.CategoryResponse{
		ID:   category.ID,
		Name: category.Name,
		Slug: category.Slug,
	}, nil
}

func (s *categoryService) FindAll() ([]dto.CategoryResponse, error) {
	categories, err := s.categoryRepo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]dto.CategoryResponse, 0, len(categories))

	for _, category := range categories {
		responses = append(responses, dto.CategoryResponse{
			ID:   category.ID,
			Name: category.Name,
			Slug: category.Slug,
		})
	}

	return responses, nil
}

func (s *categoryService) FindByID(id uint) (*dto.CategoryResponse, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}

		return nil, err
	}

	return &dto.CategoryResponse{
		ID:   category.ID,
		Name: category.Name,
		Slug: category.Slug,
	}, nil
}

func (s *categoryService) Update(id uint, req dto.UpdateCategoryRequest) (*dto.CategoryResponse, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}

		return nil, err
	}

	existingCategory, err := s.categoryRepo.FindByName(req.Name)
	if err == nil && existingCategory != nil && existingCategory.ID != category.ID {
		return nil, errors.New("category name already exists")
	}

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	category.Name = req.Name
	category.Slug = slug.Make(req.Name)

	if err := s.categoryRepo.Update(category); err != nil {
		return nil, err
	}

	return &dto.CategoryResponse{
		ID:   category.ID,
		Name: category.Name,
		Slug: category.Slug,
	}, nil
}

func (s *categoryService) Delete(id uint) error {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("category not found")
		}

		return err
	}

	if err := s.categoryRepo.Delete(category); err != nil {
		return err
	}

	return nil
}
