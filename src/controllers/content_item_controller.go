package controllers

import (
	"cms/exceptions"
	"cms/models"
	req "cms/requests/contentitem"
	"cms/services"
	"cms/validators"

	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type ContentItemController struct {
	db                 *gorm.DB
	contentItemService services.ContentItemService
}

func New(db *gorm.DB) *ContentItemController {
	return &ContentItemController{
		db:                 db,
		contentItemService: *services.NewContentItemService(db),
	}
}

func (controller *ContentItemController) Index(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")

	items, err := controller.contentItemService.GetContentItemsBySearchQuery(tenant_id)

	if err != nil {
		c.Error(err)
		return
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

	entity, err := controller.contentItemService.GetByID(tenant_id, content_item_id)

	if err != nil {
		c.Error(err)
		return
	}

	response := models.ToContentItemDTO(entity)

	c.IndentedJSON(http.StatusOK, response)
}

func (controller *ContentItemController) Create(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")

	var request *req.CreateRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		var ve validator.ValidationErrors

		// TODO eventually find a way to not do this
		if errors.As(err, &ve) {
			validationErr := exceptions.NewValidationError(validators.ConvertErrorsToLaravelErrorFormat(ve, request))
			c.Error(validationErr)
			return
		}

		c.Error(err)
		return
	}

	controller.contentItemService.Create(tenant_id, request)

	// Just output the request for testing
	c.IndentedJSON(http.StatusCreated, request)
}

func (controller *ContentItemController) Update(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")
	content_item_id := c.GetInt("content_item_id")

	var request *req.UpdateRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		var ve validator.ValidationErrors

		// TODO eventually find a way to not do this
		if errors.As(err, &ve) {
			validationErr := exceptions.NewValidationError(validators.ConvertErrorsToLaravelErrorFormat(ve, request))
			c.Error(validationErr)
			return
		}

		c.Error(err)
		return
	}

	controller.contentItemService.Update(tenant_id, content_item_id, request)

	// Just output the request for testing
	c.IndentedJSON(http.StatusNoContent, nil)
}

func (controller *ContentItemController) Modify(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")

	var request *req.CreateRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		var ve validator.ValidationErrors

		// TODO eventually find a way to not do this
		if errors.As(err, &ve) {
			validationErr := exceptions.NewValidationError(validators.ConvertErrorsToLaravelErrorFormat(ve, request))
			c.Error(validationErr)
			return
		}

		c.Error(err)
		return
	}

	controller.contentItemService.Create(tenant_id, request)

	// Just output the request for testing
	c.IndentedJSON(http.StatusCreated, request)
}

func (controller *ContentItemController) Destroy(c *gin.Context) {
	tenant_id := c.GetInt("tenant_id")
	content_item_id := c.GetInt("content_item_id")

	err := controller.contentItemService.DeleteById(tenant_id, content_item_id)

	if err != nil {
		c.Error(err)
		return
	}

	c.IndentedJSON(http.StatusNoContent, nil)
}
