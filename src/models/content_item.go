package models

import (
	"time"
)

// Model type

type ContentItem struct {
	ID                   uint       `gorm:"primaryKey" json:"id"`
	TenantID             uint64     `json:"tenant_id"`
	Title                *string    `json:"title"`
	Body                 *string    `json:"body"`
	UrlSlug              string     `json:"url_slug"`
	PublishedDatetime    *string    `json:"published_datetime"`
	SeoTitle             string     `json:"seo_title"`
	SeoDescription       *string    `json:"seo_description"`
	DisplayStatus        string     `json:"display_status"`
	DisplayStartDatetime *time.Time `json:"display_start_datetime"`
	DisplayEndDatetime   *time.Time `json:"display_end_datetime"`
	Metadata             *string    `json:"metadata"`
	CreatedAt            *time.Time `json:"created_at"`
	UpdatedAt            *time.Time `json:"updated_at"`
	DeletedAt            *time.Time `json:"deleted_at"`
}

// response type

type ContentItemResponse struct {
	ID                uint        `json:"id"`
	TenantID          uint64      `json:"tenant_id"`
	Title             *string     `json:"title"`
	Body              *string     `json:"body"`
	UrlSlug           string      `json:"url_slug"`
	PublishedDatetime *string     `json:"published_datetime"`
	SEO               SEOInfo     `json:"seo"`
	Display           DisplayInfo `json:"display"`
	Metadata          *string     `json:"metadata"`
	CreatedAt         *time.Time  `json:"created_at"`
	UpdatedAt         *time.Time  `json:"updated_at"`
	DeletedAt         *time.Time  `json:"deleted_at"`
}

type SEOInfo struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
}

type DisplayInfo struct {
	Status        string     `json:"status"`
	StartDatetime *time.Time `json:"start_datetime"`
	EndDatetime   *time.Time `json:"end_datetime"`
}

func ToContentItemDTO(m ContentItem) ContentItemResponse {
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
		Metadata:  nil, // map your JSON/relations if needed
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: m.DeletedAt,
	}
}
