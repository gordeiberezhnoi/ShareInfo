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

	//_ "shareinfo/api" 
)

// @title           ShareInfo API
// @version         1.0
// @description     API для веб-приложения ShareInfo - создание постов с токен-доступом
// @description     Поддерживает создание публичных и приватных постов, комментарии, папки и уведомления

// @contact.name   API Support
// @contact.email  support@shareinfo.ru

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      shareinfo.ru
// @BasePath  /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer {token}

// @securityDefinitions.apikey AccessToken
// @in header
// @name X-Access-Token
// @description Токен доступа для гостевых постов и комментариев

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

	notificationHub := notificationsHub.NewNotificationHub()
	go notificationHub.Run() 

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://shareinfo.ru",  "https://shareinfo.ru", "http://localhost:3000", "http://localhost:5173"}, // Только разрешенные домены
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Access-Token"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Use(func(c *gin.Context) {
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://shareinfo.ru https://shareinfo.ru; font-src 'self'; connect-src 'self' https://shareinfo.ru https://shareinfo.ru; frame-ancestors 'self'; form-action 'self';")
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


	go startPostArchiver(postRepo)
	go startNotificationChecker(notificationRepo, notificationHub)

	log.Println("Server starting on :8080")
	r.Run(":8080")
}

func startPostArchiver(postRepo *postsRepository.PostRepository) {
	log.Println("[PostArchiver] Started")

	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		count, err := postRepo.ArchiveExpiredPosts()
		if err != nil {
			log.Printf("[PostArchiver] Error: %v", err)
		} else if count > 0 {
			log.Printf("[PostArchiver] Archived %d posts", count)
		}
	}
}

func startNotificationChecker(notificationRepo *notificationsRepository.NotificationRepository, notificationHub *notificationsHub.NotificationHub) {
	log.Println("NotificationChecker запущен")

	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	checkExpiringPosts(notificationRepo, notificationHub)

	for range ticker.C {
		checkExpiringPosts(notificationRepo, notificationHub)
	}
}

func checkExpiringPosts(notificationRepo *notificationsRepository.NotificationRepository, notificationHub *notificationsHub.NotificationHub) {
	posts, err := notificationRepo.GetPostsExpiringIn(1 * time.Hour)
	if err != nil {
		log.Printf("[NotificationChecker] Ошибка получения истекающих постов: %v", err)
		return
	}

	log.Printf("[NotificationChecker] Найдено %d постов, которые скоро истекут", len(posts))

	for _, post := range posts {
		log.Printf("[NotificationChecker] Обработка поста %d (user %d): %s, срок жизни %s",
			post.ID, post.UserID, post.Title, post.ExpiresAt.Format("2006-01-02 15:04:05"))

		if err := notificationRepo.CreatePostExpiringNotification(post.UserID, post.ID, post.Title, post.ExpiresAt); err != nil {
			log.Printf("[NotificationChecker] Ошибка создания уведомления для поста %d: %v", post.ID, err)
		} else {
			log.Printf("[NotificationChecker] Создано уведомления для поста %d (user %d)", post.ID, post.UserID)

			notificationHub.Broadcast(post.UserID, map[string]interface{}{
				"type":    "post_expiring",
				"message": "Ваш пост \"" + post.Title + "\" скоро будет архивирован",
				"post_id": post.ID,
			})
		}
	}

	if len(posts) > 0 {
		log.Printf("[NotificationChecker] Обработано %d истекающих постов", len(posts))
	}
	count, err := notificationRepo.CleanupOldNotifications()
	if err != nil {
		log.Printf("[NotificationChecker] Ошибка очистки старых уведомлений: %v", err)
	} else if count > 0 {
		log.Printf("[NotificationChecker] Очищено %d старых уведомлений", count)
	}
}
