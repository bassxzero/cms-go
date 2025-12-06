package services

import (
	"cms/models"

	"gorm.io/gorm"
)

type ContentItemService struct {
	db *gorm.DB
}

func NewContentItemService(db *gorm.DB) *ContentItemService {
	return &ContentItemService{db: db}
}

func (service *ContentItemService) GetContentItemsBySearchQuery(tenant_id int) ([]models.ContentItem, error) {
	var output []models.ContentItem

	service.db.Limit(20).Find(&output)
	// fmt.Printf("%+v\n", output)

	return output, nil
}
