package services

import (
	"cms/exceptions"
	"cms/models"
	req "cms/requests/contentitem"

	"errors"

	"gorm.io/datatypes"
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

func (service *ContentItemService) Create(tenant_id int, request *req.CreateRequest) (*models.ContentItem, error) {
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

func (service *ContentItemService) Update(tenant_id int, content_item_id int, request *req.UpdateRequest) (*models.ContentItem, error) {

	entity := models.ContentItem{
		ID:                   uint(content_item_id),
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
		Save(&entity).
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

func (service *ContentItemService) Modify(tenant_id int, request *req.ModifyRequest) (*models.ContentItem, error) {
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
