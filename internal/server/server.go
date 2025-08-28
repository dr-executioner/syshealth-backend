package server

import (
	"fmt"
	"log"
	"os"
	"syshealth-backend/internal/api"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type Server struct {
	App *fiber.App
}

func NewServer() *Server {
	app := fiber.New()

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, X-API-Key",
	}))

	// Register routes
	api.RegisterRoutes(app)

	return &Server{App: app}
}

func (s *Server) Run() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)

	fmt.Println("🚀 Server running on", addr)
	if err := s.App.Listen(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
