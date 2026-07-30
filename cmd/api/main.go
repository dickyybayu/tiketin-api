package main

import (
	"log"
	"os"

	"github.com/dickyybayu/tiketin-api/config"
	"github.com/dickyybayu/tiketin-api/internal/handler"
	"github.com/dickyybayu/tiketin-api/internal/middleware"
	"github.com/dickyybayu/tiketin-api/internal/model"
	"github.com/dickyybayu/tiketin-api/internal/repository"
	"github.com/dickyybayu/tiketin-api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: .env file not found")
	}

	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Event{},
		&model.TicketType{},
		&model.Registration{},
	); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	router := gin.New()
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.RecoveryMiddleware())

	healthHandler := handler.NewHealthHandler(db)
	router.GET("/health", healthHandler.Check)

	authRepository := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepository)
	authHandler := handler.NewAuthHandler(authService)

	categoryRepository := repository.NewCategoryRepository(db)
	categoryService := service.NewCategoryService(categoryRepository)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	eventRepository := repository.NewEventRepository(db)
	eventService := service.NewEventService(eventRepository, categoryRepository)
	eventHandler := handler.NewEventHandler(eventService)

	ticketTypeRepository := repository.NewTicketTypeRepository(db)
	ticketTypeService := service.NewTicketTypeService(ticketTypeRepository, eventRepository)
	ticketTypeHandler := handler.NewTicketTypeHandler(ticketTypeService)

	registrationRepository := repository.NewRegistrationRepository(db)
	registrationService := service.NewRegistrationService(
		registrationRepository,
		eventRepository,
		ticketTypeRepository,
	)
	registrationHandler := handler.NewRegistrationHandler(registrationService)

	api := router.Group("/api")

	authRoutes := api.Group("/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	protectedRoutes := api.Group("")
	protectedRoutes.Use(middleware.AuthMiddleware())
	{
		protectedRoutes.GET("/me", func(c *gin.Context) {
			userID, _ := c.Get("user_id")
			userRole, _ := c.Get("user_role")

			c.JSON(200, gin.H{
				"data": gin.H{
					"user_id": userID,
					"role":    userRole,
				},
				"message": "authenticated user",
			})
		})

		protectedRoutes.GET(
			"/organizer/dashboard",
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			func(c *gin.Context) {
				c.JSON(200, gin.H{
					"data": gin.H{
						"message": "welcome to organizer dashboard",
					},
					"message": "organizer access granted",
				})
			},
		)

		protectedRoutes.GET(
			"/admin/dashboard",
			middleware.RoleMiddleware(model.UserRoleAdmin),
			func(c *gin.Context) {
				c.JSON(200, gin.H{
					"data": gin.H{
						"message": "welcome to admin dashboard",
					},
					"message": "admin access granted",
				})
			},
		)

	}

	categoryRoutes := api.Group("/categories")
	{
		categoryRoutes.GET("", categoryHandler.FindAll)
		categoryRoutes.GET("/:id", categoryHandler.FindByID)

		categoryRoutes.POST(
			"",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleAdmin),
			categoryHandler.Create,
		)

		categoryRoutes.PUT(
			"/:id",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleAdmin),
			categoryHandler.Update,
		)

		categoryRoutes.DELETE(
			"/:id",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleAdmin),
			categoryHandler.Delete,
		)
	}

	eventRoutes := api.Group("/events")
	{
		eventRoutes.GET("", eventHandler.FindAll)
		eventRoutes.GET("/:id", eventHandler.FindByID)

		eventRoutes.POST(
			"",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			eventHandler.Create,
		)

		eventRoutes.PUT(
			"/:id",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			eventHandler.Update,
		)

		eventRoutes.DELETE(
			"/:id",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			eventHandler.Delete,
		)

		eventRoutes.PATCH(
			"/:id/publish",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			eventHandler.Publish,
		)
	}

	ticketTypeRoutes := api.Group("")
	{
		ticketTypeRoutes.GET(
			"/events/:id/ticket-types",
			ticketTypeHandler.FindByEventID,
		)

		ticketTypeRoutes.POST(
			"/events/:id/ticket-types",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			ticketTypeHandler.Create,
		)
		ticketTypeRoutes.PUT(
			"/ticket-types/:id",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			ticketTypeHandler.Update,
		)

		ticketTypeRoutes.DELETE(
			"/ticket-types/:id",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			ticketTypeHandler.Delete,
		)
	}

	registrationRoutes := api.Group("")
	{
		registrationRoutes.POST(
			"/events/:id/register",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleAttendee),
			registrationHandler.Register,
		)

		registrationRoutes.GET(
			"/my-registrations",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleAttendee),
			registrationHandler.FindMyRegistrations,
		)

		registrationRoutes.GET(
			"/events/:id/registrations",
			middleware.AuthMiddleware(),
			middleware.RoleMiddleware(model.UserRoleOrganizer, model.UserRoleAdmin),
			registrationHandler.FindByEventID,
		)

		registrationRoutes.PATCH(
			"/registrations/:id/cancel",
			middleware.AuthMiddleware(),
			registrationHandler.Cancel,
		)
	}

	adminRoutes := api.Group("/admin")
	adminRoutes.Use(middleware.AuthMiddleware())
	adminRoutes.Use(middleware.RoleMiddleware(model.UserRoleAdmin))
	{
		adminRoutes.GET("/events", eventHandler.FindAllAdmin)
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server is running on port %s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
