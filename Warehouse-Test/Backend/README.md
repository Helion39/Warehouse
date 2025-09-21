# Warehouse Project - Sistem Manajemen Gudang

## 📋 Overview

Warehouse Project adalah sistem manajemen gudang yang dibangun menggunakan arsitektur microservices dengan Go. Sistem ini terdiri dari beberapa service yang saling terintegrasi untuk mengelola operasi gudang secara komprehensif.

## 🏗️ Arsitektur Sistem

### Microservices Architecture

Sistem ini terdiri dari 7 microservices utama:

1. **API Gateway** (Port: 8080) - Entry point utama untuk semua request
2. **User Service** (Port: 8081) - Manajemen user dan autentikasi
3. **Product Service** (Port: 8082) - Manajemen produk dan kategori
4. **Merchant Service** (Port: 8083) - Manajemen merchant dan produk merchant
5. **Notification Service** (Port: 8084) - Sistem notifikasi dan email
6. **Transaction Service** (Port: 8085) - Manajemen transaksi dan pembayaran
7. **Warehouse Service** (Port: 8086) - Manajemen gudang dan stok

### Infrastructure Services

- **PostgreSQL** - Database untuk setiap service (Ports: 5432-5437)
- **Redis** (Port: 6379) - Caching dan rate limiting
- **RabbitMQ** (Port: 5672) - Message broker untuk komunikasi antar service
- **RabbitMQ Management** (Port: 15672) - Web UI untuk monitoring RabbitMQ

## 🔄 Flow Aplikasi

### 1. User Registration & Authentication Flow
```
User → API Gateway → User Service → Database
                ↓
            JWT Token
                ↓
        Redis (Session Storage)
```

### 2. Product Management Flow
```
Merchant → API Gateway → Merchant Service → Product Service → Database
                                    ↓
                            RabbitMQ (Notifications)
                                    ↓
                            Notification Service
```

### 3. Transaction Flow
```
User → API Gateway → Transaction Service → Merchant Service → Product Service
                ↓                           ↓
        Midtrans Payment Gateway    RabbitMQ (Notifications)
                ↓                           ↓
        Notification Service ← ← ← ← ← ← ← ←
```

### 4. Warehouse Management Flow
```
Warehouse Admin → API Gateway → Warehouse Service → Product Service
                                    ↓
                            Redis (Caching)
                                    ↓
                            Database
```

## 🚀 Cara Menjalankan Project

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (untuk development manual)
- PostgreSQL (untuk development manual)
- Redis (untuk development manual)
- RabbitMQ (untuk development manual)

### 🐳 Menggunakan Docker (Recommended)

#### 1. Setup Awal

```bash
# Clone repository
git clone <repository-url>
cd warehouse-project-go

# Setup environment
make setup
# atau
./scripts/docker-setup.sh setup
```

#### 2. Konfigurasi Environment

Edit file `.env` yang telah dibuat dengan konfigurasi yang sesuai:

```bash
# Database Configuration
POSTGRES_USER=postgres
POSTGRES_PASSWORD=lokal
POSTGRES_DB=warehouse_db

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379

# RabbitMQ Configuration
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672

# JWT Configuration
JWT_SECRET_KEY=your-super-secret-jwt-key
JWT_ISSUER=warehouse-system
JWT_DURATION=24h

# Supabase Configuration (untuk file upload)
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_KEY=your-supabase-anon-key
SUPABASE_BUCKET=your-bucket-name

# Email Configuration
EMAIL_HOST=smtp.gmail.com
EMAIL_PORT=587
EMAIL_USER=your-email@gmail.com
EMAIL_PASSWORD=your-app-password

# Midtrans Configuration
MIDTRANS_SERVER_KEY=your-midtrans-server-key
MIDTRANS_CLIENT_KEY=your-midtrans-client-key
MIDTRANS_IS_PRODUCTION=false
```

#### 3. Build dan Jalankan

```bash
# Build semua service
make build
# atau
docker-compose build

# Jalankan semua service
make start
# atau
docker-compose up -d

# Cek status service
make status
# atau
docker-compose ps
```

#### 4. Monitoring dan Logs

```bash
# Lihat logs semua service
make logs

# Lihat logs service tertentu
make logs-api      # API Gateway
make logs-user     # User Service
make logs-product  # Product Service
make logs-merchant # Merchant Service
make logs-notification # Notification Service
make logs-transaction  # Transaction Service
make logs-warehouse    # Warehouse Service

# Health check
make health
```

#### 5. Development Environment

Untuk development yang hanya membutuhkan infrastructure:

```bash
make dev
# atau
./scripts/docker-setup.sh dev
```

Ini akan menjalankan hanya PostgreSQL, Redis, dan RabbitMQ, sehingga Anda bisa menjalankan service secara manual.

### 💻 Menjalankan Secara Manual (Development)

#### 1. Setup Infrastructure

```bash
# Jalankan hanya infrastructure services
make dev
```

#### 2. Setup Environment untuk Setiap Service

Setiap service memiliki file `env.example`. Copy dan konfigurasi sesuai kebutuhan:

