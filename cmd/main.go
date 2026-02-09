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
		posts := api.Group("/posts")
		{
			posts.GET("", postsHandlers.GetPublicPosts(postRepo))
			posts.POST("", authMiddleware.OptionalAuthMiddleware(authSvc), postsHandlers.CreatePost(postRepo))
			
			posts.GET("/:link", authMiddleware.OptionalAuthMiddleware(authSvc), postsHandlers.GetPostByLink(postRepo))
			posts.PUT("/:link", authMiddleware.OptionalAuthMiddleware(authSvc), postsHandlers.UpdatePost(postRepo))
			posts.DELETE("/:link", authMiddleware.OptionalAuthMiddleware(authSvc), postsHandlers.DeletePost(postRepo))
			
			posts.POST("/:link/verify-token", postsHandlers.VerifyPostToken(postRepo))
			posts.GET("/:link/comments", postsHandlers.GetComments(postRepo))
			posts.POST("/:link/comments", authMiddleware.OptionalAuthMiddleware(authSvc), postsHandlers.CreateComment(postRepo, notificationRepo, notificationHub))
		}

		
		api.GET("/p/:username/:link", authMiddleware.OptionalAuthMiddleware(authSvc), postsHandlers.GetPostByUsernameAndLink(postRepo))
		api.GET("/p/:username", postsHandlers.GetPublicPostsByUsername(postRepo))
		api.GET("/users/:username/posts", postsHandlers.GetAllPostsByUsername(postRepo))
		myPosts := api.Group("/my-posts")
		myPosts.Use(authMiddleware.AuthMiddleware(authSvc))
		{
			myPosts.GET("", postsHandlers.GetMyPosts(postRepo))
			myPosts.GET("/archived", postsHandlers.GetMyArchivedPosts(postRepo))
		}

		postArchive := api.Group("/posts/:link")
		postArchive.Use(authMiddleware.OptionalAuthMiddleware(authSvc))
		{
			postArchive.POST("/archive", postsHandlers.ArchivePost(postRepo))
		}
		postManage := api.Group("/posts/:link")
		postManage.Use(authMiddleware.AuthMiddleware(authSvc))
		{
			postManage.POST("/activate", postsHandlers.ActivatePost(postRepo))
			postManage.DELETE("/permanent", postsHandlers.DeletePostPermanently(postRepo))
			postManage.POST("/regenerate-token", postsHandlers.RegeneratePostToken(postRepo))
		}

		myComments := api.Group("/my-comments")
		myComments.Use(authMiddleware.AuthMiddleware(authSvc))
		{
			myComments.GET("", postsHandlers.GetMyComments(postRepo))
		}
		comments := api.Group("/comments")
		{
			comments.PUT("/:id", authMiddleware.OptionalAuthMiddleware(authSvc), postsHandlers.UpdateComment(postRepo))
			comments.DELETE("/:id", authMiddleware.OptionalAuthMiddleware(authSvc), postsHandlers.DeleteComment(postRepo))
		}

		folders := api.Group("/folders")
		folders.Use(authMiddleware.AuthMiddleware(authSvc))
		{
			folders.GET("", foldersHandlers.GetFolders(folderRepo))
			folders.POST("", foldersHandlers.CreateFolder(folderRepo))
			
			folders.GET("/p/:folder_name", foldersHandlers.GetPrivateFolderByName(folderRepo))
			
			folders.PUT("/manage/:id", foldersHandlers.UpdateFolder(folderRepo))
			folders.DELETE("/manage/:id", foldersHandlers.DeleteFolder(folderRepo))
			folders.POST("/manage/:id/posts/:post_id", foldersHandlers.AddPostToFolder(folderRepo, postRepo))
			folders.DELETE("/manage/:id/posts/:post_id", foldersHandlers.RemovePostFromFolder(folderRepo))
		}
		api.GET("/folders/:username/:folder_name", authMiddleware.OptionalAuthMiddleware(authSvc), foldersHandlers.GetFolderByUserAndName(folderRepo))
		
		admin := api.Group("/admin")
		admin.Use(authMiddleware.AuthMiddleware(authSvc))
		admin.Use(authMiddleware.AdminMiddleware(userRepo))
		{
			admin.GET("/users", usersHandlers.GetAllUsers(userRepo))
			admin.DELETE("/users/:id", usersHandlers.AdminDeleteUser(userRepo))
			admin.GET("/posts", usersHandlers.GetAllPosts(postRepo))
			admin.DELETE("/posts/:id", usersHandlers.AdminDeletePost(postRepo))
			admin.DELETE("/comments/:id", usersHandlers.AdminDeleteComment(postRepo))
		}

		notifications := api.Group("/notifications")
		{
			notifications.GET("/stream", notificationsHandlers.StreamNotifications(notificationHub, authSvc))
		}
		notificationsAuth := api.Group("/notifications")
		notificationsAuth.Use(authMiddleware.AuthMiddleware(authSvc))
		{
			notificationsAuth.GET("", notificationsHandlers.GetNotifications(notificationRepo))
			notificationsAuth.GET("/unread-count", notificationsHandlers.GetUnreadCount(notificationRepo))
			notificationsAuth.PUT("/:id/read", notificationsHandlers.MarkAsRead(notificationRepo))
			notificationsAuth.PUT("/read-all", notificationsHandlers.MarkAllAsRead(notificationRepo))
			notificationsAuth.DELETE("/:id", notificationsHandlers.DeleteNotification(notificationRepo))
		}
	}

	r.NoRoute(func(c *gin.Context) {
		c.File("./web/index.html")
	})

	log.Println("Server starting on :8080")
	r.Run(":8080")
}