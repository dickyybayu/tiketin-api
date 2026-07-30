package repository

import (
	"github.com/dickyybayu/tiketin-api/internal/model"
	"gorm.io/gorm"
)

type TicketTypeRepository interface {
	Create(ticketType *model.TicketType) error
	FindByID(id uint) (*model.TicketType, error)
	FindByEventID(eventID uint) ([]model.TicketType, error)
	Update(ticketType *model.TicketType) error
	Delete(ticketType *model.TicketType) error
}

type ticketTypeRepository struct {
	db *gorm.DB
}

func NewTicketTypeRepository(db *gorm.DB) TicketTypeRepository {
	return &ticketTypeRepository{db: db}
}

func (r *ticketTypeRepository) Create(ticketType *model.TicketType) error {
	return r.db.Create(ticketType).Error
}

func (r *ticketTypeRepository) FindByID(id uint) (*model.TicketType, error) {
	var ticketType model.TicketType

	if err := r.db.First(&ticketType, id).Error; err != nil {
		return nil, err
	}

	return &ticketType, nil
}

func (r *ticketTypeRepository) FindByEventID(eventID uint) ([]model.TicketType, error) {
	var ticketTypes []model.TicketType

	if err := r.db.
		Where("event_id = ?", eventID).
		Order("price asc").
		Find(&ticketTypes).Error; err != nil {
		return nil, err
	}

	return ticketTypes, nil
}

func (r *ticketTypeRepository) Update(ticketType *model.TicketType) error {
	return r.db.Save(ticketType).Error
}

func (r *ticketTypeRepository) Delete(ticketType *model.TicketType) error {
	return r.db.Delete(ticketType).Error
}
