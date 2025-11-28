# Multi-Platform App Stats Service

Microservice bằng Golang để lấy thông tin lượt download và cài đặt của app từ **Google Play Store** và **Apple App Store**.

## Tính năng

- ✅ Hỗ trợ **Google Play Store** và **Apple App Store**
- ✅ Lấy thông tin cơ bản về app (cả 2 platforms)
- ✅ Lấy thống kê cài đặt theo ngày
- ✅ Lấy thống kê cài đặt theo khoảng thời gian
- ✅ So sánh stats giữa Android và iOS
- ✅ RESTful API với unified endpoints
- ✅ Graceful shutdown
- ✅ CORS support
- ✅ Hỗ trợ cấu hình linh hoạt (có thể chỉ dùng 1 platform)

## Yêu cầu

- Go 1.21 trở lên
- **Cho Google Play Store** (tùy chọn):
  - Tài khoản Google Play Developer
  - Google Cloud Service Account với quyền truy cập Play Developer API
- **Cho Apple App Store** (tùy chọn):
  - Tài khoản Apple Developer ($99/năm)
  - App Store Connect API Key (.p8 file)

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

### 3a. Setup Google Play Developer API (Tùy chọn)

Bỏ qua phần này nếu chỉ sử dụng App Store.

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

### 3b. Setup Apple App Store Connect API (Tùy chọn)

Bỏ qua phần này nếu chỉ sử dụng Google Play Store.

#### Bước 1: Tạo App Store Connect API Key

