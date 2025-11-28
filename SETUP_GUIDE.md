# Hướng dẫn Setup Multi-Platform App Stats Service

Service này hỗ trợ cả **Google Play Store** và **Apple App Store**. Bạn có thể setup:
- Chỉ Google Play Store
- Chỉ Apple App Store
- Hoặc cả hai

---

# Phần A: Setup Google Play Developer API

## Bước 1: Tạo Google Cloud Project và Enable API

### 1.1. Tạo hoặc chọn project

1. Truy cập [Google Cloud Console](https://console.cloud.google.com/)
2. Click vào dropdown project ở góc trên bên trái
3. Click "NEW PROJECT" để tạo project mới
4. Đặt tên project (ví dụ: "PlayStore Stats Service")
5. Click "CREATE"

### 1.2. Enable Google Play Android Developer API

1. Trong Cloud Console, vào menu ☰ → APIs & Services → Library
2. Tìm kiếm "Google Play Android Developer API"
3. Click vào API
4. Click nút "ENABLE"
5. Chờ API được kích hoạt

## Bước 2: Tạo Service Account

### 2.1. Tạo Service Account

1. Vào menu ☰ → IAM & Admin → Service Accounts
2. Click "CREATE SERVICE ACCOUNT" ở phía trên
3. Điền thông tin:
   - **Service account name**: `playstore-api-service`
   - **Service account ID**: sẽ tự động tạo
   - **Description**: `Service account for accessing Play Developer API`
4. Click "CREATE AND CONTINUE"
5. Phần "Grant this service account access to project": 
   - **Bỏ qua** (không cần chọn role)
   - Click "CONTINUE"
6. Phần "Grant users access to this service account":
   - **Bỏ qua**
   - Click "DONE"

### 2.2. Tạo Key cho Service Account

1. Trong danh sách Service Accounts, click vào service account vừa tạo
2. Chọn tab "KEYS"
3. Click "ADD KEY" → "Create new key"
4. Chọn key type: **JSON**
5. Click "CREATE"
6. File JSON sẽ được download tự động
7. **Đổi tên file thành `credentials.json`**
8. **Di chuyển file vào thư mục project** `/Volumes/VAD/SERVER/appInstall/`

⚠️ **LƯU Ý**: Giữ file này bảo mật. Không commit vào Git.

## Bước 3: Cấu hình Play Console

### 3.1. Lấy email của Service Account

Email có dạng: `playstore-api-service@[PROJECT-ID].iam.gserviceaccount.com`

Bạn có thể tìm thấy trong:
- Cloud Console → IAM & Admin → Service Accounts
- Hoặc trong file `credentials.json` vừa tải (trường `client_email`)

### 3.2. Thêm Service Account vào Play Console

1. Truy cập [Google Play Console](https://play.google.com/console/)
2. Chọn app của bạn (hoặc chọn "All apps" cho tất cả apps)
3. Vào menu ☰ → **Users and permissions**
4. Click tab **"Invite new users"**
5. Điền email của Service Account vào ô "Email address"
6. Chọn quyền:

   **Quyền tối thiểu:**
   - ☑️ **View app information and download bulk reports** (Releases)
   
   **Quyền để xem thống kê download:**
   - ☑️ **View app information and download bulk reports** (Releases)
   - ☑️ **View financial data, orders, and survey responses** (Financial data)
   
   **Hoặc chọn Admin để có full quyền** (không khuyến khích cho production)

7. Click **"Invite user"**
8. Service Account sẽ được thêm ngay lập tức (không cần confirm email)

### 3.3. Kiểm tra quyền

Sau khi thêm, kiểm tra lại:
1. Vào Users and permissions
2. Tìm service account trong danh sách
3. Verify các quyền đã được cấp đúng

## Bước 4: (Tùy chọn) Setup Google Cloud Storage cho Reports

Để lấy số liệu chi tiết về install/uninstall theo ngày, bạn cần setup GCS:

### 4.1. Link Cloud Project với Play Console

1. Trong Play Console → Settings → **API access**
2. Tìm section "Google Cloud project"
3. Click "Link a Google Cloud project"
4. Chọn Cloud project đã tạo ở Bước 1
5. Click "Link"

### 4.2. Enable Statistics Reports

1. Vẫn trong API access page
2. Tìm section "Statistics reports"
3. Click "Create bucket" hoặc chọn bucket có sẵn
4. Lưu lại tên bucket (ví dụ: `pubsite_prod_rev_12345678901234567890`)

### 4.3. Cấu hình trong code

Uncomment dòng sau trong `cmd/server/main.go`:

```go
// Từ:
// reportsClient, err = playstore.NewReportsClient(ctx, cfg.Google.CredentialsFile, "your-gcs-bucket-name")

// Thành:
reportsClient, err = playstore.NewReportsClient(ctx, cfg.Google.CredentialsFile, "pubsite_prod_rev_12345678901234567890")
if err != nil {
    log.Fatalf("Không thể tạo Reports client: %v", err)
}
```

## Bước 5: Cấu hình Service

### 5.1. Copy file config

```bash
cp config.example.yaml config.yaml
```

### 5.2. Sửa config.yaml

```yaml
server:
  port: 8080
  host: "0.0.0.0"

google:
  credentials_file: "./credentials.json"
  package_name: "com.yourcompany.yourapp"  # Thay bằng package name thực của bạn
```

**Package name** là ID duy nhất của app trên Play Store, có dạng:
- `com.example.myapp`
- `com.company.productname`

Tìm ở đâu:
- Play Console → App detail → Package name
- File `build.gradle` của Android app → `applicationId`

## Bước 6: Test kết nối

### 6.1. Chạy service

```bash
go run cmd/server/main.go
```

### 6.2. Test health check

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "ok",
  "service": "playstore-download-service",
  "time": "2024-01-15T10:30:00Z"
}
```

### 6.3. Test lấy thông tin app

```bash
curl http://localhost:8080/api/v1/apps/com.yourcompany.yourapp/stats
```

Nếu thành công, bạn sẽ thấy thông tin về app.

## Troubleshooting

### Lỗi: "credentials không hợp lệ"

**Nguyên nhân:**
- File `credentials.json` không đúng format
- Service Account chưa có quyền

**Giải pháp:**
1. Kiểm tra file JSON có đúng không
2. Verify Service Account đã được thêm vào Play Console
3. Kiểm tra API đã enable trong Cloud Console

### Lỗi: "Access Not Configured"

**Nguyên nhân:**
- Google Play Android Developer API chưa được enable

**Giải pháp:**
1. Vào Cloud Console → APIs & Services → Library
2. Tìm "Google Play Android Developer API"
3. Click ENABLE

### Lỗi: "The caller does not have permission"

**Nguyên nhân:**
- Service Account chưa có quyền trong Play Console

**Giải pháp:**
1. Vào Play Console → Users and permissions
2. Tìm service account email
3. Verify có quyền "View app information"

### Lỗi: "Package not found"

**Nguyên nhân:**
- Package name sai
- Service Account không có quyền cho app đó

**Giải pháp:**
1. Kiểm tra lại package name trong Play Console
2. Verify Service Account có quyền cho app cụ thể đó

---

# Phần B: Setup Apple App Store Connect API

## Bước 1: Tạo App Store Connect API Key

### 1.1. Truy cập App Store Connect

1. Đăng nhập vào [App Store Connect](https://appstoreconnect.apple.com/)
2. Cần có Apple Developer Account (tính phí $99/năm)
3. Cần có quyền Admin hoặc Account Holder

### 1.2. Tạo API Key

1. Click vào **Users and Access** trong menu
2. Chọn tab **Keys** (ở phía trên, trong phần Integration)
3. Click nút **+** (Generate API Key) nếu đây là lần đầu
4. Điền thông tin:
   - **Name**: Đặt tên dễ nhớ (ví dụ: "Stats Service API Key")
   - **Access**: Chọn **Developer** hoặc **Admin**
     - Developer: Chỉ đọc dữ liệu
     - Admin: Có thêm quyền ghi (không cần thiết cho service này)
5. Click **Generate**

### 1.3. Download Private Key

1. Sau khi tạo, một modal sẽ xuất hiện
2. Click **Download API Key**
3. File `.p8` sẽ được download
4. ⚠️ **LƯU Ý QUAN TRỌNG**: 
   - File này **CHỈ DOWNLOAD ĐƯỢC 1 LẦN**
   - Lưu file này cẩn thận
   - Nếu mất, phải tạo key mới
5. Lưu lại thông tin:
   - **Key ID**: Chuỗi 10 ký tự (ví dụ: `ABC123DEFG`)
   - **Issuer ID**: UUID ở đầu trang Keys (ví dụ: `12345678-1234-1234-1234-123456789012`)

### 1.4. Lưu file vào project

1. Đổi tên file nếu cần (ví dụ: `AuthKey_ABC123DEFG.p8`)
2. Di chuyển file vào thư mục project: `/Volumes/VAD/SERVER/appInstall/`
3. **Thêm vào .gitignore** để không commit lên Git

```bash
# Đảm bảo file có quyền đọc đúng
chmod 600 AuthKey_*.p8
```

## Bước 2: Lấy Bundle ID

### 2.1. Tìm Bundle ID của app

1. Trong App Store Connect, click **My Apps**
2. Chọn app bạn muốn lấy stats
3. Vào **App Information** (bên trái)
4. Tìm **Bundle ID** (ví dụ: `com.yourcompany.yourapp`)
5. Copy Bundle ID này

## Bước 3: Lấy Vendor ID (Optional - cho Sales Reports)

Vendor ID cần thiết nếu bạn muốn lấy Sales Reports (download numbers).

### Cách 1: Từ Agreements, Tax, and Banking

1. App Store Connect → **Agreements, Tax, and Banking**
2. Click vào **Paid Applications** contract
3. Tìm **Vendor Number**

### Cách 2: Từ Sales and Trends

1. App Store Connect → **Sales and Trends**
2. Chọn tab **Reports**
3. Vendor ID sẽ xuất hiện trong URL hoặc trên trang

### Cách 3: Từ Payments and Financial Reports

1. App Store Connect → **Payments and Financial Reports**
2. Vendor Number sẽ hiển thị trong báo cáo

## Bước 4: Cấu hình Service

### 4.1. Cập nhật config.yaml

Mở file `config.yaml` và thêm cấu hình Apple:

```yaml
apple:
  key_id: "ABC123DEFG"                                    # Key ID từ App Store Connect
  issuer_id: "12345678-1234-1234-1234-123456789012"     # Issuer ID từ trang Keys
  key_file: "./AuthKey_ABC123DEFG.p8"                    # Đường dẫn tới file .p8
  bundle_id: "com.yourcompany.yourapp"                   # Bundle ID của app
  vendor_id: "87654321"                                   # Optional, cho sales reports
```

### 4.2. Test cấu hình

```bash
# Build và chạy service
go run cmd/server/main.go

# Kiểm tra health endpoint
curl http://localhost:8080/health

# Test iOS endpoint
curl http://localhost:8080/api/v1/ios/apps/com.yourcompany.yourapp/stats
```

## Bước 5: Hiểu về App Store Connect API

### 5.1. API Endpoints quan trọng

**App Store Connect API Base URL**: `https://api.appstoreconnect.apple.com/v1`

**Sales Reports** (`/salesReports`):
- Download reports (TSV format)
- Frequency: DAILY, WEEKLY, MONTHLY, YEARLY
- Report Type: SALES, SUBSCRIPTION, etc.
- Có độ trễ 24-48 giờ

**Analytics** (`/apps/{id}/analytics`):
- Active devices
- App sessions
- Page views
- Retention metrics

### 5.2. Giới hạn và lưu ý

- **Rate Limiting**: Không công bố rõ ràng, nhưng cần throttle requests
- **Data Delay**: 24-48 giờ cho sales data
- **Historical Data**: Không giới hạn (khác với Google Play)
- **Authentication**: JWT token expires sau 20 phút

## Troubleshooting - Apple App Store

### Lỗi: "Failed to parse private key"

**Nguyên nhân:**
- File .p8 không đúng format
- File bị corrupt

**Giải pháp:**
1. Download lại file .p8 từ App Store Connect (nếu có thể)
2. Kiểm tra file có đúng là PKCS8 format
3. Verify đường dẫn trong config chính xác

### Lỗi: "Invalid JWT token"

**Nguyên nhân:**
- Key ID hoặc Issuer ID sai
- API Key đã bị revoked
- System time không đúng

**Giải pháp:**
1. Verify Key ID và Issuer ID từ App Store Connect
2. Kiểm tra API Key còn active
3. Đồng bộ system time: `sudo sntp -sS time.apple.com`

### Lỗi: "Forbidden" hoặc "Insufficient permissions"

**Nguyên nhân:**
- API Key không có đủ quyền
- Account không có quyền truy cập app

**Giải pháp:**
1. Tạo lại API Key với quyền Admin
2. Verify account có access vào app trong App Store Connect

### Lỗi: "Sales report not available"

**Nguyên nhân:**
- Data có độ trễ 24-48 giờ
- App chưa có sales data
- Vendor ID không đúng

**Giải pháp:**
1. Thử với ngày cũ hơn (2-3 ngày trước)
2. Verify Vendor ID chính xác
3. Kiểm tra app đã có downloads/sales

---

# Phần C: Cấu hình Multi-Platform

## Setup cả Google Play và App Store

File `config.yaml` hoàn chỉnh:

```yaml
server:
  port: 8080
  host: "0.0.0.0"

# Google Play Store
google:
  credentials_file: "./credentials.json"
  package_name: "com.yourcompany.android"

# Apple App Store
apple:
  key_id: "ABC123DEFG"
  issuer_id: "12345678-1234-1234-1234-123456789012"
  key_file: "./AuthKey_ABC123DEFG.p8"
  bundle_id: "com.yourcompany.ios"
  vendor_id: "87654321"
```

## Test cả 2 platforms

```bash
# Android
curl http://localhost:8080/api/v1/android/apps/com.yourcompany.android/stats

# iOS
curl http://localhost:8080/api/v1/ios/apps/com.yourcompany.ios/stats

# Compare
curl "http://localhost:8080/api/v1/apps/compare?android_id=com.yourcompany.android&ios_id=com.yourcompany.ios"
```

---

## Bảo mật

### ✅ Nên làm:
- Giữ file `credentials.json` và `.p8` bảo mật
- Thêm vào `.gitignore`
- Sử dụng environment variables cho production
- Chỉ cấp quyền tối thiểu cho Service Account và API Keys
- Rotate credentials định kỳ
- Set file permissions: `chmod 600 credentials.json AuthKey_*.p8`

### ❌ Không nên:
- Commit credentials vào Git
- Share file credentials qua email/chat
- Sử dụng API Keys với quyền Admin khi không cần thiết
- Hard-code credentials trong source code

## File .gitignore

Đảm bảo file `.gitignore` có:

```
credentials.json
AuthKey_*.p8
config.yaml
*.key
*.pem
```
- Cấp quyền Admin cho Service Account (trừ khi cần thiết)
- Sử dụng cùng credentials cho nhiều services

## Tham khảo

- [Google Play Developer API Documentation](https://developers.google.com/android-publisher)
- [Service Accounts Documentation](https://cloud.google.com/iam/docs/service-accounts)
- [Play Console Help](https://support.google.com/googleplay/android-developer)
