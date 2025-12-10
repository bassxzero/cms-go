package models

import (
	"cms/types"

	"gorm.io/datatypes"
)

// Model type
type ContentItem struct {
	ID                   uint                                  `gorm:"primaryKey" json:"id"`
	TenantID             uint64                                `json:"tenant_id"`
	Title                *string                               `json:"title"`
	Body                 *string                               `json:"body"`
	UrlSlug              string                                `json:"url_slug"`
	PublishedDatetime    *types.JSTTime                        `json:"published_datetime"`
	SeoTitle             string                                `json:"seo_title"`
	SeoDescription       *string                               `json:"seo_description"`
	DisplayStatus        string                                `json:"display_status"`
	DisplayStartDatetime *types.JSTTime                        `json:"display_start_datetime"`
	DisplayEndDatetime   *types.JSTTime                        `json:"display_end_datetime"`
	Metadata             datatypes.JSONType[[]ContentMetadata] `gorm:"type:jsonb" json:"metadata"`
	CreatedAt            *types.JSTTime                        `json:"created_at"`
	UpdatedAt            *types.JSTTime                        `json:"updated_at"`
	DeletedAt            *types.JSTTime                        `json:"deleted_at"`
}

// response type

type ContentItemResponse struct {
	ID                uint              `json:"id"`
	TenantID          uint64            `json:"tenant_id"`
	Title             *string           `json:"title"`
	Body              *string           `json:"body"`
	UrlSlug           string            `json:"url_slug"`
	PublishedDatetime *types.JSTTime    `json:"published_datetime"`
	SEO               SEOInfo           `json:"seo"`
	Display           DisplayInfo       `json:"display"`
	Metadata          []ContentMetadata `json:"metadata"`
	CreatedAt         *types.JSTTime    `json:"created_at"`
	UpdatedAt         *types.JSTTime    `json:"updated_at"`
	DeletedAt         *types.JSTTime    `json:"deleted_at"`
}

type SEOInfo struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
}

type DisplayInfo struct {
	Status        string         `json:"status"`
	StartDatetime *types.JSTTime `json:"start_datetime"`
	EndDatetime   *types.JSTTime `json:"end_datetime"`
}

type ContentMetadata struct {
	Property string `json:"property" validate:"required_without=Name,omitempty"`
	Name     string `json:"name" validate:"required_without=Property,omitempty"`
	Content  string `json:"content" validate:"required"`
}

func ToContentItemDTO(m *ContentItem) ContentItemResponse {
	return ContentItemResponse{
		ID:                m.ID,
		TenantID:          m.TenantID,
		Title:             m.Title,
		Body:              m.Body,
		UrlSlug:           m.UrlSlug,
		PublishedDatetime: m.PublishedDatetime,
		SEO: SEOInfo{
			Title:       m.SeoTitle,
			Description: m.SeoDescription,
		},
		Display: DisplayInfo{
			Status:        m.DisplayStatus,
			StartDatetime: m.DisplayStartDatetime,
			EndDatetime:   m.DisplayEndDatetime,
		},
		Metadata:  m.Metadata.Data(),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: m.DeletedAt,
	}
}
