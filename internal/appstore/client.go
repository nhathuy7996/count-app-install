package appstore

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Client quản lý kết nối với App Store Connect API
type Client struct {
	keyID      string
	issuerID   string
	privateKey interface{}
	bundleID   string
	vendorID   string
}

// AppStats chứa thông tin thống kê của app
type AppStats struct {
	BundleID       string    `json:"bundle_id"`
	Downloads      int64     `json:"downloads"`
	ActiveDevices  int64     `json:"active_devices"`
	Rating         float64   `json:"rating"`
	RatingCount    int       `json:"rating_count"`
	LastUpdated    time.Time `json:"last_updated"`
	CurrentVersion string    `json:"current_version"`
}

// InstallStats chứa thông tin cài đặt theo ngày
type InstallStats struct {
	Date           time.Time `json:"date"`
	DailyDownloads int64     `json:"daily_downloads"`
	DailyUpdates   int64     `json:"daily_updates"`
	TotalDownloads int64     `json:"total_downloads"`
	ActiveDevices  int64     `json:"active_devices"`
}

// NewClient tạo client mới cho App Store Connect API
func NewClient(keyID, issuerID, keyFile, bundleID, vendorID string) (*Client, error) {
	// Đọc private key từ file .p8
	keyData, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, fmt.Errorf("không thể đọc key file: %w", err)
	}

	// Parse PEM block
	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, fmt.Errorf("không thể decode PEM block từ key file")
	}

	// Parse private key
	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("không thể parse private key: %w", err)
	}

	return &Client{
		keyID:      keyID,
		issuerID:   issuerID,
		privateKey: privateKey,
		bundleID:   bundleID,
		vendorID:   vendorID,
	}, nil
}

// generateJWT tạo JWT token để authenticate với App Store Connect API
func (c *Client) generateJWT() (string, error) {
	now := time.Now()

	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": c.issuerID,
		"iat": now.Unix(),
		"exp": now.Add(20 * time.Minute).Unix(), // Token expires in 20 minutes
		"aud": "appstoreconnect-v1",
	})

	// Set Key ID in header
	token.Header["kid"] = c.keyID

	// Sign token with private key
	tokenString, err := token.SignedString(c.privateKey)
	if err != nil {
		return "", fmt.Errorf("không thể sign JWT token: %w", err)
	}

	return tokenString, nil
}

// GetAppStats lấy thông tin thống kê cơ bản của app
func (c *Client) GetAppStats(ctx context.Context) (*AppStats, error) {
	// Generate JWT token
	token, err := c.generateJWT()
	if err != nil {
		return nil, err
	}

	// TODO: Implement API call to App Store Connect
	// Hiện tại trả về mock data để demo
	_ = token // Sử dụng token khi implement thực tế

	stats := &AppStats{
		BundleID:       c.bundleID,
		Downloads:      0, // App Store Connect API không cung cấp trực tiếp
		ActiveDevices:  0,
		Rating:         0.0,
		RatingCount:    0,
		LastUpdated:    time.Now(),
		CurrentVersion: "1.0.0",
	}

	return stats, nil
}

// GetInstallsByDate lấy thống kê cài đặt theo ngày cụ thể
func (c *Client) GetInstallsByDate(ctx context.Context, date time.Time) (*InstallStats, error) {
	// Generate JWT token
	token, err := c.generateJWT()
	if err != nil {
		return nil, err
	}

	// TODO: Implement API call để lấy Sales Reports từ App Store Connect
	// Sales Reports API: https://developer.apple.com/documentation/appstoreconnectapi/download_sales_and_trends_reports
	_ = token

	stats := &InstallStats{
		Date:           date,
		DailyDownloads: 0,
		DailyUpdates:   0,
		TotalDownloads: 0,
		ActiveDevices:  0,
	}

	return stats, nil
}

// GetInstallsRange lấy thống kê cài đặt theo khoảng thời gian
func (c *Client) GetInstallsRange(ctx context.Context, startDate, endDate time.Time) ([]*InstallStats, error) {
	// Generate JWT token
	token, err := c.generateJWT()
	if err != nil {
		return nil, err
	}

	// TODO: Implement API call để lấy Sales Reports cho nhiều ngày
	_ = token

	var stats []*InstallStats

	// Loop qua các ngày trong khoảng
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		stat := &InstallStats{
			Date:           d,
			DailyDownloads: 0,
			DailyUpdates:   0,
			TotalDownloads: 0,
			ActiveDevices:  0,
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// GetSalesReport lấy sales report từ App Store Connect
// Report type: SALES (downloads), SUBSCRIPTION, etc.
// Frequency: DAILY, WEEKLY, MONTHLY, YEARLY
func (c *Client) GetSalesReport(ctx context.Context, reportType, frequency string, date time.Time) ([]byte, error) {
	token, err := c.generateJWT()
	if err != nil {
		return nil, err
	}

	// TODO: Implement API call to download sales report
	// API endpoint: https://api.appstoreconnect.apple.com/v1/salesReports
	// Parameters:
	// - filter[frequency]: DAILY, WEEKLY, MONTHLY, YEARLY
	// - filter[reportDate]: YYYY-MM-DD
	// - filter[reportSubType]: SUMMARY, DETAILED
	// - filter[reportType]: SALES, SUBSCRIPTION, etc.
	// - filter[vendorNumber]: Your vendor ID

	_ = token
	_ = reportType
	_ = frequency

	return nil, fmt.Errorf("chưa implement GetSalesReport")
}
