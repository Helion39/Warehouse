# Warehouse Management System

A complete full-stack warehouse management system with modern microservices architecture, built with Vue.js 3 and Go.

## 🚀 Features

### Core Functionality
- **Multi-warehouse Inventory Management** - Track stock across multiple locations
- **Product Catalog Management** - Complete product and category management
- **User Management & RBAC** - Role-based access control (Manager, Keeper)
- **Merchant Operations** - Vendor and supplier management
- **Transaction Processing** - Order management with payment integration
- **Real-time Notifications** - Email notifications for important events
- **File Upload Support** - Image uploads for products, users, and warehouses

### Technical Features
- **Microservices Architecture** - Scalable and maintainable service design
- **Modern Frontend** - Vue.js 3 with Composition API and Tailwind CSS
- **API Gateway** - Centralized routing, authentication, and rate limiting
- **Database per Service** - Isolated data storage for each microservice
- **Message Queue** - Asynchronous communication with RabbitMQ
- **Caching Layer** - Redis for improved performance
- **Payment Integration** - Midtrans payment gateway
- **Docker Support** - Complete containerization for easy deployment

## 📁 Project Structure

```
Warehouse-Main/
├── Frontend/                    # Vue.js 3 Application
│   ├── src/
│   │   ├── components/         # Reusable Vue components
│   │   ├── views/              # Page components
│   │   ├── stores/             # Pinia state management
│   │   ├── services/           # API service layer
│   │   └── assets/             # Static assets
│   ├── package.json           # Dependencies
│   └── README.md              # Frontend documentation
├── Backend/                    # Go Microservices
│   ├── api-gateway/           # API Gateway (Port: 8080)
│   ├── user-service/          # User Management (Port: 8081)
│   ├── product-service/       # Product Catalog (Port: 8082)
│   ├── warehouse-service/     # Inventory Management (Port: 8083)
│   ├── merchant-service/      # Merchant Operations (Port: 8084)
│   ├── transaction-service/   # Order Processing (Port: 8085)
│   ├── notification-service/  # Email Notifications (Port: 8086)
│   ├── docker-compose.yml     # Container orchestration
│   ├── Makefile              # Development commands
│   └── README.md             # Backend documentation
├── docs/                      # Project Documentation
│   ├── api/                  # API documentation
│   ├── architecture/         # System architecture
│   ├── deployment/           # Deployment guides
│   └── BWA_Warehouse_API.postman_collection.json
└── README.md                 # This file
```

## 🏗️ Architecture Overview

```
┌─────────────────┐    ┌──────────────────┐
│   Frontend      │────│   API Gateway    │
│   (Vue.js 3)    │    │   Port: 8080     │
│   Port: 5173    │    │                  │
└─────────────────┘    └──────────────────┘
                                │
                ┌───────────────┼───────────────┐
                │               │               │
        ┌───────▼──────┐ ┌─────▼─────┐ ┌─────▼─────┐
        │ User Service │ │  Product  │ │ Warehouse │
        │ Port: 8081   │ │ Service   │ │ Service   │
        │              │ │Port: 8082 │ │Port: 8083 │
        └──────┬───────┘ └─────┬─────┘ └─────┬─────┘
               │               │             │
        ┌──────▼───────┐ ┌─────▼─────┐ ┌─────▼─────┐
        │   Merchant   │ │Transaction│ │Notification│
        │   Service    │ │ Service   │ │ Service   │
        │ Port: 8084   │ │Port: 8085 │ │Port: 8086 │
        └──────────────┘ └───────────┘ └───────────┘
                │               │             │
        ┌───────▼───────────────▼─────────────▼─────┐
        │         Infrastructure Services           │
        │  PostgreSQL │  Redis  │  RabbitMQ        │
        │  (6 DBs)    │ :6379   │  :5672           │
        └───────────────────────────────────────────┘
```

## 🚀 Quick Start

### Prerequisites
- **Docker & Docker Compose** (recommended)
- **Node.js 16+** and npm (for frontend)
- **Go 1.21+** (for backend development)
- **Make** (optional, for convenience commands)

### Option 1: Docker (Recommended)

1. **Start the complete system:**
   ```bash
   cd Backend
   make setup    # Initial setup
   make start    # Start all services
   ```

2. **Start the frontend:**
   ```bash
   cd Frontend
   npm install
   npm run dev
   ```

