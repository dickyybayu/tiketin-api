package repository

import (
	"github.com/dickyybayu/tiketin-api/internal/dto"
	"github.com/dickyybayu/tiketin-api/internal/model"
	"gorm.io/gorm"
)

type EventRepository interface {
	Create(event *model.Event) error
	FindAll(query dto.EventQueryRequest) ([]model.Event, int64, error)
	FindAllAdmin(query dto.EventQueryRequest) ([]model.Event, int64, error)
	FindByID(id uint) (*model.Event, error)
	FindByOrganizerID(organizerID uint) ([]model.Event, error)
	Update(event *model.Event) error
	Delete(event *model.Event) error
}

type eventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) EventRepository {
	return &eventRepository{db: db}
}

func (r *eventRepository) Create(event *model.Event) error {
	return r.db.Create(event).Error
}

func (r *eventRepository) FindAll(query dto.EventQueryRequest) ([]model.Event, int64, error) {
	var events []model.Event
	var totalData int64

	db := r.db.Model(&model.Event{})

	if query.Search != "" {
		db = db.Where("title ILIKE ? OR description ILIKE ?", "%"+query.Search+"%", "%"+query.Search+"%")
	}

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	if query.CategoryID != 0 {
		db = db.Where("category_id = ?", query.CategoryID)
	}

	if err := db.Count(&totalData).Error; err != nil {
		return nil, 0, err
	}

	sort := "created_at"
	order := "desc"

	if query.Sort != "" {
		allowedSorts := map[string]bool{
			"created_at": true,
			"start_at":   true,
			"title":      true,
		}

		if allowedSorts[query.Sort] {
			sort = query.Sort
		}
	}

	if query.Order == "asc" || query.Order == "desc" {
		order = query.Order
	}

	page := query.Page
	pageSize := query.PageSize

	if page <= 0 {
		page = 1
	}

	if pageSize <= 0 {
		pageSize = 10
	}

	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	if err := db.
		Select("id", "title", "slug", "description", "location", "start_at", "end_at", "status", "organizer_id", "category_id", "created_at").
		Preload("Organizer", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "email", "role")
		}).
		Preload("Category", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "slug")
		}).
		Order(sort + " " + order).
		Limit(pageSize).
		Offset(offset).
		Find(&events).Error; err != nil {
		return nil, 0, err
	}

	return events, totalData, nil
}

func (r *eventRepository) FindAllAdmin(query dto.EventQueryRequest) ([]model.Event, int64, error) {
	var events []model.Event
	var totalData int64

	db := r.db.Model(&model.Event{})

	if query.Search != "" {
		db = db.Where("title ILIKE ? OR description ILIKE ?", "%"+query.Search+"%", "%"+query.Search+"%")
	}

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	if query.CategoryID != 0 {
		db = db.Where("category_id = ?", query.CategoryID)
	}

	if err := db.Count(&totalData).Error; err != nil {
		return nil, 0, err
	}

	sort := "created_at"
	order := "desc"

	if query.Sort != "" {
		allowedSorts := map[string]bool{
			"created_at": true,
			"start_at":   true,
			"title":      true,
		}

		if allowedSorts[query.Sort] {
			sort = query.Sort
		}
	}

	if query.Order == "asc" || query.Order == "desc" {
		order = query.Order
	}

	page := query.Page
	pageSize := query.PageSize

	if page <= 0 {
		page = 1
	}

	if pageSize <= 0 {
		pageSize = 10
	}

	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	if err := db.
		Preload("Organizer").
		Preload("Category").
		Preload("TicketTypes").
		Order(sort + " " + order).
		Limit(pageSize).
		Offset(offset).
		Find(&events).Error; err != nil {
		return nil, 0, err
	}

	return events, totalData, nil
}

func (r *eventRepository) FindByID(id uint) (*model.Event, error) {
	var event model.Event

	if err := r.db.
		Preload("Organizer").
		Preload("Category").
		First(&event, id).Error; err != nil {
		return nil, err
	}

	return &event, nil
}

func (r *eventRepository) FindByOrganizerID(organizerID uint) ([]model.Event, error) {
	var events []model.Event

	if err := r.db.
		Preload("Organizer").
		Preload("Category").
		Where("organizer_id = ?", organizerID).
		Order("created_at desc").
		Find(&events).Error; err != nil {
		return nil, err
	}

	return events, nil
}

func (r *eventRepository) Update(event *model.Event) error {
	return r.db.Save(event).Error
}

func (r *eventRepository) Delete(event *model.Event) error {
	return r.db.Delete(event).Error
}
