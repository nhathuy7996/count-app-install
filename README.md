# Play Store Download Service

Microservice bằng Golang để lấy thông tin lượt download và cài đặt của app từ Google Play Store.

## Tính năng

- ✅ Lấy thông tin cơ bản về app
- ✅ Lấy thống kê cài đặt theo ngày
- ✅ Lấy thống kê cài đặt theo khoảng thời gian
- ✅ RESTful API
- ✅ Graceful shutdown
- ✅ CORS support

## Yêu cầu

- Go 1.21 trở lên
- Tài khoản Google Play Developer
- Google Cloud Service Account với quyền truy cập Play Developer API

## Cài đặt

### 1. Clone repository

```bash
cd /Volumes/VAD/SERVER/appInstall
```

### 2. Cài đặt dependencies

```bash
go mod download
go mod tidy
```

### 3. Setup Google Play Developer API

#### Bước 1: Tạo Service Account

1. Truy cập [Google Cloud Console](https://console.cloud.google.com/)
2. Tạo hoặc chọn project
3. Enable **Google Play Android Developer API**
4. Tạo Service Account:
   - IAM & Admin → Service Accounts → Create Service Account
   - Đặt tên và mô tả
   - Bỏ qua phần Grant access (không cần role)
   - Click Done

#### Bước 2: Tạo Key cho Service Account

1. Click vào Service Account vừa tạo
2. Tab Keys → Add Key → Create New Key
3. Chọn JSON → Create
4. Lưu file JSON vào thư mục project với tên `credentials.json`

#### Bước 3: Cấp quyền trong Play Console

1. Truy cập [Google Play Console](https://play.google.com/console/)
2. Users and Permissions → Invite new users
3. Paste email của Service Account (có dạng xxx@xxx.iam.gserviceaccount.com)
4. Cấp quyền:
   - **View app information**: Bắt buộc
   - **View financial data**: Để xem thống kê download

#### Bước 4 (Tùy chọn): Setup Google Cloud Storage cho Reports

Để lấy số liệu chi tiết về download/install, bạn cần setup GCS:

1. Play Console → Settings → API access
2. Chọn "Link a Google Cloud Project"
3. Link với Cloud project của bạn
4. Enable "Statistics Reports" và chọn GCS bucket
5. Update config với bucket name

### 4. Cấu hình

Copy file cấu hình mẫu:

```bash
cp config.example.yaml config.yaml
```

Sửa file `config.yaml`:

```yaml
server:
  port: 8080
  host: "0.0.0.0"

google:
  credentials_file: "./credentials.json"
  package_name: "com.yourcompany.yourapp"  # Thay bằng package name thực của bạn
```

## Chạy service

### Development mode

```bash
go run cmd/server/main.go
```

### Production build

```bash
# Build binary
go build -o playstore-service cmd/server/main.go

# Chạy
./playstore-service
```

### Sử dụng Docker (tùy chọn)

```bash
# Build image
docker build -t playstore-service .

# Run container
docker run -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/credentials.json:/app/credentials.json \
  playstore-service
```

## API Endpoints

### Health Check

```bash
GET /health
```

Response:
```json
{
  "status": "ok",
  "service": "playstore-download-service",
  "time": "2024-01-15T10:30:00Z"
}
```

### Lấy thông tin app

```bash
GET /api/v1/apps/:packageName/stats
```

Example:
```bash
curl http://localhost:8080/api/v1/apps/com.example.app/stats
```

Response:
```json
{
  "success": true,
  "data": {
    "package_name": "com.example.app",
    "downloads": 0,
    "active_installs": "10,000+",
    "rating": 4.5,
    "rating_count": 1234,
    "last_updated": "2024-01-15T10:30:00Z",
    "current_version": "123"
  }
}
```

### Lấy thống kê cài đặt theo ngày

```bash
GET /api/v1/apps/:packageName/installs?date=YYYY-MM-DD
```

Example:
```bash
curl "http://localhost:8080/api/v1/apps/com.example.app/installs?date=2024-01-15"
```

Response:
```json
{
  "success": true,
  "data": {
    "date": "2024-01-15T00:00:00Z",
    "daily_installs": 1500,
    "daily_uninstalls": 200,
    "daily_upgrades": 800,
    "total_installs": 50000,
    "current_installs": 45000
  }
}
```

### Lấy thống kê theo khoảng thời gian

```bash
GET /api/v1/apps/:packageName/installs/range?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
```

Example:
```bash
curl "http://localhost:8080/api/v1/apps/com.example.app/installs/range?start_date=2024-01-01&end_date=2024-01-31"
```

Response:
```json
{
  "success": true,
  "data": {
    "stats": [
      {
        "date": "2024-01-01T00:00:00Z",
        "daily_installs": 1200,
        "daily_uninstalls": 150,
        "daily_upgrades": 600,
        "total_installs": 48000,
        "current_installs": 44500
      }
    ],
    "total_installs": 35000,
    "total_uninstalls": 4500,
    "total_upgrades": 18000,
    "period": {
      "start": "2024-01-01",
      "end": "2024-01-31"
    }
  }
}
```

## Lưu ý quan trọng

### Về dữ liệu download

Google Play **không cung cấp API công khai** để lấy số lượng download chính xác. Có 2 cách để lấy dữ liệu:

1. **Play Developer API**: Chỉ cung cấp thông tin cơ bản (version, rating, etc.)
2. **Statistics Reports từ GCS**: Cung cấp số liệu chi tiết về install/uninstall theo ngày
   - Cần setup GCS bucket từ Play Console
   - Dữ liệu có độ trễ 24-48 giờ
   - Format CSV cần parse

### Giới hạn API

- Rate limit: 200 requests/minute
- Dữ liệu thống kê có độ trễ 1-2 ngày
- Khoảng thời gian query tối đa: 90 ngày

## Troubleshooting

### Lỗi "credentials không hợp lệ"

- Kiểm tra file `credentials.json` có đúng không
- Đảm bảo Service Account đã được cấp quyền trong Play Console
- Kiểm tra API đã được enable trong Cloud Console

### Lỗi "không thể lấy dữ liệu"

- Đảm bảo package name chính xác
- Service Account cần có quyền "View app information"
- Nếu cần số liệu download, cần setup GCS bucket

### Lỗi "file report không tồn tại"

- Dữ liệu thống kê có độ trễ 24-48 giờ
- Đảm bảo đã enable Statistics Reports trong Play Console
- Kiểm tra GCS bucket name đúng

## Cấu trúc project

```
.
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration
│   ├── handlers/
│   │   ├── app_handler.go       # API handlers
│   │   └── routes.go            # Routes setup
│   └── playstore/
│       ├── client.go            # Play Store API client
│       └── reports.go           # Reports từ GCS
├── config.example.yaml          # Config mẫu
├── go.mod
├── go.sum
└── README.md
```

## Development

### Chạy tests

```bash
go test ./...
```

### Format code

```bash
go fmt ./...
```

### Lint

```bash
golangci-lint run
```

## License

MIT

## Liên hệ

Nếu có vấn đề gì, hãy tạo issue trên repository.
