package playstore

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"cloud.google.com/go/storage"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
)

// ReportsClient quản lý việc lấy reports từ Google Cloud Storage
type ReportsClient struct {
	storageClient *storage.Client
	bucketName    string
}

// InstallStats chứa thông tin về lượt cài đặt
type InstallStats struct {
	Date              time.Time `json:"date"`
	DailyInstalls     int64     `json:"daily_installs"`
	DailyUninstalls   int64     `json:"daily_uninstalls"`
	DailyUpgrades     int64     `json:"daily_upgrades"`
	TotalInstalls     int64     `json:"total_installs"`
	CurrentInstalls   int64     `json:"current_installs"`
}

// NewReportsClient tạo client để đọc reports từ GCS
func NewReportsClient(ctx context.Context, credentialsFile, bucketName string) (*ReportsClient, error) {
	// Đọc credentials
	data, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("không thể đọc credentials: %w", err)
	}

	creds, err := google.CredentialsFromJSON(ctx, data, storage.ScopeReadOnly)
	if err != nil {
		return nil, fmt.Errorf("không thể tạo credentials: %w", err)
	}

	// Tạo storage client
	client, err := storage.NewClient(ctx, option.WithCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("không thể tạo storage client: %w", err)
	}

	return &ReportsClient{
		storageClient: client,
		bucketName:    bucketName,
	}, nil
}

// GetInstallStats lấy thống kê cài đặt cho một ngày cụ thể
func (r *ReportsClient) GetInstallStats(ctx context.Context, packageName string, date time.Time) (*InstallStats, error) {
	// Format: installs_com.example.app_YYYYMM/installs_com.example.app_YYYYMMDD_overview.csv
	fileName := fmt.Sprintf("installs_%s_%s/installs_%s_%s_overview.csv",
		packageName,
		date.Format("200601"),
		packageName,
		date.Format("20060102"),
	)

	// Đọc file từ GCS
	reader, err := r.readFile(ctx, fileName)
	if err != nil {
		return nil, fmt.Errorf("không thể đọc file report: %w", err)
	}
	defer reader.Close()

	// Parse CSV
	csvReader := csv.NewReader(reader)
	
	// Bỏ qua header
	_, err = csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("không thể đọc header: %w", err)
	}

	// Đọc dữ liệu
	record, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("không thể đọc dữ liệu: %w", err)
	}

	// Parse các cột
	// Format CSV: Date,Package Name,Daily Device Installs,Daily Device Uninstalls,Daily Device Upgrades,Total User Installs,Current Device Installs
	stats := &InstallStats{
		Date: date,
	}

	if len(record) >= 7 {
		stats.DailyInstalls, _ = strconv.ParseInt(record[2], 10, 64)
		stats.DailyUninstalls, _ = strconv.ParseInt(record[3], 10, 64)
		stats.DailyUpgrades, _ = strconv.ParseInt(record[4], 10, 64)
		stats.TotalInstalls, _ = strconv.ParseInt(record[5], 10, 64)
		stats.CurrentInstalls, _ = strconv.ParseInt(record[6], 10, 64)
	}

	return stats, nil
}

// GetInstallStatsRange lấy thống kê cho một khoảng thời gian
func (r *ReportsClient) GetInstallStatsRange(ctx context.Context, packageName string, startDate, endDate time.Time) ([]*InstallStats, error) {
	var allStats []*InstallStats

	// Lặp qua từng ngày
	currentDate := startDate
	for !currentDate.After(endDate) {
		stats, err := r.GetInstallStats(ctx, packageName, currentDate)
		if err != nil {
			// Log error nhưng tiếp tục với ngày tiếp theo
			fmt.Printf("Cảnh báo: không thể lấy stats cho ngày %s: %v\n", currentDate.Format("2006-01-02"), err)
		} else {
			allStats = append(allStats, stats)
		}

		currentDate = currentDate.AddDate(0, 0, 1)
	}

	return allStats, nil
}

// readFile đọc file từ GCS bucket
func (r *ReportsClient) readFile(ctx context.Context, fileName string) (io.ReadCloser, error) {
	bucket := r.storageClient.Bucket(r.bucketName)
	obj := bucket.Object(fileName)
	
	reader, err := obj.NewReader(ctx)
	if err != nil {
		return nil, err
	}

	return reader, nil
}

// Close đóng storage client
func (r *ReportsClient) Close() error {
	if r.storageClient != nil {
		return r.storageClient.Close()
	}
	return nil
}
