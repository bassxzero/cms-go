package contentitem

import (
	"cms/models"
	"cms/types"
)

type UpdateRequest struct {
	// TenantID             uint64          `json:"tenant_id"`
	// ID                uint           `json:"id" binding:"required"`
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
