# Warehouse Management System - Documentation

This directory contains comprehensive documentation for the Warehouse Management System.

## 📁 Documentation Structure

```
docs/
├── api/                    # API Documentation
│   ├── postman/           # Postman collections
│   ├── openapi/           # OpenAPI specifications
│   └── endpoints/         # Endpoint documentation
├── architecture/          # System Architecture
│   ├── diagrams/          # Architecture diagrams
│   ├── database/          # Database schemas
│   └── microservices/     # Service documentation
├── deployment/            # Deployment Guides
│   ├── docker/            # Docker deployment
│   ├── kubernetes/        # K8s deployment (future)
│   └── production/        # Production setup
├── development/           # Development Guides
│   ├── setup/             # Development setup
│   ├── testing/           # Testing guidelines
│   └── contributing/      # Contribution guidelines
└── user/                  # User Documentation
    ├── admin/             # Admin user guide
    ├── manager/           # Manager user guide
    └── keeper/            # Keeper user guide
```

## 🚀 Quick Links

### For Developers
- [Backend Setup Guide](../Backend/README.md)
- [Frontend Setup Guide](../Frontend/README.md)
- [API Documentation](api/README.md)
- [Architecture Overview](architecture/README.md)

### For DevOps
- [Docker Deployment](deployment/docker/README.md)
- [Production Setup](deployment/production/README.md)
- [Monitoring Setup](deployment/monitoring/README.md)

### For Users
- [Admin Guide](user/admin/README.md)
- [Manager Guide](user/manager/README.md)
- [Keeper Guide](user/keeper/README.md)

## 📊 System Overview

The Warehouse Management System is a full-stack application built with:

- **Frontend**: Vue.js 3 with modern UI/UX
- **Backend**: Go microservices architecture
- **Database**: PostgreSQL (separate per service)
- **Cache**: Redis for performance
- **Message Queue**: RabbitMQ for async communication
- **File Storage**: Supabase for file uploads
- **Payment**: Midtrans integration

## 🏗️ Architecture Highlights

### Microservices
1. **API Gateway** - Central routing and authentication
2. **User Service** - User management and RBAC
3. **Product Service** - Product catalog management
4. **Warehouse Service** - Inventory tracking
5. **Merchant Service** - Merchant operations
6. **Transaction Service** - Order processing
7. **Notification Service** - Communication system

### Key Features
- **Role-based Access Control** (Manager, Keeper roles)
- **Multi-warehouse Support** with inventory tracking
- **Real-time Notifications** via email
- **Payment Processing** with Midtrans
- **File Upload** capabilities
- **Responsive Design** for all devices

## 📝 Getting Started

1. **Read the Setup Guides**
   - [Backend Setup](../Backend/README.md)
   - [Frontend Setup](../Frontend/README.md)

2. **Explore the API**
   - Import the [Postman Collection](api/postman/)
   - Review [API Endpoints](api/endpoints/)

3. **Understand the Architecture**
   - Check [System Architecture](architecture/)
   - Review [Database Schemas](architecture/database/)

4. **Deploy the System**
   - Follow [Docker Deployment](deployment/docker/)
   - Configure [Production Setup](deployment/production/)

## 🤝 Contributing

Please read our [Contributing Guidelines](development/contributing/README.md) before making any changes.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](../LICENSE) file for details.