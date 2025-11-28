package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"playstore-download-service/internal/appstore"
	"playstore-download-service/internal/config"
	"playstore-download-service/internal/handlers"
	"playstore-download-service/internal/playstore"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Không thể load config: %v", err)
	}

	// Validate config
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Config không hợp lệ: %v", err)
	}

	// Tạo context
	ctx := context.Background()

	// Khởi tạo Play Store client (nếu được cấu hình)
	var playstoreClient *playstore.Client
	var reportsClient *playstore.ReportsClient
	if cfg.Google.CredentialsFile != "" && cfg.Google.PackageName != "" {
		var err error
		playstoreClient, err = playstore.NewClient(ctx, cfg.Google.CredentialsFile, cfg.Google.PackageName)
		if err != nil {
			log.Printf("⚠️  Không thể tạo Play Store client: %v", err)
		} else {
			log.Println("✅ Google Play Store client đã sẵn sàng")
		}

		// Khởi tạo Reports client (nếu có cấu hình GCS bucket)
		// Uncomment dòng dưới khi đã có GCS bucket
		// reportsClient, err = playstore.NewReportsClient(ctx, cfg.Google.CredentialsFile, "your-gcs-bucket-name")
		// if err != nil {
		// 	log.Printf("⚠️  Không thể tạo Reports client: %v", err)
		// }
	} else {
		log.Println("ℹ️  Google Play Store client không được cấu hình")
	}

	// Khởi tạo App Store client (nếu được cấu hình)
	var appstoreClient *appstore.Client
	if cfg.Apple.KeyID != "" && cfg.Apple.IssuerID != "" && cfg.Apple.KeyFile != "" && cfg.Apple.BundleID != "" {
		var err error
		appstoreClient, err = appstore.NewClient(
			cfg.Apple.KeyID,
			cfg.Apple.IssuerID,
			cfg.Apple.KeyFile,
			cfg.Apple.BundleID,
			cfg.Apple.VendorID,
		)
		if err != nil {
			log.Printf("⚠️  Không thể tạo App Store client: %v", err)
		} else {
			log.Println("✅ Apple App Store client đã sẵn sàng")
		}
	} else {
		log.Println("ℹ️  Apple App Store client không được cấu hình")
	}

	// Kiểm tra ít nhất một platform được cấu hình
	if playstoreClient == nil && appstoreClient == nil {
		log.Fatal("❌ Phải cấu hình ít nhất một platform (Google Play hoặc App Store)")
	}

	// Setup Gin
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// CORS middleware (tùy chỉnh theo nhu cầu)
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Setup routes
	handlers.SetupRoutes(router, playstoreClient, reportsClient, appstoreClient)

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("🚀 Server đang chạy tại http://%s", addr)
	
	if playstoreClient != nil {
		log.Printf("📱 Android Package: %s", cfg.Google.PackageName)
	}
	if appstoreClient != nil {
		log.Printf("🍎 iOS Bundle ID: %s", cfg.Apple.BundleID)
	}
	
	log.Println("📊 Endpoints:")
	log.Println("   GET  /health")
	log.Println("   GET  /api/v1/android/apps/:appId/stats")
	log.Println("   GET  /api/v1/android/apps/:appId/installs?date=YYYY-MM-DD")
	log.Println("   GET  /api/v1/android/apps/:appId/installs/range?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD")
	log.Println("   GET  /api/v1/ios/apps/:appId/stats")
	log.Println("   GET  /api/v1/ios/apps/:appId/installs?date=YYYY-MM-DD")
	log.Println("   GET  /api/v1/ios/apps/:appId/installs/range?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD")
	log.Println("   GET  /api/v1/apps/compare?android_id=xxx&ios_id=xxx")

	// Graceful shutdown
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	// Start server trong goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Lỗi khi start server: %v", err)
		}
	}()

	// Chờ signal để shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Đang shutdown server...")

	// Timeout cho việc shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown lỗi: %v", err)
	}

	// Đóng reports client nếu có
	if reportsClient != nil {
		reportsClient.Close()
	}

	log.Println("✅ Server đã shutdown")
}
