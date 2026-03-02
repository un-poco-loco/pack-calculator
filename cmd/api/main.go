package main

import (
	"log"
	"re-partners/internal/config"
	"re-partners/internal/handler"
	"re-partners/internal/middleware"
	"re-partners/internal/model"
	"re-partners/internal/repository/postgres"
	"re-partners/internal/service"

	"github.com/gin-gonic/gin"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	db, err := initDatabase(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&model.PackSize{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	if err := seedDefaultPackSizes(db); err != nil {
		log.Printf("seed defaults: %v", err)
	}

	packRepo := postgres.NewPackRepository(db)
	packService := service.NewPackService(packRepo)
	calculatorService := service.NewCalculatorService(packService)

	healthHandler := handler.NewHealthHandler(db)
	packHandler := handler.NewPackHandler(packService)
	calculatorHandler := handler.NewCalculatorHandler(calculatorService)

	router := setupRouter(healthHandler, packHandler, calculatorHandler, cfg)

	log.Printf("Starting server on port %s in %s mode", cfg.Port, cfg.Environment)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initDatabase(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(pgdriver.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func setupRouter(
	healthHandler *handler.HealthHandler,
	packHandler *handler.PackHandler,
	calculatorHandler *handler.CalculatorHandler,
	cfg *config.Config,
) *gin.Engine {
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())

	router.GET("/health", healthHandler.Health)
	router.GET("/health/db", healthHandler.HealthDB)

	api := router.Group("/api")
	{
		api.POST("/calculate", calculatorHandler.Calculate)
		api.GET("/pack-sizes", packHandler.GetPackSizes)
		api.POST("/pack-sizes", packHandler.AddPackSize)
		api.DELETE("/pack-sizes/:size", packHandler.DeletePackSize)
		api.PUT("/pack-sizes", packHandler.UpdatePackSizes)
		api.POST("/pack-sizes/reset", packHandler.ResetPackSizes)
	}

	router.Static("/assets", cfg.FrontendDir+"/assets")
	router.StaticFile("/", cfg.FrontendDir+"/index.html")
	router.StaticFile("/favicon.ico", cfg.FrontendDir+"/favicon.ico")

	router.NoRoute(func(c *gin.Context) {
		c.File(cfg.FrontendDir + "/index.html")
	})

	return router
}

func seedDefaultPackSizes(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.PackSize{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	defaultSizes := []int{250, 500, 1000, 2000, 5000}
	for _, size := range defaultSizes {
		pack := model.PackSize{Size: size, IsActive: true}
		if err := db.Create(&pack).Error; err != nil {
			return err
		}
	}

	return nil
}
