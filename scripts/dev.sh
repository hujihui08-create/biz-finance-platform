#!/bin/bash
# ==========================================
# Biz Finance Platform - Development Environment Startup Script
# ==========================================

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Docker is running
check_docker() {
    log_info "Checking Docker status..."
    if ! docker info > /dev/null 2>&1; then
        log_error "Docker is not running. Please start Docker first."
        exit 1
    fi
    log_success "Docker is running"
}

# Check if docker-compose is available
check_docker_compose() {
    log_info "Checking docker-compose..."
    if ! command -v docker-compose &> /dev/null; then
        log_error "docker-compose is not installed. Please install it first."
        exit 1
    fi
    log_success "docker-compose is available"
}

# Create .env file if not exists
setup_env() {
    if [ ! -f .env ]; then
        log_info "Creating .env file from .env.example..."
        cp .env.example .env
        log_success ".env file created"
    else
        log_info ".env file already exists"
    fi
}

# Start infrastructure services
start_infra() {
    log_info "Starting infrastructure services (PostgreSQL, Redis, MinIO, RabbitMQ)..."
    docker-compose up -d postgres redis minio rabbitmq
    log_success "Infrastructure services started"
}

# Wait for services to be healthy
wait_for_services() {
    log_info "Waiting for services to be healthy..."
    
    # Wait for PostgreSQL
    log_info "Waiting for PostgreSQL..."
    until docker-compose exec -T postgres pg_isready -U postgres -d biz_finance > /dev/null 2>&1; do
        sleep 1
    done
    log_success "PostgreSQL is ready"
    
    # Wait for Redis
    log_info "Waiting for Redis..."
    until docker-compose exec -T redis redis-cli ping > /dev/null 2>&1; do
        sleep 1
    done
    log_success "Redis is ready"
    
    # Wait for MinIO
    log_info "Waiting for MinIO..."
    until curl -f http://localhost:9000/minio/health/live > /dev/null 2>&1; do
        sleep 1
    done
    log_success "MinIO is ready"
    
    # Wait for RabbitMQ
    log_info "Waiting for RabbitMQ..."
    until curl -f http://localhost:15672 > /dev/null 2>&1; do
        sleep 1
    done
    log_success "RabbitMQ is ready"
}

# Run database migrations
run_migrations() {
    log_info "Running database migrations..."
    if command -v migrate &> /dev/null; then
        migrate -path ./migrations -database "postgres://postgres:postgres123@localhost:5432/biz_finance?sslmode=disable" up
        log_success "Migrations completed"
    else
        log_warning "golang-migrate not installed. Skipping migrations."
    fi
}

# Print service URLs
print_info() {
    echo ""
    echo -e "${GREEN}==========================================${NC}"
    echo -e "${GREEN}  Development Environment is Ready!       ${NC}"
    echo -e "${GREEN}==========================================${NC}"
    echo ""
    echo -e "${BLUE}Service URLs:${NC}"
    echo -e "  PostgreSQL:    ${YELLOW}localhost:5432${NC} (Database: biz_finance)"
    echo -e "  Redis:         ${YELLOW}localhost:6379${NC}"
    echo -e "  MinIO API:     ${YELLOW}localhost:9000${NC}"
    echo -e "  MinIO Console: ${YELLOW}http://localhost:9001${NC} (minioadmin / minioadmin123)"
    echo -e "  RabbitMQ:      ${YELLOW}localhost:5672${NC}"
    echo -e "  RabbitMQ Mgmt: ${YELLOW}http://localhost:15672${NC} (guest / guest)"
    echo ""
    echo -e "${BLUE}Commands:${NC}"
    echo -e "  View logs:     ${YELLOW}docker-compose logs -f${NC}"
    echo -e "  Stop services: ${YELLOW}docker-compose down${NC}"
    echo -e "  Run backend:   ${YELLOW}go run ./cmd/server${NC}"
    echo ""
}

# Main execution
main() {
    echo -e "${GREEN}==========================================${NC}"
    echo -e "${GREEN}  Biz Finance Platform - Dev Environment  ${NC}"
    echo -e "${GREEN}==========================================${NC}"
    echo ""
    
    check_docker
    check_docker_compose
    setup_env
    start_infra
    wait_for_services
    run_migrations
    print_info
}

# Handle script interruption
trap 'log_error "Script interrupted"; exit 1' INT TERM

# Run main function
main
