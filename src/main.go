package main

import (
	"bytes"
	"cms/controllers"
	"cms/validators"
	"encoding/json"
	"io"
	"strings"

	// "cms/validators"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// var db *sql.DB

var db *gorm.DB

func connect() {
	// refer https://github.com/go-sql-driver/mysql#dsn-data-source-name for details
	dsn := fmt.Sprintf("%s:%s@tcp(data-access-db:3306)/cms?charset=utf8mb4&parseTime=True&loc=Local", os.Getenv("DBUSER"), os.Getenv("DBPASS"))

	var err error

	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
}

func intParamParserMiddlewareFactory(parmName string) func(*gin.Context) {

	return func(c *gin.Context) {
		param, err := strconv.Atoi(c.Param(parmName))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%s must be numeric", parmName)})
			return
		}
		c.Set(parmName, param)
		c.Next()
	}
}

func RequestNormalization(c *gin.Context) {
	raw, err := c.GetRawData()
	if err != nil {
		c.Next()
		return
	}

	var body map[string]any

	if err := json.Unmarshal(raw, &body); err == nil {
		for key, value := range body {
			if stringValue, ok := value.(string); ok {
				trimmed := strings.TrimSpace(stringValue)
				if trimmed == "" {
					body[key] = nil
					continue
				}

				body[key] = trimmed
			}
		}
		if b, err := json.Marshal(body); err == nil {
			c.Request.Body = io.NopCloser(bytes.NewBuffer(b))
			c.Request.ContentLength = int64(len(b))
		}
	}

	c.Next()
}

func main() {

	validators.Initialize()

	connect()

	// migrations.Up(db)
	contentItemController := controllers.NewContentItemController(db)

	router := gin.Default()

	// Trim strings
	router.Use(RequestNormalization)

	// Create the tenant
	{
		// Tenant Group
		tenantIDMiddleware := intParamParserMiddlewareFactory("tenant_id")
		tenantGroup := router.Group("/1/tenant/:tenant_id", tenantIDMiddleware)

		{ // Content Items
			// Base group
			contentItemBaseGroup := tenantGroup.Group("/content-item")

			contentItemBaseGroup.GET("", contentItemController.Index)   // Index
			contentItemBaseGroup.POST("", contentItemController.Create) // Create

			// Group that has :content_item_id path param
			contentIDMiddleware := intParamParserMiddlewareFactory("content_item_id")
			contentItemParamGroup := contentItemBaseGroup.Group("/:content_item_id", contentIDMiddleware)

			contentItemParamGroup.GET("", contentItemController.Show)       // Show
			contentItemParamGroup.DELETE("", contentItemController.Destroy) // Delete
		}

		// tenant.PUT("/content-item/:content_item", contentItemController.Update)
		// tenant.Patch("/content-item/:content_item", contentItemController.Modify)
	}

	router.Run("0.0.0.0:5051")
}
