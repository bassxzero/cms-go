package controllers

import (
	"cms/models"
	"cms/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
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

	fmt.Println("Tenant_id = ", tenant_id)

	items, err := controller.contentItemService.GetContentItemsBySearchQuery(tenant_id)

	if err != nil {
		panic(err)
	}

	// Create responses
	responses := make([]models.ContentItemResponse, len(items))

	for i, m := range items {
		responses[i] = models.ToContentItemDTO(m)
	}

	c.IndentedJSON(http.StatusOK, responses)
}
