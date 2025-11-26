package playstore

import (
	"context"
	"fmt"
	"os"
	"time"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/androidpublisher/v3"
	"google.golang.org/api/option"
)

// Client quản lý kết nối với Google Play Developer API
type Client struct {
	service     *androidpublisher.Service
	packageName string
}

// AppStats chứa thông tin thống kê về app
type AppStats struct {
	PackageName    string    `json:"package_name"`
	Downloads      int64     `json:"downloads"`
	ActiveInstalls string    `json:"active_installs"`
	Rating         float64   `json:"rating"`
	RatingCount    int64     `json:"rating_count"`
	LastUpdated    time.Time `json:"last_updated"`
	CurrentVersion string    `json:"current_version"`
}

// NewClient tạo client mới để kết nối với Google Play API
func NewClient(ctx context.Context, credentialsFile string, packageName string) (*Client, error) {
	// Đọc credentials từ file
	data, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("không thể đọc file credentials: %w", err)
	}

	creds, err := google.CredentialsFromJSON(
		ctx,
		data,
		androidpublisher.AndroidpublisherScope,
	)
	if err != nil {
		return nil, fmt.Errorf("không thể tạo credentials: %w", err)
	}

	// Tạo service
	service, err := androidpublisher.NewService(ctx, option.WithCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("không thể tạo Android Publisher service: %w", err)
	}

	return &Client{
		service:     service,
		packageName: packageName,
	}, nil
}

// GetAppStats lấy thông tin thống kê của app
func (c *Client) GetAppStats(ctx context.Context) (*AppStats, error) {
	// Lấy thông tin từ Play Console API
	// Lưu ý: Google Play không cung cấp trực tiếp số liệu download chính xác
	// qua API công khai. Bạn cần sử dụng Google Play Console Reporting API

	// Lấy thông tin app cơ bản
	appEdit, err := c.service.Edits.Insert(c.packageName, nil).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("không thể tạo edit: %w", err)
	}

	// Lấy thông tin track (production)
	tracks, err := c.service.Edits.Tracks.List(c.packageName, appEdit.Id).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("không thể lấy tracks: %w", err)
	}

	stats := &AppStats{
		PackageName: c.packageName,
		LastUpdated: time.Now(),
	}

	// Lấy version hiện tại từ production track
	for _, track := range tracks.Tracks {
		if track.Track == "production" && len(track.Releases) > 0 {
			release := track.Releases[0]
			if len(release.VersionCodes) > 0 {
				stats.CurrentVersion = fmt.Sprintf("%d", release.VersionCodes[0])
			}
		}
	}

	// Cleanup edit
	err = c.service.Edits.Delete(c.packageName, appEdit.Id).Context(ctx).Do()
	if err != nil {
		// Log error nhưng không return lỗi
		fmt.Printf("Cảnh báo: không thể xóa edit: %v\n", err)
	}

	return stats, nil
}

// GetDownloadStats lấy thống kê download từ Reports API
// Lưu ý: Để lấy số liệu chính xác, bạn cần sử dụng Google Play Console Reports API
// hoặc Google Cloud Storage bucket được setup từ Play Console
func (c *Client) GetDownloadStats(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	// Đây là placeholder. Trong thực tế, bạn cần:
	// 1. Setup Google Cloud Storage bucket từ Play Console
	// 2. Sử dụng Cloud Storage API để đọc report files
	// 3. Parse CSV files để lấy số liệu

	// Hoặc sử dụng Google Play Console Reporting API nếu có quyền truy cập

	return 0, fmt.Errorf("chức năng này cần được implement với Reports API hoặc Cloud Storage")
}

// GetInStoreStats lấy thông tin công khai từ Play Store
// Đây là thông tin mà người dùng bình thường có thể thấy
func (c *Client) GetInStoreStats(ctx context.Context) (*AppStats, error) {
	// Lưu ý: Google không cung cấp API công khai để lấy thông tin này
	// Bạn có thể cần scrape từ Play Store web hoặc sử dụng third-party services

	stats := &AppStats{
		PackageName: c.packageName,
		LastUpdated: time.Now(),
	}

	return stats, nil
}
