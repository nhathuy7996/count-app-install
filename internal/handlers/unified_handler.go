package handlers

import (
	"net/http"
	"strings"
	"time"

	"playstore-download-service/internal/appstore"
	"playstore-download-service/internal/playstore"

	"github.com/gin-gonic/gin"
)

// Platform types
const (
	PlatformAndroid = "android"
	PlatformIOS     = "ios"
)

// UnifiedHandler xử lý request cho cả Google Play và App Store
type UnifiedHandler struct {
	playstoreClient       *playstore.Client
	playstoreReports      *playstore.ReportsClient
	appstoreClient        *appstore.Client
}

// NewUnifiedHandler tạo unified handler mới
func NewUnifiedHandler(
	playstoreClient *playstore.Client,
	playstoreReports *playstore.ReportsClient,
	appstoreClient *appstore.Client,
) *UnifiedHandler {
	return &UnifiedHandler{
		playstoreClient:  playstoreClient,
		playstoreReports: playstoreReports,
		appstoreClient:   appstoreClient,
	}
}

// GetAppStats lấy thông tin app từ platform được chỉ định
// GET /api/v1/:platform/apps/:appId/stats
// platform: android hoặc ios
// appId: packageName (Android) hoặc bundleId (iOS)
func (h *UnifiedHandler) GetAppStats(c *gin.Context) {
	platform := strings.ToLower(c.Param("platform"))
	appId := c.Param("appId")

	if appId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "app_id không được để trống",
		})
		return
	}

	switch platform {
	case PlatformAndroid:
		if h.playstoreClient == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Google Play Store client chưa được cấu hình",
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
			"success":  true,
			"platform": "android",
			"data":     stats,
		})

	case PlatformIOS:
		if h.appstoreClient == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "App Store client chưa được cấu hình",
			})
			return
		}

		stats, err := h.appstoreClient.GetAppStats(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Không thể lấy thông tin app: " + err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"platform": "ios",
			"data":     stats,
		})

	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Platform không hợp lệ. Sử dụng 'android' hoặc 'ios'",
		})
	}
}

// GetInstallStats lấy thống kê cài đặt theo ngày
// GET /api/v1/:platform/apps/:appId/installs?date=2024-01-15
func (h *UnifiedHandler) GetInstallStats(c *gin.Context) {
	platform := strings.ToLower(c.Param("platform"))
	appId := c.Param("appId")
	dateStr := c.Query("date")

	if appId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "app_id không được để trống",
		})
		return
	}

	// Parse date
	var date time.Time
	var err error
	if dateStr == "" {
		date = time.Now().AddDate(0, 0, -1) // Mặc định là hôm qua
	} else {
		date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Định dạng ngày không hợp lệ. Sử dụng: YYYY-MM-DD",
			})
			return
		}
	}

	switch platform {
	case PlatformAndroid:
		if h.playstoreReports == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Google Play Reports client chưa được cấu hình",
			})
			return
		}

		stats, err := h.playstoreReports.GetInstallStats(c.Request.Context(), appId, date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Không thể lấy thống kê: " + err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"platform": "android",
			"data":     stats,
		})

	case PlatformIOS:
		if h.appstoreClient == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "App Store client chưa được cấu hình",
			})
			return
		}

		stats, err := h.appstoreClient.GetInstallsByDate(c.Request.Context(), date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Không thể lấy thống kê: " + err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"platform": "ios",
			"data":     stats,
		})

	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Platform không hợp lệ. Sử dụng 'android' hoặc 'ios'",
		})
	}
}

// GetInstallStatsRange lấy thống kê theo khoảng thời gian
// GET /api/v1/:platform/apps/:appId/installs/range?start_date=2024-01-01&end_date=2024-01-31
func (h *UnifiedHandler) GetInstallStatsRange(c *gin.Context) {
	platform := strings.ToLower(c.Param("platform"))
	appId := c.Param("appId")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if appId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "app_id không được để trống",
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

	if endDate.Before(startDate) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "end_date phải sau start_date",
		})
		return
	}

	if endDate.Sub(startDate).Hours()/24 > 90 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Khoảng thời gian tối đa là 90 ngày",
		})
		return
	}

	switch platform {
	case PlatformAndroid:
		if h.playstoreReports == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Google Play Reports client chưa được cấu hình",
			})
			return
		}

		stats, err := h.playstoreReports.GetInstallStatsRange(c.Request.Context(), appId, startDate, endDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Không thể lấy thống kê: " + err.Error(),
			})
			return
		}

		// Tính tổng cho Android
		var totalInstalls, totalUninstalls, totalUpgrades int64
		for _, stat := range stats {
			totalInstalls += stat.DailyInstalls
			totalUninstalls += stat.DailyUninstalls
			totalUpgrades += stat.DailyUpgrades
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"platform": "android",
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

	case PlatformIOS:
		if h.appstoreClient == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "App Store client chưa được cấu hình",
			})
			return
		}

		stats, err := h.appstoreClient.GetInstallsRange(c.Request.Context(), startDate, endDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Không thể lấy thống kê: " + err.Error(),
			})
			return
		}

		// Tính tổng cho iOS
		var totalDownloads, totalUpdates int64
		for _, stat := range stats {
			totalDownloads += stat.DailyDownloads
			totalUpdates += stat.DailyUpdates
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"platform": "ios",
			"data": gin.H{
				"stats":           stats,
				"total_downloads": totalDownloads,
				"total_updates":   totalUpdates,
				"period": gin.H{
					"start": startDateStr,
					"end":   endDateStr,
				},
			},
		})

	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Platform không hợp lệ. Sử dụng 'android' hoặc 'ios'",
		})
	}
}

// GetMultiPlatformStats lấy thông tin từ cả 2 platforms cùng lúc
// GET /api/v1/apps/compare?android_id=com.example.app&ios_id=com.example.app
func (h *UnifiedHandler) GetMultiPlatformStats(c *gin.Context) {
	androidId := c.Query("android_id")
	iosId := c.Query("ios_id")

	if androidId == "" && iosId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Cần ít nhất một trong android_id hoặc ios_id",
		})
		return
	}

	result := gin.H{
		"success": true,
		"data":    gin.H{},
	}

	// Lấy data từ Android
	if androidId != "" && h.playstoreClient != nil {
		stats, err := h.playstoreClient.GetAppStats(c.Request.Context())
		if err == nil {
			result["data"].(gin.H)["android"] = stats
		} else {
			result["data"].(gin.H)["android"] = gin.H{
				"error": err.Error(),
			}
		}
	}

	// Lấy data từ iOS
	if iosId != "" && h.appstoreClient != nil {
		stats, err := h.appstoreClient.GetAppStats(c.Request.Context())
		if err == nil {
			result["data"].(gin.H)["ios"] = stats
		} else {
			result["data"].(gin.H)["ios"] = gin.H{
				"error": err.Error(),
			}
		}
	}

	c.JSON(http.StatusOK, result)
}

// HealthCheck kiểm tra trạng thái service và các clients
func (h *UnifiedHandler) HealthCheck(c *gin.Context) {
	status := gin.H{
		"status":  "ok",
		"service": "multi-platform-app-stats-service",
		"time":    time.Now().Format(time.RFC3339),
		"platforms": gin.H{
			"android": h.playstoreClient != nil,
			"ios":     h.appstoreClient != nil,
		},
	}

	c.JSON(http.StatusOK, status)
}
