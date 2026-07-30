package service

import (
	"errors"
	"github.com/dickyybayu/tiketin-api/internal/dto"
	"github.com/dickyybayu/tiketin-api/internal/model"
	"github.com/dickyybayu/tiketin-api/internal/repository"
	"github.com/gosimple/slug"
	"gorm.io/gorm"
	"math"
)

type EventService interface {
	Create(req dto.CreateEventRequest, userID uint, userRole model.UserRole) (*dto.EventResponse, error)
	FindAll(query dto.EventQueryRequest) (*dto.EventListResponse, error)
	FindAllAdmin(query dto.EventQueryRequest) (*dto.EventListResponse, error)
	FindByID(id uint) (*dto.EventResponse, error)
	Update(id uint, req dto.UpdateEventRequest, userID uint, userRole model.UserRole) (*dto.EventResponse, error)
	Delete(id uint, userID uint, userRole model.UserRole) error
	Publish(id uint, userID uint, userRole model.UserRole) (*dto.EventResponse, error)
}

type eventService struct {
	eventRepo    repository.EventRepository
	categoryRepo repository.CategoryRepository
}

func NewEventService(
	eventRepo repository.EventRepository,
	categoryRepo repository.CategoryRepository,
) EventService {
	return &eventService{
		eventRepo:    eventRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *eventService) Create(
	req dto.CreateEventRequest,
	userID uint,
	userRole model.UserRole,
) (*dto.EventResponse, error) {
	if userRole != model.UserRoleOrganizer && userRole != model.UserRoleAdmin {
		return nil, errors.New("only organizer or admin can create event")
	}

	if !req.EndAt.After(req.StartAt) {
		return nil, errors.New("end_at must be after start_at")
	}

	_, err := s.categoryRepo.FindByID(req.CategoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}

		return nil, err
	}

	event := &model.Event{
		Title:       req.Title,
		Slug:        slug.Make(req.Title),
		Description: req.Description,
		Location:    req.Location,
		StartAt:     req.StartAt,
		EndAt:       req.EndAt,
		Status:      model.EventStatusDraft,
		OrganizerID: userID,
		CategoryID:  req.CategoryID,
	}

	if err := s.eventRepo.Create(event); err != nil {
		return nil, err
	}

	createdEvent, err := s.eventRepo.FindByID(event.ID)
	if err != nil {
		return nil, err
	}

	return mapEventToResponse(createdEvent), nil
}

func (s *eventService) FindAll(query dto.EventQueryRequest) (*dto.EventListResponse, error) {
	if query.Page <= 0 {
		query.Page = 1
	}

	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	if query.PageSize > 100 {
		query.PageSize = 100
	}

	events, totalData, err := s.eventRepo.FindAll(query)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.EventResponse, 0, len(events))

	for _, event := range events {
		responses = append(responses, *mapEventToResponse(&event))
	}

	totalPage := int(math.Ceil(float64(totalData) / float64(query.PageSize)))

	return &dto.EventListResponse{
		Events: responses,
		Meta: dto.PaginationMeta{
			TotalData:   totalData,
			TotalPage:   totalPage,
			CurrentPage: query.Page,
			PageSize:    query.PageSize,
		},
	}, nil
}

func (s *eventService) FindAllAdmin(query dto.EventQueryRequest) (*dto.EventListResponse, error) {
	if query.Page <= 0 {
		query.Page = 1
	}

	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	if query.PageSize > 100 {
		query.PageSize = 100
	}

	events, totalData, err := s.eventRepo.FindAllAdmin(query)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.EventResponse, 0, len(events))

	for _, event := range events {
		responses = append(responses, *mapEventToResponse(&event))
	}

	totalPage := int(math.Ceil(float64(totalData) / float64(query.PageSize)))

	return &dto.EventListResponse{
		Events: responses,
		Meta: dto.PaginationMeta{
			TotalData:   totalData,
			TotalPage:   totalPage,
			CurrentPage: query.Page,
			PageSize:    query.PageSize,
		},
	}, nil
}

func (s *eventService) FindByID(id uint) (*dto.EventResponse, error) {
	event, err := s.eventRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}

		return nil, err
	}

	return mapEventToResponse(event), nil
}

func (s *eventService) Update(
	id uint,
	req dto.UpdateEventRequest,
	userID uint,
	userRole model.UserRole,
) (*dto.EventResponse, error) {
	event, err := s.eventRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}

		return nil, err
	}

	if userRole != model.UserRoleAdmin && event.OrganizerID != userID {
		return nil, errors.New("you can only update your own event")
	}

	if !req.EndAt.After(req.StartAt) {
		return nil, errors.New("end_at must be after start_at")
	}

	_, err = s.categoryRepo.FindByID(req.CategoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}

		return nil, err
	}

	event.Title = req.Title
	event.Slug = slug.Make(req.Title)
	event.Description = req.Description
	event.Location = req.Location
	event.StartAt = req.StartAt
	event.EndAt = req.EndAt
	event.CategoryID = req.CategoryID

	if err := s.eventRepo.Update(event); err != nil {
		return nil, err
	}

	updatedEvent, err := s.eventRepo.FindByID(event.ID)
	if err != nil {
		return nil, err
	}

	return mapEventToResponse(updatedEvent), nil
}

func (s *eventService) Delete(
	id uint,
	userID uint,
	userRole model.UserRole,
) error {
	event, err := s.eventRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("event not found")
		}

		return err
	}

	if userRole != model.UserRoleAdmin && event.OrganizerID != userID {
		return errors.New("you can only delete your own event")
	}

	if err := s.eventRepo.Delete(event); err != nil {
		return err
	}

	return nil
}

func (s *eventService) Publish(
	id uint,
	userID uint,
	userRole model.UserRole,
) (*dto.EventResponse, error) {
	event, err := s.eventRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}

		return nil, err
	}

	if userRole != model.UserRoleAdmin && event.OrganizerID != userID {
		return nil, errors.New("you can only publish your own event")
	}

	if event.Status == model.EventStatusPublished {
		return nil, errors.New("event is already published")
	}

	if !event.EndAt.After(event.StartAt) {
		return nil, errors.New("event has invalid start_at and end_at")
	}

	event.Status = model.EventStatusPublished

	if err := s.eventRepo.Update(event); err != nil {
		return nil, err
	}

	updatedEvent, err := s.eventRepo.FindByID(event.ID)
	if err != nil {
		return nil, err
	}

	return mapEventToResponse(updatedEvent), nil
}

func mapEventToResponse(event *model.Event) *dto.EventResponse {
	return &dto.EventResponse{
		ID:          event.ID,
		Title:       event.Title,
		Slug:        event.Slug,
		Description: event.Description,
		Location:    event.Location,
		StartAt:     event.StartAt,
		EndAt:       event.EndAt,
		Status:      string(event.Status),
		Organizer: dto.UserResponse{
			ID:    event.Organizer.ID,
			Name:  event.Organizer.Name,
			Email: event.Organizer.Email,
			Role:  string(event.Organizer.Role),
		},
		Category: dto.CategoryResponse{
			ID:   event.Category.ID,
			Name: event.Category.Name,
			Slug: event.Category.Slug,
		},
	}
}
