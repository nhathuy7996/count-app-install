package handlers

import (
	"playstore-download-service/internal/appstore"
	"playstore-download-service/internal/playstore"

	"github.com/gin-gonic/gin"
)

// SetupRoutes cấu hình các routes cho API (cả Google Play và App Store)
func SetupRoutes(r *gin.Engine, playstoreClient *playstore.Client, reportsClient *playstore.ReportsClient, appstoreClient *appstore.Client) {
	// Tạo unified handler
	unifiedHandler := NewUnifiedHandler(playstoreClient, reportsClient, appstoreClient)

	// Health check
	r.GET("/health", unifiedHandler.HealthCheck)

	// API routes
	v1 := r.Group("/api/v1")
	{
		// Multi-platform endpoints (unified API)
		// GET /api/v1/android/apps/:appId/stats
		// GET /api/v1/ios/apps/:appId/stats
		platform := v1.Group("/:platform/apps/:appId")
		{
			platform.GET("/stats", unifiedHandler.GetAppStats)
			platform.GET("/installs", unifiedHandler.GetInstallStats)
			platform.GET("/installs/range", unifiedHandler.GetInstallStatsRange)
		}

		// Compare endpoint - lấy stats từ cả 2 platforms
		v1.GET("/apps/compare", unifiedHandler.GetMultiPlatformStats)

		// Legacy endpoints (backward compatibility - chỉ cho Android)
		if playstoreClient != nil {
			appHandler := NewAppHandler(playstoreClient, reportsClient)
			apps := v1.Group("/apps")
			{
				apps.GET("/:packageName/stats", appHandler.GetAppStats)
				apps.GET("/:packageName/installs", appHandler.GetInstallStats)
				apps.GET("/:packageName/installs/range", appHandler.GetInstallStatsRange)
			}
		}
	}
}
