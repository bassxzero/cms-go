package controllers

import (
	"cms/exceptions"
	"cms/models"
	"cms/services"
	"cms/types"
	"cms/validators"
	"fmt"
	"net/http"

	"errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ContentItemController struct {
	db                 *gorm.DB
	contentItemService services.ContentItemService
}

func NewContentItemController(db *gorm.DB) *ContentItemController {
	return &ContentItemController{
		db:                 db,
		contentItemService: *services.NewContentItemService(db),
	}
}

func (controller *ContentItemController) Index(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")

	items, err := controller.contentItemService.GetContentItemsBySearchQuery(tenant_id)

	if err != nil {
		handleRESTError(err, c)
	}

	// Create responses
	responses := make([]models.ContentItemResponse, len(items))

	for i, m := range items {
		responses[i] = models.ToContentItemDTO(&m)
	}

	c.IndentedJSON(http.StatusOK, responses)
}

func (controller *ContentItemController) Show(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")
	content_item_id := c.GetInt("content_item_id")

	fmt.Println("ten = %d; id = %d", tenant_id, content_item_id)

	entity, err := controller.contentItemService.GetByID(tenant_id, content_item_id)

	if err != nil {
		handleRESTError(err, c)
	}

	response := models.ToContentItemDTO(entity)

	c.IndentedJSON(http.StatusOK, response)
}

type CreateRequest struct {
	// TenantID             uint64          `json:"tenant_id"`
	Title                *string         `json:"title" binding:"required"`
	Body                 *string         `json:"body" binding:"required"`
	UrlSlug              string          `json:"url_slug" binding:"required"`
	PublishedDatetime    *string         `json:"published_datetime" binding:"required"`
	SeoTitle             string          `json:"seo_title" binding:"required"`
	SeoDescription       *string         `json:"seo_description" binding:"required"`
	DisplayStatus        string          `json:"display_status" binding:"required"`
	DisplayStartDatetime *types.JSTTime  `json:"display_start_datetime" binding:"required"`
	DisplayEndDatetime   *types.JSTTime  `json:"display_end_datetime" binding:"required"`
	Metadata             *datatypes.JSON `gorm:"type:json" json:"metadata" binding:"required"`
}

func (controller *ContentItemController) Create(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")

	fmt.Println("ten = %d; id = %d", tenant_id)

	var request CreateRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		if ve, ok := err.(validator.ValidationErrors); ok {
			out := validators.ConvertErrorsToLaravelErrorFormat(ve, request)

			c.IndentedJSON(http.StatusBadRequest, gin.H{"errors": out})
			return
		}

		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.IndentedJSON(http.StatusCreated, nil)
}

func (controller *ContentItemController) Destroy(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")
	content_item_id := c.GetInt("content_item_id")

	fmt.Println("ten = %d; id = %d", tenant_id, content_item_id)

	err := controller.contentItemService.DeleteById(tenant_id, content_item_id)

	if err != nil {
		handleRESTError(err, c)
	}

	c.IndentedJSON(http.StatusNoContent, nil)
}

func handleRESTError(err error, c *gin.Context) {
	if err != nil {
		var re exceptions.RESTError
		switch {
		case errors.As(err, &re):
			c.AbortWithStatusJSON(re.Status(), gin.H{"message": re.Error()})
		default:
			e := exceptions.NewServerError()
			c.AbortWithStatusJSON(e.Status(), gin.H{"message": e.Error()})
		}
		return
	}
}
