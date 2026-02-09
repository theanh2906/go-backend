## Quick Start Guide

Đây là hướng dẫn nhanh để chạy project Go backend sau khi generate.

### Bước 1: Cài đặt dependencies

```bash
go mod download
```

### Bước 2: Tạo thư mục cần thiết

```bash
mkdir -p uploads data/storage secrets
```

### Bước 3: Setup environment

```bash
# Copy file môi trường
cp .env.local .env

# Chỉnh sửa .env với thông tin của bạn
```

### Bước 4: Thêm Firebase credentials (nếu có)

```bash
# Encode base64 (nếu bạn có file credentials)
# Windows PowerShell:
[Convert]::ToBase64String([IO.File]::ReadAllBytes("serviceAccountKey.json")) | Out-File secrets/serviceAccountKey.b64

# Linux/Mac:
base64 -i serviceAccountKey.json > secrets/serviceAccountKey.b64
```

### Bước 5: Chạy server

```bash
# Cách 1: Chạy trực tiếp
go run cmd/server/main.go

# Cách 2: Build rồi chạy
go build -o bin/server cmd/server/main.go
./bin/server  # hoặc bin\server.exe trên Windows

# Cách 3: Dùng Makefile
make run

# Cách 4: Dùng Docker Compose (khởi động tất cả services)
docker-compose up
```

Server sẽ chạy tại: http://localhost:3000

### Test API

```bash
# Health check
curl http://localhost:3000/health

# List MongoDB collections
curl http://localhost:3000/mongodb/collections

# WebSocket test (dùng browser console)
const ws = new WebSocket('ws://localhost:3000/ws');
ws.onmessage = (e) => console.log(e.data);
```

### Cấu trúc thư mục quan trọng

- `cmd/server/main.go` - Entry point
- `internal/services/` - Business logic
- `internal/controllers/` - HTTP handlers
- `internal/router/router.go` - Route definitions
- `.env.local` - Configuration cho local development

### Next Steps

1. Cấu hình MongoDB URI trong `.env`
2. Setup Kafka nếu cần (hoặc comment out trong service container)
3. Thêm Firebase credentials nếu sử dụng Firebase
4. Test các endpoints theo nhu cầu
5. Đọc `README.md` để biết thêm chi tiết

### Troubleshooting

**Lỗi "cannot find package"**:
```bash
go mod tidy
go mod download
```

**Port 3000 đã được sử dụng**:
Đổi `PORT` trong file `.env`

**MongoDB connection failed**:
Kiểm tra MongoDB đang chạy hoặc dùng Docker Compose để start MongoDB

Chúc bạn code vui! 🚀
