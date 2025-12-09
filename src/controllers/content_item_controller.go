package controllers

import (
	"cms/exceptions"
	"cms/models"
	"cms/services"
	"cms/validators"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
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

	fmt.Printf("ten = %d; id = %d", tenant_id, content_item_id)

	entity, err := controller.contentItemService.GetByID(tenant_id, content_item_id)

	if err != nil {
		handleRESTError(err, c)
	}

	response := models.ToContentItemDTO(entity)

	c.IndentedJSON(http.StatusOK, response)
}

type CreateRequest struct {
	// TenantID             uint64          `json:"tenant_id"`
	Title *string `json:"title" binding:"omitnil,omitempty,max=255"`
	// Body  *string `json:"body" binding:"required"`
	// UrlSlug              string          `json:"url_slug" binding:"required"`
	// PublishedDatetime    *string         `json:"published_datetime" binding:"required"`
	// SeoTitle             string          `json:"seo_title" binding:"required"`
	// SeoDescription       *string         `json:"seo_description" binding:"required"`
	// DisplayStatus        string          `json:"display_status" binding:"required"`
	// DisplayStartDatetime *types.JSTTime  `json:"display_start_datetime" binding:"required"`
	// DisplayEndDatetime   *types.JSTTime  `json:"display_end_datetime" binding:"required"`
	// Metadata             *datatypes.JSON `gorm:"type:json" json:"metadata" binding:"required"`
}

func (controller *ContentItemController) Create(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")

	fmt.Printf("ten = %d\n", tenant_id)

	var request CreateRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		var ute *json.UnmarshalTypeError
		var ve validator.ValidationErrors

		switch {
		case errors.As(err, &ute):
			// Build a Laravel-like response
			field := ute.Field // e.g. "title"
			out := validators.NewLaravelError()

			msg := fmt.Sprintf("The %s field must be a %s.", strings.ToLower(field), ute.Type)

			out.Message = msg
			errorArray := []string{}
			errorArray = append(errorArray, msg)

			prettyFieldName := validators.GetJSONFieldName(request, field)
			out.Errors[prettyFieldName] = errorArray

			c.IndentedJSON(http.StatusUnprocessableEntity, out)
			return

		case errors.As(err, &ve):

			// ve, ok := err.(validator.ValidationErrors); ok:
			out := validators.ConvertErrorsToLaravelErrorFormat(ve, request)
			c.IndentedJSON(http.StatusUnprocessableEntity, out)

			return
		default:
			c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// if ve, ok := err.(validator.ValidationErrors); ok {
		// 	out := validators.ConvertErrorsToLaravelErrorFormat(ve, request)

		// 	c.IndentedJSON(http.StatusUnprocessableEntity, gin.H{"errors": out})
		// 	return
		// }
	}

	// Just output the request for testing
	c.IndentedJSON(http.StatusCreated, request)
}

func (controller *ContentItemController) Destroy(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")
	content_item_id := c.GetInt("content_item_id")

	fmt.Printf("ten = %d; id = %d\n", tenant_id, content_item_id)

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
