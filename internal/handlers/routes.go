package handlers

import (
	"playstore-download-service/internal/playstore"

	"github.com/gin-gonic/gin"
)

// SetupRoutes cấu hình các routes cho API
func SetupRoutes(r *gin.Engine, playstoreClient *playstore.Client, reportsClient *playstore.ReportsClient) {
	// Tạo handler
	appHandler := NewAppHandler(playstoreClient, reportsClient)

	// Health check
	r.GET("/health", appHandler.HealthCheck)

	// API routes
	v1 := r.Group("/api/v1")
	{
		apps := v1.Group("/apps")
		{
			// Lấy thông tin cơ bản về app
			apps.GET("/:packageName/stats", appHandler.GetAppStats)

			// Lấy thống kê cài đặt cho một ngày
			apps.GET("/:packageName/installs", appHandler.GetInstallStats)

			// Lấy thống kê cài đặt cho một khoảng thời gian
			apps.GET("/:packageName/installs/range", appHandler.GetInstallStatsRange)
		}
	}
}
