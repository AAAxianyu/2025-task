package router

import (
	"ai-chat-system/internal/auth"
	"ai-chat-system/internal/chat"
	"ai-chat-system/internal/config"
	"ai-chat-system/internal/handlers"
	"ai-chat-system/internal/middleware"
	"ai-chat-system/internal/monitor"
	"ai-chat-system/internal/rag"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, rdb *redis.Client, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// CORS配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化服务
	authService := auth.NewAuthService(db, cfg)
	chatService := chat.NewChatService(db, rdb, cfg)
	ragService := rag.NewRAGService(db, rdb, cfg)
	monitorService := monitor.NewMonitorService(db)

	// 初始化处理器
	authHandler := handlers.NewAuthHandler(authService)
	chatHandler := handlers.NewChatHandler(chatService, authService)
	tagHandler := handlers.NewTagHandler(db)
	favoriteHandler := handlers.NewFavoriteHandler(db)
	ragHandler := handlers.NewRAGHandler(ragService)
	teamHandler := handlers.NewTeamHandler(db)
	monitorHandler := handlers.NewMonitorHandler(monitorService)

	// API路由组
	api := r.Group("/api")
	{
		// 认证路由
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// 需要认证的路由
		authenticated := api.Group("")
		authenticated.Use(middleware.AuthMiddleware(authService))
		{
			// 用户相关
			users := authenticated.Group("/users")
			{
				users.GET("/profile", authHandler.GetProfile)
				users.PUT("/profile", authHandler.UpdateProfile)
			}

			// 对话相关
			conversations := authenticated.Group("/conversations")
			{
				conversations.GET("", chatHandler.GetConversations)
				conversations.POST("", chatHandler.CreateConversation)
				conversations.GET("/:id", chatHandler.GetConversation)
				conversations.DELETE("/:id", chatHandler.DeleteConversation)
				conversations.POST("/:id/messages", chatHandler.SendMessage)
				conversations.GET("/:id/messages", chatHandler.GetMessages)
				conversations.POST("/:id/chat", chatHandler.Chat)
				conversations.POST("/:id/chat/stream", chatHandler.ChatStream)
			}

			// 标签相关
			tags := authenticated.Group("/tags")
			{
				tags.GET("", tagHandler.GetTags)
				tags.POST("", tagHandler.CreateTag)
				tags.PUT("/:id", tagHandler.UpdateTag)
				tags.DELETE("/:id", tagHandler.DeleteTag)
				tags.POST("/messages/:id", tagHandler.TagMessage)
				tags.DELETE("/messages/:id/tags/:tagId", tagHandler.UntagMessage)
			}

			// 搜索相关
			search := authenticated.Group("/search")
			{
				search.GET("/messages", tagHandler.SearchMessages)
			}

			// 收藏相关
			favorites := authenticated.Group("/favorites")
			{
				favorites.GET("", favoriteHandler.GetFavorites)
				favorites.POST("/messages/:id", favoriteHandler.AddFavorite)
				favorites.DELETE("/messages/:id", favoriteHandler.RemoveFavorite)
			}

			// 导出相关
			export := authenticated.Group("/export")
			{
				export.GET("/conversations/:id", favoriteHandler.ExportConversation)
			}

			// 知识库相关
			documents := authenticated.Group("/documents")
			{
				documents.GET("", ragHandler.GetDocuments)
				documents.POST("/upload", ragHandler.UploadDocument)
				documents.DELETE("/:id", ragHandler.DeleteDocument)
				documents.GET("/search", ragHandler.SearchDocuments)
			}

			// RAG对话
			rag := authenticated.Group("/rag")
			{
				rag.POST("/conversations/:id/chat", ragHandler.RAGChat)
			}

			// 团队相关
			teams := authenticated.Group("/teams")
			{
				teams.GET("", teamHandler.GetTeams)
				teams.POST("", teamHandler.CreateTeam)
				teams.GET("/:id", teamHandler.GetTeam)
				teams.PUT("/:id", teamHandler.UpdateTeam)
				teams.DELETE("/:id", teamHandler.DeleteTeam)
				teams.GET("/:id/members", teamHandler.GetTeamMembers)
				teams.POST("/:id/invite", teamHandler.InviteMember)
				teams.DELETE("/:id/members/:memberId", teamHandler.RemoveMember)
				teams.POST("/:id/leave", teamHandler.LeaveTeam)
			}

			// 监控相关
			monitor := authenticated.Group("/monitor")
			{
				monitor.GET("/stats", monitorHandler.GetUsageStats)
				monitor.GET("/top-users", monitorHandler.GetTopUsers)
				monitor.GET("/errors", monitorHandler.GetErrorLogs)
				monitor.GET("/health", monitorHandler.GetSystemHealth)
			}
		}
	}

	return r
}
