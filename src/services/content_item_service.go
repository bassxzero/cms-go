package services

import (
	"cms/exceptions"
	"cms/models"

	"errors"

	"gorm.io/gorm"
)

type ContentItemService struct {
	db *gorm.DB
}

func NewContentItemService(db *gorm.DB) *ContentItemService {
	return &ContentItemService{db: db}
}

func (service *ContentItemService) GetContentItemsBySearchQuery(tenant_id int) ([]models.ContentItem, error) {
	var entities []models.ContentItem

	service.db.
		Where("tenant_id = ?", tenant_id).
		Limit(20).
		Find(&entities)

	return entities, nil
}

func (service *ContentItemService) GetByID(tenant_id int, content_item_id int) (*models.ContentItem, error) {
	var entity models.ContentItem

	err := service.db.
		Where("tenant_id = ?", tenant_id).
		First(&entity, content_item_id).
		Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// semantic equivalent of throwing EntityNotFoundException
			return nil, exceptions.NewEntityNotFoundError()
		}
		// real DB error
		return nil, err
	}

	return &entity, nil
}

func (service *ContentItemService) DeleteById(tenant_id int, content_item_id int) error {
	entity, err := service.GetByID(tenant_id, content_item_id)

	if err != nil {
		return err
	}

	err = service.db.Delete(&entity).Error
	if err != nil {
		return err
	}

	return nil
}
