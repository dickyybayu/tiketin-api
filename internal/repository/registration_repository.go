package repository

import (
	"github.com/dickyybayu/tiketin-api/internal/model"
	"gorm.io/gorm"
)

type RegistrationRepository interface {
	Create(registration *model.Registration) error
	FindByID(id uint) (*model.Registration, error)
	FindByUserAndEvent(userID uint, eventID uint) (*model.Registration, error)
	FindByUserID(userID uint) ([]model.Registration, error)
	FindByEventID(eventID uint) ([]model.Registration, error)
	Update(registration *model.Registration) error
	Cancel(registration *model.Registration) error
}

type registrationRepository struct {
	db *gorm.DB
}

func NewRegistrationRepository(db *gorm.DB) RegistrationRepository {
	return &registrationRepository{db: db}
}

func (r *registrationRepository) Create(registration *model.Registration) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(registration).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.TicketType{}).
			Where("id = ?", registration.TicketTypeID).
			UpdateColumn("sold", gorm.Expr("sold + ?", 1)).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *registrationRepository) FindByID(id uint) (*model.Registration, error) {
	var registration model.Registration

	if err := r.db.
		Preload("User").
		Preload("Event").
		Preload("TicketType").
		First(&registration, id).Error; err != nil {
		return nil, err
	}

	return &registration, nil
}

func (r *registrationRepository) FindByUserAndEvent(userID uint, eventID uint) (*model.Registration, error) {
	var registration model.Registration

	if err := r.db.
		Where("user_id = ? AND event_id = ? AND status = ?", userID, eventID, model.RegistrationStatusActive).
		First(&registration).Error; err != nil {
		return nil, err
	}

	return &registration, nil
}

func (r *registrationRepository) FindByUserID(userID uint) ([]model.Registration, error) {
	var registrations []model.Registration

	if err := r.db.
		Preload("User").
		Preload("Event").
		Preload("TicketType").
		Where("user_id = ?", userID).
		Order("created_at desc").
		Find(&registrations).Error; err != nil {
		return nil, err
	}

	return registrations, nil
}

func (r *registrationRepository) FindByEventID(eventID uint) ([]model.Registration, error) {
	var registrations []model.Registration

	if err := r.db.
		Preload("User").
		Preload("Event").
		Preload("TicketType").
		Where("event_id = ?", eventID).
		Order("created_at desc").
		Find(&registrations).Error; err != nil {
		return nil, err
	}

	return registrations, nil
}

func (r *registrationRepository) Update(registration *model.Registration) error {
	return r.db.Save(registration).Error
}

func (r *registrationRepository) Cancel(registration *model.Registration) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		registration.Status = model.RegistrationStatusCancelled

		if err := tx.Save(registration).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.TicketType{}).
			Where("id = ? AND sold > 0", registration.TicketTypeID).
			UpdateColumn("sold", gorm.Expr("sold - ?", 1)).Error; err != nil {
			return err
		}

		return nil
	})
}
