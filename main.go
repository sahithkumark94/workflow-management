package main

import (
	"log"
	"os"
	"os/exec"

	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"
	// Swagger imports
	"github.com/swaggo/gin-swagger"
	"github.com/swaggo/files"
	"gorm.io/driver/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/sahithkumark94/workflow-management/models"
	"github.com/sahithkumark94/workflow-management/routes"

	_ "github.com/sahithkumark94/workflow-management/docs"

)

func main() {
	// Automatically generate Swagger docs
	if err := exec.Command("swag", "init").Run(); err != nil {
		log.Printf("Warning: failed to generate Swagger docs: %v", err)
	}
	// Load .env file if present
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "tasks.db"
	}

	var db *gorm.DB
	var err error
	if isPostgresURL(dbURL) {
		db, err = gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	} else {
		db, err = gorm.Open(sqlite.Open(dbURL), &gorm.Config{})
	}
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}



	if err := models.MigrateTask(db); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	r := gin.Default()
	routes.RegisterTaskRoutes(r, db)

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}

// isPostgresURL checks if the DATABASE_URL is for Postgres
func isPostgresURL(url string) bool {
	return len(url) > 0 && (url[:8] == "postgres" || url[:5] == "host=")
}
