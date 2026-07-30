package service

import (
	"errors"

	"github.com/dickyybayu/tiketin-api/internal/dto"
	"github.com/dickyybayu/tiketin-api/internal/model"
	"github.com/dickyybayu/tiketin-api/internal/repository"
	"gorm.io/gorm"
)

type TicketTypeService interface {
	Create(eventID uint, req dto.CreateTicketTypeRequest, userID uint, userRole model.UserRole) (*dto.TicketTypeResponse, error)
	FindByEventID(eventID uint) ([]dto.TicketTypeResponse, error)
	Update(id uint, req dto.UpdateTicketTypeRequest, userID uint, userRole model.UserRole) (*dto.TicketTypeResponse, error)
	Delete(id uint, userID uint, userRole model.UserRole) error
}

type ticketTypeService struct {
	ticketTypeRepo repository.TicketTypeRepository
	eventRepo      repository.EventRepository
}

func NewTicketTypeService(
	ticketTypeRepo repository.TicketTypeRepository,
	eventRepo repository.EventRepository,
) TicketTypeService {
	return &ticketTypeService{
		ticketTypeRepo: ticketTypeRepo,
		eventRepo:      eventRepo,
	}
}

func (s *ticketTypeService) Create(
	eventID uint,
	req dto.CreateTicketTypeRequest,
	userID uint,
	userRole model.UserRole,
) (*dto.TicketTypeResponse, error) {
	event, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}

		return nil, err
	}

	if userRole != model.UserRoleAdmin && event.OrganizerID != userID {
		return nil, errors.New("you can only create ticket type for your own event")
	}

	if !req.SalesEnd.After(req.SalesStart) {
		return nil, errors.New("sales_end must be after sales_start")
	}

	ticketType := &model.TicketType{
		EventID:     eventID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Quota:       req.Quota,
		Sold:        0,
		SalesStart:  req.SalesStart,
		SalesEnd:    req.SalesEnd,
	}

	if err := s.ticketTypeRepo.Create(ticketType); err != nil {
		return nil, err
	}

	return mapTicketTypeToResponse(ticketType), nil
}

func (s *ticketTypeService) FindByEventID(eventID uint) ([]dto.TicketTypeResponse, error) {
	_, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}

		return nil, err
	}

	ticketTypes, err := s.ticketTypeRepo.FindByEventID(eventID)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.TicketTypeResponse, 0, len(ticketTypes))

	for _, ticketType := range ticketTypes {
		responses = append(responses, *mapTicketTypeToResponse(&ticketType))
	}

	return responses, nil
}

func (s *ticketTypeService) Update(
	id uint,
	req dto.UpdateTicketTypeRequest,
	userID uint,
	userRole model.UserRole,
) (*dto.TicketTypeResponse, error) {
	ticketType, err := s.ticketTypeRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("ticket type not found")
		}

		return nil, err
	}

	event, err := s.eventRepo.FindByID(ticketType.EventID)
	if err != nil {
		return nil, err
	}

	if userRole != model.UserRoleAdmin && event.OrganizerID != userID {
		return nil, errors.New("you can only update ticket type for your own event")
	}

	if !req.SalesEnd.After(req.SalesStart) {
		return nil, errors.New("sales_end must be after sales_start")
	}

	if req.Quota < ticketType.Sold {
		return nil, errors.New("quota cannot be less than sold tickets")
	}

	ticketType.Name = req.Name
	ticketType.Description = req.Description
	ticketType.Price = req.Price
	ticketType.Quota = req.Quota
	ticketType.SalesStart = req.SalesStart
	ticketType.SalesEnd = req.SalesEnd

	if err := s.ticketTypeRepo.Update(ticketType); err != nil {
		return nil, err
	}

	return mapTicketTypeToResponse(ticketType), nil
}

func (s *ticketTypeService) Delete(
	id uint,
	userID uint,
	userRole model.UserRole,
) error {
	ticketType, err := s.ticketTypeRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("ticket type not found")
		}

		return err
	}

	event, err := s.eventRepo.FindByID(ticketType.EventID)
	if err != nil {
		return err
	}

	if userRole != model.UserRoleAdmin && event.OrganizerID != userID {
		return errors.New("you can only delete ticket type for your own event")
	}

	if ticketType.Sold > 0 {
		return errors.New("ticket type cannot be deleted because it already has sold tickets")
	}

	if err := s.ticketTypeRepo.Delete(ticketType); err != nil {
		return err
	}

	return nil
}

func mapTicketTypeToResponse(ticketType *model.TicketType) *dto.TicketTypeResponse {
	return &dto.TicketTypeResponse{
		ID:          ticketType.ID,
		EventID:     ticketType.EventID,
		Name:        ticketType.Name,
		Description: ticketType.Description,
		Price:       ticketType.Price,
		Quota:       ticketType.Quota,
		Sold:        ticketType.Sold,
		SalesStart:  ticketType.SalesStart,
		SalesEnd:    ticketType.SalesEnd,
	}
}
