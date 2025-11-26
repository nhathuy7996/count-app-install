package handlers

import (
	"net/http"
	"time"

	"playstore-download-service/internal/playstore"

	"github.com/gin-gonic/gin"
)

// AppHandler xử lý các request liên quan đến app
type AppHandler struct {
	playstoreClient *playstore.Client
	reportsClient   *playstore.ReportsClient
}

// NewAppHandler tạo handler mới
func NewAppHandler(playstoreClient *playstore.Client, reportsClient *playstore.ReportsClient) *AppHandler {
	return &AppHandler{
		playstoreClient: playstoreClient,
		reportsClient:   reportsClient,
	}
}

// GetAppStats trả về thông tin cơ bản về app
// GET /api/v1/apps/:packageName/stats
func (h *AppHandler) GetAppStats(c *gin.Context) {
	packageName := c.Param("packageName")
	if packageName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "package_name không được để trống",
		})
		return
	}

	stats, err := h.playstoreClient.GetAppStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Không thể lấy thông tin app: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// GetInstallStats trả về thống kê cài đặt cho một ngày
// GET /api/v1/apps/:packageName/installs?date=2024-01-15
func (h *AppHandler) GetInstallStats(c *gin.Context) {
	packageName := c.Param("packageName")
	dateStr := c.Query("date")

	if packageName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "package_name không được để trống",
		})
		return
	}

	// Parse date
	var date time.Time
	var err error
	if dateStr == "" {
		// Mặc định là hôm qua (vì dữ liệu hôm nay chưa có)
		date = time.Now().AddDate(0, 0, -1)
	} else {
		date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Định dạng ngày không hợp lệ. Sử dụng: YYYY-MM-DD",
			})
			return
		}
	}

	if h.reportsClient == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Reports client chưa được cấu hình. Cần setup GCS bucket.",
		})
		return
	}

	stats, err := h.reportsClient.GetInstallStats(c.Request.Context(), packageName, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Không thể lấy thống kê cài đặt: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// GetInstallStatsRange trả về thống kê cài đặt cho một khoảng thời gian
// GET /api/v1/apps/:packageName/installs/range?start_date=2024-01-01&end_date=2024-01-31
func (h *AppHandler) GetInstallStatsRange(c *gin.Context) {
	packageName := c.Param("packageName")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if packageName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "package_name không được để trống",
		})
		return
	}

	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "start_date và end_date không được để trống",
		})
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Định dạng start_date không hợp lệ. Sử dụng: YYYY-MM-DD",
		})
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Định dạng end_date không hợp lệ. Sử dụng: YYYY-MM-DD",
		})
		return
	}

	// Kiểm tra khoảng thời gian hợp lệ
	if endDate.Before(startDate) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "end_date phải sau start_date",
		})
		return
	}

	// Giới hạn khoảng thời gian tối đa 90 ngày
	if endDate.Sub(startDate).Hours()/24 > 90 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Khoảng thời gian tối đa là 90 ngày",
		})
		return
	}

	if h.reportsClient == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Reports client chưa được cấu hình. Cần setup GCS bucket.",
		})
		return
	}

	stats, err := h.reportsClient.GetInstallStatsRange(c.Request.Context(), packageName, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Không thể lấy thống kê cài đặt: " + err.Error(),
		})
		return
	}

	// Tính tổng
	var totalInstalls, totalUninstalls, totalUpgrades int64
	for _, stat := range stats {
		totalInstalls += stat.DailyInstalls
		totalUninstalls += stat.DailyUninstalls
		totalUpgrades += stat.DailyUpgrades
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"stats":            stats,
			"total_installs":   totalInstalls,
			"total_uninstalls": totalUninstalls,
			"total_upgrades":   totalUpgrades,
			"period": gin.H{
				"start": startDateStr,
				"end":   endDateStr,
			},
		},
	})
}

// HealthCheck kiểm tra trạng thái service
// GET /health
func (h *AppHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "playstore-download-service",
		"time":    time.Now().Format(time.RFC3339),
	})
}
