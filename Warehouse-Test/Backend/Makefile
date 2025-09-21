# Warehouse Project Makefile
# Gunakan: make <target>

.PHONY: help setup build start stop restart logs status dev clean

# Default target
help:
	@echo "Warehouse Project - Available Commands:"
	@echo ""
	@echo "Setup & Build:"
	@echo "  setup     - Initial setup (check dependencies, create .env)"
	@echo "  build     - Build all Docker images"
	@echo ""
	@echo "Service Management:"
	@echo "  start     - Start all services"
	@echo "  stop      - Stop all services"
	@echo "  restart   - Restart all services"
	@echo "  status    - Show service status"
	@echo ""
	@echo "Development:"
	@echo "  dev       - Setup development environment (infrastructure only)"
	@echo ""
	@echo "Monitoring:"
	@echo "  logs      - Show logs for all services"
	@echo "  logs-api  - Show API Gateway logs"
	@echo "  logs-user - Show User Service logs"
	@echo "  logs-product - Show Product Service logs"
	@echo "  logs-merchant - Show Merchant Service logs"
	@echo "  logs-notification - Show Notification Service logs"
	@echo "  logs-transaction - Show Transaction Service logs"
	@echo "  logs-warehouse - Show Warehouse Service logs"
	@echo "  health    - Check service health"
	@echo ""
	@echo "Utilities:"
	@echo "  clean     - Remove all containers, networks, and volumes"
	@echo "  help      - Show this help message"

# Setup commands
setup:
	@echo "Running initial setup..."
	@./scripts/docker-setup.sh setup

# Build commands
build:
	@echo "Building all services..."
	docker-compose build

# Service management commands
start:
	@echo "Starting all services..."
	docker-compose up -d
	@echo "Services started. Use 'make status' to check status."

stop:
	@echo "Stopping all services..."
	docker-compose down

restart:
	@echo "Restarting all services..."
	docker-compose restart

status:
	@echo "Service status:"
	docker-compose ps

# Development environment
dev:
	@echo "Setting up development environment..."
	docker-compose up -d user_db product_db transaction_db merchant_db notification_db warehouse_db redis rabbitmq
	@echo "Development environment ready!"
	@echo "Infrastructure services running on:"
	@echo "  - User DB: localhost:5432"
	@echo "  - Product DB: localhost:5433"
	@echo "  - Transaction DB: localhost:5434"
	@echo "  - Merchant DB: localhost:5435"
	@echo "  - Notification DB: localhost:5436"
	@echo "  - Warehouse DB: localhost:5437"
	@echo "  - Redis: localhost:6379"
	@echo "  - RabbitMQ: localhost:5672"
	@echo "  - RabbitMQ Management: http://localhost:15672"

# Monitoring commands
logs:
	@echo "Showing logs for all services..."
	docker-compose logs -f

# Service-specific log commands
logs-api:
	@echo "Showing API Gateway logs..."
	docker-compose logs -f api-gateway

logs-user:
	@echo "Showing User Service logs..."
	docker-compose logs -f user-service

logs-product:
	@echo "Showing Product Service logs..."
	docker-compose logs -f product-service

logs-merchant:
	@echo "Showing Merchant Service logs..."
	docker-compose logs -f merchant-service

logs-notification:
	@echo "Showing Notification Service logs..."
	docker-compose logs -f notification-service

logs-transaction:
	@echo "Showing Transaction Service logs..."
	docker-compose logs -f transaction-service

logs-warehouse:
	@echo "Showing Warehouse Service logs..."
	docker-compose logs -f warehouse-service

# Health check
health:
	@echo "Checking service health..."
	@docker-compose ps
	@echo ""
	@echo "Testing API Gateway..."
	@curl -f http://localhost:8080/health || echo "API Gateway not responding"
	@echo ""
	@echo "Testing User Service..."
	@curl -f http://localhost:8081/health || echo "User Service not responding"
	@echo ""
	@echo "Testing Product Service..."
	@curl -f http://localhost:8082/health || echo "Product Service not responding"
	@echo ""
	@echo "Testing Merchant Service..."
	@curl -f http://localhost:8083/health || echo "Merchant Service not responding"
	@echo ""
	@echo "Testing Notification Service..."
	@curl -f http://localhost:8084/health || echo "Notification Service not responding"
	@echo ""
	@echo "Testing Transaction Service..."
	@curl -f http://localhost:8085/health || echo "Transaction Service not responding"
	@echo ""
	@echo "Testing Warehouse Service..."
	@curl -f http://localhost:8086/health || echo "Warehouse Service not responding"

# Utility commands
clean:
	@echo "Cleaning up all containers, networks, and volumes..."
	docker-compose down -v --rmi all
	@echo "Cleanup completed."

# Database commands
db-backup:
	@echo "Creating database backups..."
	@echo "Backing up User DB..."
	docker-compose exec user_db pg_dump -U postgres warehouse_user_db > backup_user_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "Backing up Product DB..."
	docker-compose exec product_db pg_dump -U postgres warehouse_product_db > backup_product_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "Backing up Transaction DB..."
	docker-compose exec transaction_db pg_dump -U postgres warehouse_transaction_db > backup_transaction_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "Backing up Merchant DB..."
	docker-compose exec merchant_db pg_dump -U postgres warehouse_merchant_db > backup_merchant_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "Backing up Notification DB..."
	docker-compose exec notification_db pg_dump -U postgres warehouse_notification_db > backup_notification_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "Backing up Warehouse DB..."
	docker-compose exec warehouse_db pg_dump -U postgres warehouse_warehouse_db > backup_warehouse_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "All database backups created."

# Service-specific management commands
build-api:
	@echo "Building API Gateway..."
	docker-compose build api-gateway

build-user:
	@echo "Building User Service..."
	docker-compose build user-service

build-product:
	@echo "Building Product Service..."
	docker-compose build product-service

build-merchant:
	@echo "Building Merchant Service..."
	docker-compose build merchant-service

build-notification:
	@echo "Building Notification Service..."
	docker-compose build notification-service

build-transaction:
	@echo "Building Transaction Service..."
	docker-compose build transaction-service

build-warehouse:
	@echo "Building Warehouse Service..."
	docker-compose build warehouse-service

# Quick restart commands
restart-api:
	@echo "Restarting API Gateway..."
	docker-compose restart api-gateway

restart-user:
	@echo "Restarting User Service..."
	docker-compose restart user-service

restart-product:
	@echo "Restarting Product Service..."
	docker-compose restart product-service

restart-merchant:
	@echo "Restarting Merchant Service..."
	docker-compose restart merchant-service

restart-notification:
	@echo "Restarting Notification Service..."
	docker-compose restart notification-service

restart-transaction:
	@echo "Restarting Transaction Service..."
	docker-compose restart transaction-service

restart-warehouse:
	@echo "Restarting Warehouse Service..."
	docker-compose restart warehouse-service 