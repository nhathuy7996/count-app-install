# Hướng dẫn Setup Google Play Developer API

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

## Bảo mật

### ✅ Nên làm:
- Giữ file `credentials.json` bảo mật
- Thêm vào `.gitignore`
- Sử dụng environment variables cho production
- Chỉ cấp quyền tối thiểu cho Service Account
- Rotate credentials định kỳ

### ❌ Không nên:
- Commit credentials vào Git
- Share file credentials qua email/chat
- Cấp quyền Admin cho Service Account (trừ khi cần thiết)
- Sử dụng cùng credentials cho nhiều services

## Tham khảo

- [Google Play Developer API Documentation](https://developers.google.com/android-publisher)
- [Service Accounts Documentation](https://cloud.google.com/iam/docs/service-accounts)
- [Play Console Help](https://support.google.com/googleplay/android-developer)
