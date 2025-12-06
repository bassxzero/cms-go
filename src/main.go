package main

import (
	"cms/controllers"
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

func tenantIDMiddleware(c *gin.Context) {
	tenantID, err := strconv.Atoi(c.Param("tenant_id"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "tenant_id must be numeric"})
		return
	}
	c.Set("tenant_id", tenantID)
	c.Next()
}

func main() {

	connect()

	// migrations.Up(db)
	contentItemController := controllers.NewContentItemController(db)

	router := gin.Default()

	// Create the tenant
	{
		tenantGroup := router.Group("/1/tenant/:tenant_id", tenantIDMiddleware)

		tenantGroup.GET("/content-item", contentItemController.Index)
		// tenant.POST("/content-item", contentItemController.Create)
		// tenant.GET("/content-item/:content_item", contentItemController.Show)
		// tenant.PUT("/content-item/:content_item", contentItemController.Update)
		// tenant.DELETE("/content-item/:content_item", contentItemController.Delete)
	}

	// router.GET("/1/tenant/:tenant_id/content-item/", contentItemController.Index)

	router.Run("0.0.0.0:5051")
}
