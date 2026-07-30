package service

import (
	"errors"
	"time"

	"github.com/dickyybayu/tiketin-api/internal/dto"
	"github.com/dickyybayu/tiketin-api/internal/model"
	"github.com/dickyybayu/tiketin-api/internal/repository"
	"gorm.io/gorm"
)

type RegistrationService interface {
	Register(eventID uint, req dto.CreateRegistrationRequest, userID uint, userRole model.UserRole) (*dto.RegistrationResponse, error)
	FindMyRegistrations(userID uint) ([]dto.RegistrationResponse, error)
	FindByEventID(eventID uint, userID uint, userRole model.UserRole) ([]dto.RegistrationResponse, error)
	Cancel(id uint, userID uint, userRole model.UserRole) (*dto.RegistrationResponse, error)
}

type registrationService struct {
	registrationRepo repository.RegistrationRepository
	eventRepo        repository.EventRepository
	ticketTypeRepo   repository.TicketTypeRepository
}

func NewRegistrationService(
	registrationRepo repository.RegistrationRepository,
	eventRepo repository.EventRepository,
	ticketTypeRepo repository.TicketTypeRepository,
) RegistrationService {
	return &registrationService{
		registrationRepo: registrationRepo,
		eventRepo:        eventRepo,
		ticketTypeRepo:   ticketTypeRepo,
	}
}

func (s *registrationService) Register(
	eventID uint,
	req dto.CreateRegistrationRequest,
	userID uint,
	userRole model.UserRole,
) (*dto.RegistrationResponse, error) {
	if userRole != model.UserRoleAttendee {
		return nil, errors.New("only attendee can register to event")
	}

	event, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}

		return nil, err
	}

	if event.Status != model.EventStatusPublished {
		return nil, errors.New("event is not published")
	}

	ticketType, err := s.ticketTypeRepo.FindByID(req.TicketTypeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("ticket type not found")
		}

		return nil, err
	}

	if ticketType.EventID != event.ID {
		return nil, errors.New("ticket type does not belong to this event")
	}

	now := time.Now()

	if now.Before(ticketType.SalesStart) {
		return nil, errors.New("ticket sales has not started yet")
	}

	if now.After(ticketType.SalesEnd) {
		return nil, errors.New("ticket sales has ended")
	}

	if ticketType.Sold >= ticketType.Quota {
		return nil, errors.New("ticket quota is sold out")
	}

	existingRegistration, err := s.registrationRepo.FindByUserAndEvent(userID, eventID)
	if err == nil && existingRegistration != nil {
		return nil, errors.New("you have already registered to this event")
	}

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	registration := &model.Registration{
		UserID:       userID,
		EventID:      eventID,
		TicketTypeID: req.TicketTypeID,
		Status:       model.RegistrationStatusActive,
	}

	if err := s.registrationRepo.Create(registration); err != nil {
		return nil, err
	}

	createdRegistration, err := s.registrationRepo.FindByID(registration.ID)
	if err != nil {
		return nil, err
	}

	return mapRegistrationToResponse(createdRegistration), nil
}

func (s *registrationService) FindMyRegistrations(userID uint) ([]dto.RegistrationResponse, error) {
	registrations, err := s.registrationRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.RegistrationResponse, 0, len(registrations))

	for _, registration := range registrations {
		responses = append(responses, *mapRegistrationToResponse(&registration))
	}

	return responses, nil
}

func (s *registrationService) FindByEventID(
	eventID uint,
	userID uint,
	userRole model.UserRole,
) ([]dto.RegistrationResponse, error) {
	event, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}

		return nil, err
	}

	if userRole != model.UserRoleAdmin && event.OrganizerID != userID {
		return nil, errors.New("you can only view registrations for your own event")
	}

	registrations, err := s.registrationRepo.FindByEventID(eventID)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.RegistrationResponse, 0, len(registrations))

	for _, registration := range registrations {
		responses = append(responses, *mapRegistrationToResponse(&registration))
	}

	return responses, nil
}

func (s *registrationService) Cancel(
	id uint,
	userID uint,
	userRole model.UserRole,
) (*dto.RegistrationResponse, error) {
	registration, err := s.registrationRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("registration not found")
		}

		return nil, err
	}

	if userRole != model.UserRoleAdmin && registration.UserID != userID {
		return nil, errors.New("you can only cancel your own registration")
	}

	if registration.Status == model.RegistrationStatusCancelled {
		return nil, errors.New("registration is already cancelled")
	}

	registration.Status = model.RegistrationStatusCancelled

	if err := s.registrationRepo.Cancel(registration); err != nil {
		return nil, err
	}

	updatedRegistration, err := s.registrationRepo.FindByID(registration.ID)
	if err != nil {
		return nil, err
	}

	return mapRegistrationToResponse(updatedRegistration), nil
}

func mapRegistrationToResponse(registration *model.Registration) *dto.RegistrationResponse {
	return &dto.RegistrationResponse{
		ID: registration.ID,
		User: dto.UserResponse{
			ID:    registration.User.ID,
			Name:  registration.User.Name,
			Email: registration.User.Email,
			Role:  string(registration.User.Role),
		},
		Event: dto.EventSummary{
			ID:       registration.Event.ID,
			Title:    registration.Event.Title,
			Slug:     registration.Event.Slug,
			Location: registration.Event.Location,
			StartAt:  registration.Event.StartAt,
			EndAt:    registration.Event.EndAt,
			Status:   string(registration.Event.Status),
		},
		Ticket: dto.TicketTypeResponse{
			ID:          registration.TicketType.ID,
			EventID:     registration.TicketType.EventID,
			Name:        registration.TicketType.Name,
			Description: registration.TicketType.Description,
			Price:       registration.TicketType.Price,
			Quota:       registration.TicketType.Quota,
			Sold:        registration.TicketType.Sold,
			SalesStart:  registration.TicketType.SalesStart,
			SalesEnd:    registration.TicketType.SalesEnd,
		},
		Status:    string(registration.Status),
		CreatedAt: registration.CreatedAt,
	}
}
