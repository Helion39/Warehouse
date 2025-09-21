# My Warehouse Management System 📦

This is my personal project - a full-stack warehouse management system that I built to explore modern web technologies and microservices architecture. It's been an exciting journey learning Go, Vue.js, and Docker while creating something practical!

## 🏗️ What I Built

```
My-Warehouse-Project/
├── Warehouse-Test/          # My test environment
│   ├── Backend/            # Go microservices I developed
│   └── Frontend/           # Vue.js app I designed
└── .gitignore             # Keeping things clean
```

## 🚀 My Project Overview

### Warehouse-Test
This is my complete warehouse management system where I implemented a microservices architecture:

**My Backend Services (Go)**
- **API Gateway** (Port: 8080) - The main entry point I created
- **User Service** (Port: 8081) - Authentication & user management I built
- **Product Service** (Port: 8082) - Product catalog system I designed
- **Merchant Service** (Port: 8083) - Merchant operations I implemented
- **Notification Service** (Port: 8084) - Email & notification system I developed
- **Transaction Service** (Port: 8085) - Transaction processing I coded
- **Warehouse Service** (Port: 8086) - Inventory management I created

**My Frontend (Vue.js 3)**
- Modern Vue.js 3 application that I built with TypeScript
- Tailwind CSS styling that I customized
- Vite setup for smooth development
- Mock server I created for testing

## 🛠️ Technologies I Used & Learned

### Backend Stack I Mastered
- **Go** - My first deep dive into Go programming
- **Fiber** - Lightweight web framework I chose
- **PostgreSQL** - Database management I implemented
- **Redis** - Caching solution I integrated
- **RabbitMQ** - Message broker I configured
- **Docker** - Containerization I learned
- **JWT** - Authentication system I built
- **Supabase** - File storage I integrated

### Frontend Stack I Developed
- **Vue.js 3** - My favorite frontend framework
- **TypeScript** - Type safety I implemented
- **Vite** - Build tool I configured
- **Tailwind CSS** - Styling approach I adopted
- **Pinia** - State management I used

## 🚀 How to Run My Project

Want to try out my warehouse system? Here's how to get it running:

### Prerequisites I Recommend
- Go 1.21+ (what I used for development)
- Node.js 18+ (for the frontend)
- Docker & Docker Compose (makes everything easier!)
- PostgreSQL (or use Docker)

### Getting Started with My Backend
```bash
cd Warehouse-Test/Backend

# Copy my environment template
cp .env.example .env

# Install dependencies (if any)
go mod tidy

# Start all services with Docker (my preferred way)
docker-compose up -d

# Or run individual services manually
make run-gateway
make run-user-service
# ... and so on
```

### Running My Frontend
```bash
cd Warehouse-Test/Frontend

# Install the packages I chose
npm install

# Start my development server
npm run dev

# Visit http://localhost:5173 to see my work!
```

## ✨ Features I Implemented

### What I Built (Core Features)
- 🔐 **User Authentication** - JWT-based system I designed
- 👥 **User Management** - Registration, profiles, role management
- 📦 **Product Management** - CRUD operations for inventory
- 🏪 **Merchant System** - Multi-tenant merchant support
- 📊 **Inventory Tracking** - Real-time stock management
- 💳 **Transaction Processing** - Order and payment handling
- 📧 **Notifications** - Email system I integrated
- 🔍 **Search & Filtering** - Product discovery features

### Technical Features I'm Proud Of
- 🏗️ **Microservices Architecture** - Scalable service design
- 🐳 **Docker Containerization** - Easy deployment setup
- 📊 **Database Design** - Efficient PostgreSQL schemas
- ⚡ **Redis Caching** - Performance optimization
- 🔄 **Message Queues** - Asynchronous processing with RabbitMQ
- 🛡️ **Security** - JWT authentication, input validation
- 📱 **Responsive Design** - Mobile-friendly interface
- 🧪 **API Testing** - Postman collections I created

## 🔧 My Configuration Setup

### Environment Variables I Use
I've set up environment files for easy configuration:

**Backend (.env)**
```env
# Database settings I configured
DB_HOST=localhost
DB_PORT=5432
DB_USER=warehouse_user
DB_PASSWORD=your_password
DB_NAME=warehouse_db

# JWT secret I generated
JWT_SECRET=your-super-secret-jwt-key

# Redis configuration I set up
REDIS_HOST=localhost
REDIS_PORT=6379

# Email service I integrated
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASS=your-app-password
```

**Frontend (.env)**
```env
# API endpoints I configured
VITE_API_BASE_URL=http://localhost:8080
VITE_APP_NAME=My Warehouse System
```

## 📚 What I Learned & API Documentation

### My Learning Journey
This project taught me so much about:
- Building microservices from scratch
- Implementing proper authentication flows
- Database design and optimization
- Frontend state management
- Docker containerization
- API design principles

### API Collections I Created
I've documented all my APIs in Postman collections:
- `BWA Warehouse.postman_collection.json` - My main API collection
- `docs/BWA_Warehouse_API.postman_collection.json` - Detailed documentation

Import these into Postman to test all the endpoints I built!

## 🧪 Testing My Work

### Backend Testing
```bash
cd Warehouse-Test/Backend
# Run tests I wrote
go test ./...

# Test specific service
go test ./user-service/...
```

### Frontend Testing  
```bash
cd Warehouse-Test/Frontend
# Run my test suite
npm run test

# Run tests in watch mode
npm run test:watch
```

## 🚀 How I Deploy This

### My Docker Deployment
```bash
# Build and run everything
docker-compose up --build

# Run in production mode
docker-compose -f docker-compose.prod.yml up -d
```

### Manual Deployment Steps I Follow
1. Set up PostgreSQL database
2. Configure environment variables
3. Build and deploy each microservice
4. Build and serve the frontend
5. Set up reverse proxy (nginx)

## 🔒 Security Measures I Implemented

- **JWT Authentication** - Secure token-based auth
- **Input Validation** - Sanitized all user inputs
- **Rate Limiting** - Prevented API abuse
- **CORS Configuration** - Proper cross-origin setup
- **Environment Variables** - No hardcoded secrets
- **Database Security** - Parameterized queries

## 🤝 Want to Contribute?

I'd love to collaborate on this project! Here's how you can help:

1. **Fork** my repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Commit** your changes (`git commit -m 'Add some amazing feature'`)
4. **Push** to the branch (`git push origin feature/amazing-feature`)
5. **Open** a Pull Request

### Development Guidelines I Follow
- Write clean, documented code
- Follow Go and Vue.js best practices
- Add tests for new features
- Update documentation as needed

## 📝 My Project Notes

This warehouse management system represents months of learning and development. It started as a way to understand microservices architecture and evolved into a comprehensive business application.

**What makes me proud:**
- Clean, scalable architecture
- Comprehensive feature set
- Modern tech stack
- Proper documentation
- Real-world applicability

**Future improvements I'm planning:**
- GraphQL API integration
- Real-time dashboard
- Mobile app development
- Advanced analytics
- Kubernetes deployment

---

**Built with ❤️ by me** | Feel free to ⭐ if you find this project interesting!

## 🆘 Support

For support and questions:
- Check the documentation in each service's README
- Review API documentation
- Check logs for debugging information

## 🔄 Development Workflow

1. **Setup**: Clone repo and install dependencies
2. **Development**: Use mock server for frontend development
3. **Testing**: Run tests before committing
4. **Integration**: Test with full backend stack
5. **Deployment**: Use Docker for production deployment

---

**Note**: This is a comprehensive warehouse management system designed for scalability and maintainability. Each component can be developed and deployed independently.