```bash
# User Service
cd user-service
cp env.example .env
# Edit .env sesuai konfigurasi

# Product Service
cd ../product-service
cp env.example .env
# Edit .env sesuai konfigurasi

# Dan seterusnya untuk service lainnya
```

#### 3. Install Dependencies

```bash
# Di setiap service directory
go mod download
```

#### 4. Jalankan Service Secara Berurutan

```bash
# Terminal 1 - User Service
cd user-service
go run main.go

# Terminal 2 - Product Service
cd product-service
go run main.go

# Terminal 3 - Warehouse Service
cd warehouse-service
go run main.go

# Terminal 4 - Merchant Service
cd merchant-service
go run main.go

# Terminal 5 - Notification Service
cd notification-service
go run main.go

# Terminal 6 - Transaction Service
cd transaction-service
go run main.go

# Terminal 7 - API Gateway
cd api-gateway
go run main.go
```

## 📊 Endpoints dan API Documentation

### API Gateway (Port: 8080)

#### Authentication
- `POST /api/auth/register` - Register user baru
- `POST /api/auth/login` - Login user
- `POST /api/auth/refresh` - Refresh token

#### User Management
- `GET /api/users` - Get semua users
- `GET /api/users/:id` - Get user by ID
- `PUT /api/users/:id` - Update user
- `DELETE /api/users/:id` - Delete user

#### Product Management
- `GET /api/products` - Get semua products
- `POST /api/products` - Create product baru
- `GET /api/products/:id` - Get product by ID
- `PUT /api/products/:id` - Update product
- `DELETE /api/products/:id` - Delete product

#### Merchant Management
- `GET /api/merchants` - Get semua merchants
- `POST /api/merchants` - Create merchant baru
- `GET /api/merchants/:id` - Get merchant by ID
- `PUT /api/merchants/:id` - Update merchant

#### Transaction Management
- `GET /api/transactions` - Get semua transactions
- `POST /api/transactions` - Create transaction baru
- `GET /api/transactions/:id` - Get transaction by ID

#### Warehouse Management
- `GET /api/warehouses` - Get semua warehouses
- `POST /api/warehouses` - Create warehouse baru
- `GET /api/warehouses/:id` - Get warehouse by ID

## 🔧 Konfigurasi Service

### Database Configuration
Setiap service menggunakan database PostgreSQL terpisah:
- User Service: `warehouse_user_db` (Port: 5432)
- Product Service: `warehouse_product_db` (Port: 5433)
- Transaction Service: `warehouse_transaction_db` (Port: 5434)
- Merchant Service: `warehouse_merchant_db` (Port: 5435)
- Notification Service: `warehouse_notification_db` (Port: 5436)
- Warehouse Service: `warehouse_warehouse_db` (Port: 5437)

### Redis Configuration
Redis digunakan untuk:
- Session storage
- Rate limiting
- Caching
- Temporary data storage

### RabbitMQ Configuration
RabbitMQ digunakan untuk:
- Asynchronous communication antar service
- Event-driven architecture
- Notification delivery
- Background job processing

## 🛠️ Development Commands

### Docker Commands
```bash
# Build dan start
make build && make start

# Stop services
make stop

# Restart services
make restart

# Clean up everything
make clean

# Development environment
make dev
```

### Service-specific Commands
```bash
# Build specific service
docker-compose build user-service

# Logs specific service
docker-compose logs -f user-service

# Restart specific service
docker-compose restart user-service
```

### Database Commands
```bash
# Backup database
make db-backup

# Restore database
make db-restore
```

## 🔍 Monitoring dan Debugging

### Health Checks
```bash
# Check semua service
make health

# Manual health check
curl http://localhost:8080/health
curl http://localhost:8081/health
curl http://localhost:8082/health
# dst...
```

### Logs Monitoring
```bash
# Real-time logs
make logs

# Service-specific logs
make logs-api
make logs-user
# dst...
```

### RabbitMQ Management
- URL: http://localhost:15672
- Username: guest
- Password: guest

## 🚨 Troubleshooting

### Common Issues

1. **Port Already in Use**
   ```bash
   # Check port usage
   lsof -i :8080
   
   # Kill process
   kill -9 <PID>
   ```

2. **Database Connection Issues**
   ```bash
   # Check database status
   docker-compose ps postgres
   
   # Restart database
   docker-compose restart postgres
   ```

3. **Redis Connection Issues**
   ```bash
   # Check Redis status
   docker-compose ps redis
   
   # Test Redis connection
   docker-compose exec redis redis-cli ping
   ```

4. **Service Not Starting**
   ```bash
   # Check service logs
   docker-compose logs <service-name>
   
   # Check environment variables
   docker-compose exec <service-name> env
   ```

### Reset Everything
```bash
# Stop dan remove semua containers, networks, volumes
make clean

# Rebuild dari awal
make build
make start
```

## 📝 Notes

- Pastikan semua environment variables dikonfigurasi dengan benar
- Untuk production, gunakan secrets management yang proper
- Monitor resource usage, terutama memory dan disk space
- Backup database secara berkala
- Update dependencies secara regular

## 🤝 Contributing

1. Fork repository
2. Create feature branch
3. Commit changes
4. Push to branch
5. Create Pull Request

## 📄 License

This project is licensed under the MIT License. 