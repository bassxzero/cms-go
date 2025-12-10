package services

import (
	"cms/exceptions"
	"cms/models"
	"cms/types"

	"errors"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ContentItemService struct {
	db *gorm.DB
}

type CreateRequest struct {
	// TenantID             uint64          `json:"tenant_id"`
	Title             *string        `json:"title" binding:"omitempty,max=255"`
	Body              *string        `json:"body" binding:"omitempty,max=65535"`
	UrlSlug           string         `json:"url_slug" binding:"required,max=255,slug"`
	PublishedDatetime *types.JSTTime `json:"published_datetime" binding:"omitempty,iso8601"`

	SEO struct {
		Title       string  `json:"title" binding:"required,max=155"`
		Description *string `json:"description" binding:"omitempty,max=155"`
	} `json:"seo" validate:"required,dive"`

	Display struct {
		Status        string         `json:"status" binding:"required,oneof=draft published archived"`
		StartDatetime *types.JSTTime `json:"start_datetime" binding:"omitempty,iso8601"`
		EndDatetime   *types.JSTTime `json:"end_datetime" binding:"omitempty,iso8601"`
	} `json:"display" validate:"required,dive"`

	Metadata []models.ContentMetadata `json:"metadata" validate:"omitempty,dive"`

	// Child entities
	Tags       []int64 `json:"tags" validate:"omitempty,dive,required,gt=0,distinct"` //,tag_exists
	Categories []int64 `json:"categories" validate:"omitempty,dive,required,gt=0,distinct"`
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

func (service *ContentItemService) Create(tenant_id int, request *CreateRequest) (*models.ContentItem, error) {
	entity := models.ContentItem{
		TenantID:             uint64(tenant_id),
		Title:                request.Title,
		Body:                 request.Body,
		UrlSlug:              request.UrlSlug,
		PublishedDatetime:    request.PublishedDatetime, // parse to time if model expects time
		SeoTitle:             request.SEO.Title,
		SeoDescription:       request.SEO.Description,
		DisplayStatus:        request.Display.Status,
		DisplayStartDatetime: request.Display.StartDatetime,
		DisplayEndDatetime:   request.Display.EndDatetime,
		Metadata:             datatypes.NewJSONType(request.Metadata),

		// convert start/end datetime strings to your time type here
		// Metadata: request.MetadataJSON(), // marshal if your model expects JSON
	}

	err := service.db.
		Create(&entity).
		Error

	if err != nil {
		// if errors.Is(err, gorm.ErrRecordNotFound) {
		// 	// semantic equivalent of throwing EntityNotFoundException
		// 	return nil, exceptions.NewEntityNotFoundError()
		// }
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
