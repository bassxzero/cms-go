package main

import (
	"bytes"
	"cms/controllers"
	"cms/exceptions"
	"cms/validators"
	"encoding/json"
	"errors"
	"io"
	"strings"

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

func ErrorHandler(c *gin.Context) {
	c.Next() // Step1: Process the request first.
	// Which means this code will run when we come back up the chain

	if len(c.Errors) > 0 {
		// Step3: Use the last error
		err := c.Errors.Last().Err

		fmt.Println("\nWe made it to the error handler")

		if err != nil {

			var ve *exceptions.ValidationError
			var re exceptions.RESTError
			var ute *json.UnmarshalTypeError

			switch {
			case errors.As(err, &ve):
				c.IndentedJSON(ve.Status(), ve.Payload)
				return

			case errors.As(err, &re):
				c.IndentedJSON(re.Status(), gin.H{"message": re.Error()})
				return

			case errors.As(err, &ute):
				// Build a Laravel-like response
				field := ute.Field // e.g. "title"
				out := validators.NewLaravelError()

				msg := fmt.Sprintf("The %s field must be a %s.", strings.ToLower(field), ute.Type)

				out.Message = msg
				errorArray := []string{}
				errorArray = append(errorArray, msg)

				prettyFieldName := validators.GetJSONFieldName(ute.Type, field)
				out.Errors[prettyFieldName] = errorArray

				// TODO make this a custom error type and return
				c.IndentedJSON(http.StatusUnprocessableEntity, out)
				return

			default:
				e := exceptions.NewServerError()
				c.IndentedJSON(e.Status(), gin.H{"message": e.Error()})
			}
			return
		}
	}
}

func main() {

	validators.Initialize()

	connect()

	// migrations.Up(db)
	contentItemController := controllers.NewContentItemController(db)

	// Try and force colors but it doesn't work
	gin.ForceConsoleColor()

	router := gin.Default()

	// Trim strings
	router.Use(RequestNormalization)
	router.Use(ErrorHandler)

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