1. Đăng nhập vào [App Store Connect](https://appstoreconnect.apple.com/)
2. Vào **Users and Access** → **Keys** (tab Integration)
3. Click nút **+** để tạo key mới
4. Nhập **Key Name** (ví dụ: "API Access Key")
5. Chọn **Access**: Developer hoặc Admin
6. Click **Generate**
7. **Download** file `.p8` (chỉ download được 1 lần, lưu cẩn thận!)
8. Lưu lại:
   - **Key ID**: Chuỗi 10 ký tự (ví dụ: ABC123DEFG)
   - **Issuer ID**: UUID ở đầu trang (ví dụ: 12345678-1234-1234-1234-123456789012)

#### Bước 2: Lưu Private Key

1. Đặt file `.p8` đã download vào thư mục project
2. Ví dụ: `AuthKey_ABC123DEFG.p8`

#### Bước 3: Lấy Bundle ID và Vendor ID

1. **Bundle ID**: Vào App Store Connect → Your Apps → chọn app → App Information → Bundle ID
2. **Vendor ID** (cho sales reports):
   - App Store Connect → Agreements, Tax, and Banking → Paid Apps Agreement
   - Hoặc vào Sales and Trends → Reports → xem trong URL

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

# Cấu hình Google Play Store (bỏ trống nếu không dùng)
google:
  credentials_file: "./credentials.json"
  package_name: "com.yourcompany.yourapp"

# Cấu hình Apple App Store (bỏ trống nếu không dùng)
apple:
  key_id: "ABC123DEFG"
  issuer_id: "12345678-1234-1234-1234-123456789012"
  key_file: "./AuthKey_ABC123DEFG.p8"
  bundle_id: "com.yourcompany.yourapp"
  vendor_id: "87654321"  # Optional
```

**Lưu ý**: Bạn có thể cấu hình chỉ 1 platform hoặc cả 2 platforms.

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
  "service": "multi-platform-app-stats-service",
  "time": "2024-01-15T10:30:00Z",
  "platforms": {
    "android": true,
    "ios": true
  }
}
```

### Unified API Endpoints (Recommended)

#### 1. Lấy thông tin app theo platform

```bash
GET /api/v1/:platform/apps/:appId/stats
```

**Parameters:**
- `platform`: `android` hoặc `ios`
- `appId`: Package name (Android) hoặc Bundle ID (iOS)

**Example - Android:**
```bash
curl http://localhost:8080/api/v1/android/apps/com.example.app/stats
```

**Example - iOS:**
```bash
curl http://localhost:8080/api/v1/ios/apps/com.example.app/stats
```

**Response - Android:**
```json
{
  "success": true,
  "platform": "android",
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

**Response - iOS:**
```json
{
  "success": true,
  "platform": "ios",
  "data": {
    "bundle_id": "com.example.app",
    "downloads": 0,
    "active_devices": 5000,
    "rating": 4.5,
    "rating_count": 1234,
    "last_updated": "2024-01-15T10:30:00Z",
    "current_version": "1.0.0"
  }
}
```

#### 2. Lấy thống kê cài đặt theo ngày

```bash
GET /api/v1/:platform/apps/:appId/installs?date=YYYY-MM-DD
```

**Example - Android:**
```bash
curl "http://localhost:8080/api/v1/android/apps/com.example.app/installs?date=2024-01-15"
```

**Example - iOS:**
```bash
curl "http://localhost:8080/api/v1/ios/apps/com.example.app/installs?date=2024-01-15"
```

**Response:**
```json
{
  "success": true,
  "platform": "android",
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

#### 3. Lấy thống kê theo khoảng thời gian

```bash
GET /api/v1/:platform/apps/:appId/installs/range?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
```

**Example - Android:**
```bash
curl "http://localhost:8080/api/v1/android/apps/com.example.app/installs/range?start_date=2024-01-01&end_date=2024-01-31"
```

**Example - iOS:**
```bash
curl "http://localhost:8080/api/v1/ios/apps/com.example.app/installs/range?start_date=2024-01-01&end_date=2024-01-31"
```

**Response - Android:**
```json
{
  "success": true,
  "platform": "android",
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

**Response - iOS:**
```json
{
  "success": true,
  "platform": "ios",
  "data": {
    "stats": [
      {
        "date": "2024-01-01T00:00:00Z",
        "daily_downloads": 1200,
        "daily_updates": 600,
        "total_downloads": 48000,
        "active_devices": 44500
      }
    ],
    "total_downloads": 35000,
    "total_updates": 18000,
    "period": {
      "start": "2024-01-01",
      "end": "2024-01-31"
    }
  }
}
```

#### 4. So sánh stats giữa Android và iOS

```bash
GET /api/v1/apps/compare?android_id=com.example.app&ios_id=com.example.app
```

**Example:**
```bash
curl "http://localhost:8080/api/v1/apps/compare?android_id=com.example.android&ios_id=com.example.ios"
```

**Response:**
```json
{
  "success": true,
  "data": {
    "android": {
      "package_name": "com.example.android",
      "downloads": 0,
      "rating": 4.5
    },
    "ios": {
      "bundle_id": "com.example.ios",
      "downloads": 0,
      "rating": 4.7
    }
  }
}
```

### Legacy Endpoints (Backward Compatibility)

Các endpoint cũ vẫn hoạt động cho Android:

```bash
GET /api/v1/apps/:packageName/stats
GET /api/v1/apps/:packageName/installs?date=YYYY-MM-DD
GET /api/v1/apps/:packageName/installs/range?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
```

## Lưu ý quan trọng

### Về dữ liệu download

**Cả Google Play và App Store đều KHÔNG cung cấp số lượng download chính xác qua API công khai.**

#### Google Play Store:
1. **Play Developer API**: Chỉ cung cấp thông tin cơ bản (version, rating, etc.)
2. **Statistics Reports từ GCS**: Cung cấp số liệu chi tiết về install/uninstall theo ngày
   - Cần setup GCS bucket từ Play Console
   - Dữ liệu có độ trễ 24-48 giờ
   - Format CSV cần parse
   - **Phải tự tính tổng** từ daily reports

#### Apple App Store:
1. **App Store Connect API**: Truy cập Sales Reports và Analytics
2. **Sales Reports**: Cung cấp số liệu download theo ngày/tuần/tháng
   - Dữ liệu có độ trễ 24-48 giờ
   - Format TSV/CSV cần parse
   - **Phải tự tính tổng** từ daily reports
3. **Analytics API**: Active devices, sessions, page views

### Giới hạn API

#### Google Play:
- Rate limit: 200 requests/minute
- Dữ liệu thống kê có độ trễ 1-2 ngày
- Khoảng thời gian query tối đa: 90 ngày

#### App Store:
- Rate limit: Tùy thuộc vào API endpoint
- Dữ liệu thống kê có độ trễ 1-2 ngày
- Historical data: Unlimited (không giới hạn như Google Play)

## Troubleshooting

### Google Play Store

#### Lỗi "credentials không hợp lệ"
- Kiểm tra file `credentials.json` có đúng không
- Đảm bảo Service Account đã được cấp quyền trong Play Console
- Kiểm tra API đã được enable trong Cloud Console

#### Lỗi "không thể lấy dữ liệu"
- Đảm bảo package name chính xác
- Service Account cần có quyền "View app information"
- Nếu cần số liệu download, cần setup GCS bucket

#### Lỗi "file report không tồn tại"
- Dữ liệu thống kê có độ trễ 24-48 giờ
- Đảm bảo đã enable Statistics Reports trong Play Console
- Kiểm tra GCS bucket name đúng

### Apple App Store

#### Lỗi "không thể parse private key"
- Đảm bảo file `.p8` đúng format và không bị corrupt
- File phải là PKCS8 format
- Kiểm tra đường dẫn tới file `.p8` trong config

#### Lỗi "JWT authentication failed"
- Kiểm tra Key ID và Issuer ID chính xác
- Đảm bảo API Key chưa bị revoked trong App Store Connect
- Kiểm tra API Key có đủ quyền truy cập

#### Lỗi "không thể lấy sales report"
- Vendor ID phải chính xác
- Dữ liệu có độ trễ 24-48 giờ
- Kiểm tra app đã có sales data

### Common Issues

#### Service không start được
- Kiểm tra ít nhất 1 platform được cấu hình đúng
- Kiểm tra port không bị conflict
- Xem logs để biết chi tiết lỗi

## Cấu trúc project

```
.
├── cmd/
│   └── server/
│       └── main.go                  # Entry point
├── internal/
│   ├── config/
│   │   └── config.go                # Configuration (multi-platform)
│   ├── handlers/
│   │   ├── app_handler.go           # Android handlers (legacy)
│   │   ├── unified_handler.go       # Unified handlers (cả 2 platforms)
│   │   └── routes.go                # Routes setup
│   ├── playstore/
│   │   ├── client.go                # Google Play Store API client
│   │   └── reports.go               # Reports từ GCS
│   └── appstore/
│       └── client.go                # Apple App Store API client
├── config.example.yaml              # Config mẫu
├── credentials.json                 # Google Service Account (gitignore)
├── AuthKey_*.p8                     # Apple API Key (gitignore)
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
