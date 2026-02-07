package main

import (
	"log"
	"time"

	"shareinfo/config"
	authHandlers "shareinfo/internal/auth/handlers"
	authMiddleware "shareinfo/internal/auth/middleware"
	authServices "shareinfo/internal/auth/services"

	usersHandlers "shareinfo/internal/users/handlers"
	usersRepository "shareinfo/internal/users/repository"

	postsHandlers "shareinfo/internal/posts/handlers"
	postsRepository "shareinfo/internal/posts/repository"

	foldersHandlers "shareinfo/internal/folders/handlers"
	foldersRepository "shareinfo/internal/folders/repository"

	notificationsHandlers "shareinfo/internal/notifications/handlers"
	notificationsHub "shareinfo/internal/notifications/hub"
	notificationsRepository "shareinfo/internal/notifications/repository"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	cfg := config.LoadConfig()

	userRepo := usersRepository.NewUserRepository(usersRepository.Init(cfg))
	postRepo := postsRepository.NewPostRepository(usersRepository.Init(cfg))
	folderRepo := foldersRepository.NewFolderRepository(usersRepository.Init(cfg))
	notificationRepo := notificationsRepository.NewNotificationRepository(usersRepository.Init(cfg))

	authSvc := authServices.NewAuthService(cfg.JWTSecret)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"}, // Только разрешенные домены
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Access-Token"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Use(func(c *gin.Context) {
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: http://localhost:8080; font-src 'self'; connect-src 'self' http://localhost:8080; frame-ancestors 'self'; form-action 'self';")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	})

	r.Static("/uploads", "./uploads")
	r.Static("/docs", "./web/docs")

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))


	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "healthy"})
		})

		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandlers.RegisterUser(userRepo, authSvc))
			auth.POST("/login", authHandlers.Login(userRepo, authSvc))
			auth.POST("/logout", authHandlers.Logout())
		}

		users := api.Group("/users")
		{
			users.GET("/:username", authMiddleware.OptionalAuthMiddleware(authSvc), usersHandlers.GetProfile(userRepo))
		}

		profile := api.Group("/profile")
		profile.Use(authMiddleware.AuthMiddleware(authSvc)) 
		{

			profile.GET("", usersHandlers.GetProfile(userRepo))
			profile.PUT("", usersHandlers.UpdateProfile(userRepo))
			profile.DELETE("", usersHandlers.DeleteProfile(userRepo))
			profile.POST("/change-password", usersHandlers.ChangePassword(userRepo))
		}

	}

	r.NoRoute(func(c *gin.Context) {
		c.File("./web/index.html")
	})

	log.Println("Server starting on :8080")
	r.Run(":8080")
}