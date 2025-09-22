# Dokumentasi Penggunaan Project Go Admin 14DP

## Deskripsi Project
Go Admin 14DP adalah sistem administrasi untuk pengelolaan pelatihan penerbangan yang dibangun menggunakan Clean Architecture dalam bahasa Go. Sistem ini mengelola data member, pelatihan, jadwal, dan laporan keuangan.

## Persyaratan Sistem

### Software Requirements
- Go 1.23.3 atau versi terbaru
- MySQL 8.0+
- Redis 6.0+
- Git

### Dependencies
- Fiber v2 (Web Framework)
- GORM (ORM)
- Redis Client
- JWT untuk autentikasi
- Validator untuk validasi request

## Instalasi dan Setup

### 1. Clone Repository
```bash
git clone <repository-url>
cd go-admin14dp
```

### 2. Install Dependencies
```bash
go mod download
go mod tidy
```

### 3. Setup Environment
```bash
cp .env.example .env
```

Edit file `.env` dengan konfigurasi yang sesuai:
```env
# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=8080

# Database Configuration
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=14day-local

# Redis Configuration
REDIS_URL=redis://localhost:6379

# JWT Configuration
JWT_SECRET=your-secret-key-here
```

### 4. Setup Database
- Buat database MySQL sesuai dengan `DB_NAME` di `.env`
- Aplikasi akan otomatis melakukan auto-migration saat startup

### 5. Jalankan Aplikasi
```bash
# Development mode
go run cmd/server/main.go

# Build dan jalankan
go build -o bin/server cmd/server/main.go
./bin/server
```

## Struktur API

### Base URL
```
http://localhost:8080
```

### Health Check
```
GET /health
```

### Dashboard Endpoints
Semua endpoint dashboard memerlukan autentikasi JWT:

```
GET /api/dashboard/data          # Data dashboard utama
GET /api/dashboard/todays        # Pelatihan hari ini
GET /api/dashboard/receivables   # Piutang
GET /api/dashboard/upcoming      # Jadwal mendatang
GET /api/dashboard/cfi-payables  # Hutang CFI
GET /api/dashboard/aircraft-payables # Hutang aircraft
GET /api/dashboard/progress      # Progress pelatihan
GET /api/dashboard/daily-report  # Laporan harian
GET /api/dashboard/student-balance # Saldo student
```

## Autentikasi

### JWT Token
- Semua API endpoint (kecuali `/health`) memerlukan JWT token
- Token harus disertakan dalam header:
```
Authorization: Bearer <jwt-token>
```

### Middleware
- **Auth Middleware**: Memvalidasi JWT token
- **CORS Middleware**: Mengatur Cross-Origin Resource Sharing
- **Rate Limit Middleware**: Membatasi jumlah request

## Struktur Database

### Entities Utama
1. **Member**: Data anggota/student
2. **Training**: Data pelatihan
3. **Schedule**: Jadwal pelatihan
4. **Financial**: Data keuangan/transaksi

### Relationships
- Member memiliki banyak Training (One-to-Many)
- Training memiliki banyak Schedule (One-to-Many)
- Member memiliki banyak Financial records (One-to-Many)

## Caching

### Redis Implementation
- Cache digunakan untuk data yang sering diakses
- Implementasi melalui `CachePort` interface
- Automatic cache invalidation untuk data yang berubah

## Logging

### Structured Logging
- Menggunakan structured logger
- Log level: Info, Error, Debug
- Format: JSON dengan timestamp dan context

## Error Handling

### Response Format
```json
{
  "error": "Error message",
  "code": "ERROR_CODE",
  "details": {}
}
```

### HTTP Status Codes
- `200`: Success
- `400`: Bad Request
- `401`: Unauthorized
- `404`: Not Found
- `500`: Internal Server Error

## Development Tips

### Code Organization
- Ikuti prinsip Clean Architecture
- Pisahkan concern setiap layer
- Gunakan dependency injection melalui container

### Testing
- Unit test untuk domain layer
- Integration test untuk repository layer
- API test untuk handler layer

### Performance
- Gunakan caching untuk query yang expensive
- Implementasi pagination untuk list data
- Monitor query performance dengan GORM logger

## Deployment

### Build Production
```bash
# Build binary
go build -o bin/server cmd/server/main.go

# Set environment untuk production
export GO_ENV=production

# Jalankan server
./bin/server
```

### Environment Variables Production
- Pastikan `JWT_SECRET` menggunakan secret yang kuat
- Konfigurasi database production yang aman
- Setup Redis cluster untuk high availability
- Gunakan reverse proxy (nginx/apache) untuk production

## Monitoring

### Health Check
- Endpoint `/health` untuk monitoring application health
- Response includes server status dan timestamp

### Logging
- Application logs untuk debugging dan monitoring
- Error logs untuk tracking issues
- Access logs untuk monitoring traffic