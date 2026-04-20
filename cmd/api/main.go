package main

import (
	"log"
	"net/http"
	"url-shortener/internal/config"
	"url-shortener/internal/db"
	"url-shortener/internal/handlers"
	"url-shortener/internal/middleware"
	"url-shortener/internal/repository"
	"url-shortener/internal/service"

	_ "url-shortener/docs" // Swagger generated docs

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           URL Shortener API
// @version         1.0
// @description     A high-performance URL shortener service built with Go.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-KEY

func main() {
	// 1. Load Configurations
	cfg := config.Load()

	// 2. Initialize Database
	database, err := db.InitPostgres(cfg.GetDBDSN())
	if err != nil {
		log.Fatalf("Fatal: Database initialization failed: %v", err)
	}

	// 3. Dependency Injection
	urlRepo := repository.NewGORMURLRepository(database)
	urlService := service.NewURLService(urlRepo)
	urlHandler := handlers.NewURLHandler(urlService, cfg.BaseURL)

	// 4. Register HTTP Routing
	mux := http.NewServeMux()

	// Swagger UI
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	// API Endpoints
	mux.Handle("/shorten", middleware.APIKeyMiddleware(cfg.APIKey)(http.HandlerFunc(urlHandler.Shorten)))
	mux.HandleFunc("/", urlHandler.Redirect)

	log.Println("URL Shortener API Booted on port " + cfg.Port)
	
	// Use BaseURL for Swagger log to be accurate in production
	swaggerURL := cfg.BaseURL
	if swaggerURL[len(swaggerURL)-1] != '/' {
		swaggerURL += "/"
	}
	log.Printf("Swagger Documentation available at %sswagger/index.html\n", swaggerURL)

	// 5. Apply Global Middleware
	handler := middleware.EnableCORS(mux, cfg.AllowedOrigins)

	// 6. Ignition
	if err := http.ListenAndServe(":"+cfg.Port, handler); err != nil {
		log.Fatalf("Server interrupted: %v", err)
	}
}