3. **Access the application:**
   - Frontend: http://localhost:5173
   - API Gateway: http://localhost:8080
   - RabbitMQ Management: http://localhost:15672

### Option 2: Manual Development

1. **Start infrastructure services:**
   ```bash
   cd Backend
   make dev      # Starts databases, Redis, RabbitMQ only
   ```

2. **Run backend services individually:**
   ```bash
   # In separate terminals
   cd Backend/user-service && go run main.go
   cd Backend/product-service && go run main.go
   cd Backend/warehouse-service && go run main.go
   cd Backend/merchant-service && go run main.go
   cd Backend/transaction-service && go run main.go
   cd Backend/notification-service && go run main.go
   cd Backend/api-gateway && go run main.go  # Run last
   ```

3. **Start the frontend:**
   ```bash
   cd Frontend
   npm install
   npm run dev
   ```

## 🔧 Configuration

### Environment Setup

Each component requires environment configuration:

**Backend Services:**
```bash
cd Backend
cp env.development .env
# Edit .env with your configuration
```

**Frontend:**
```bash
cd Frontend
# .env already exists with default configuration
VITE_API_BASE_URL=http://localhost:8080
```

### External Services Configuration

The system integrates with several external services:

- **Supabase Storage** - For file uploads
- **Midtrans Payment** - For payment processing  
- **SMTP Email** - For notifications

Update the environment files with your service credentials.

## 📊 Services Overview

| Service | Port | Purpose | Database |
|---------|------|---------|----------|
| API Gateway | 8080 | Request routing, auth, rate limiting | - |
| User Service | 8081 | User management, authentication, RBAC | warehouse_user_db |
| Product Service | 8082 | Product catalog, categories | warehouse_product_db |
| Warehouse Service | 8083 | Inventory management, stock tracking | warehouse_warehouse_db |
| Merchant Service | 8084 | Merchant operations, vendor management | warehouse_merchant_db |
| Transaction Service | 8085 | Order processing, payments | warehouse_transaction_db |
| Notification Service | 8086 | Email notifications, templates | warehouse_notification_db |

## 🛠️ Development Commands

### Backend Commands
```bash
cd Backend

# Setup and management
make setup      # Initial project setup
make start      # Start all services
make stop       # Stop all services
make restart    # Restart all services
make status     # Check service status
make logs       # View all logs
make health     # Health check all services

# Development
make dev        # Start infrastructure only
make clean      # Clean up everything

# Service-specific
make logs-api   # API Gateway logs
make logs-user  # User Service logs
# ... etc for other services
```

### Frontend Commands
```bash
cd Frontend

npm install     # Install dependencies
npm run dev     # Start development server
npm run build   # Build for production
npm run preview # Preview production build
```

## 📚 Documentation

- **[Backend Documentation](Backend/README.md)** - Detailed backend setup and API docs
- **[Frontend Documentation](Frontend/README.md)** - Frontend development guide
- **[API Documentation](docs/)** - Complete API reference
- **[Postman Collection](docs/BWA_Warehouse_API.postman_collection.json)** - API testing collection

## 🧪 Testing

### API Testing
Import the Postman collection from `docs/BWA_Warehouse_API.postman_collection.json` for comprehensive API testing.

### Health Checks
```bash
# Check all services
cd Backend && make health

# Manual health checks
curl http://localhost:8080/health  # API Gateway
curl http://localhost:8081/health  # User Service
# ... etc for other services
```

## 🚀 Deployment

### Production Deployment
```bash
cd Backend
# Set production environment
export APP_ENV=production

# Deploy with production configuration
docker-compose -f docker-compose.prod.yml up -d
```

### Monitoring
- **RabbitMQ Management**: http://localhost:15672 (guest/guest)
- **Service Health Endpoints**: `/health` on each service
- **Logs**: `make logs` for centralized logging

## 🔒 Security Features

- **JWT Authentication** with configurable expiration
- **Role-based Access Control** (Manager, Keeper roles)
- **Rate Limiting** with Redis backend
- **CORS Configuration** for cross-origin requests
- **Input Validation** on all API endpoints
- **SQL Injection Prevention** with GORM ORM

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

For support and questions:
1. Check the [documentation](docs/)
2. Review the [troubleshooting guides](Backend/README.md#troubleshooting)
3. Open an issue on GitHub

---

**Built with ❤️ using Vue.js 3 and Go**