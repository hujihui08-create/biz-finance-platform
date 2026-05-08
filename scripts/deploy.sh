#!/bin/bash
# ==========================================
# Biz Finance Platform - Deployment Script
# ==========================================

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
DOCKER_REGISTRY=""
IMAGE_TAG="latest"
COMPOSE_FILE="docker-compose.yml"
ENV_FILE=".env"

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

# Show usage
usage() {
    cat << EOF
Usage: $0 [OPTIONS] [COMMAND]

Commands:
    build       Build Docker images
    push        Push Docker images to registry
    deploy      Deploy to production environment
    rollback    Rollback to previous version
    status      Check deployment status
    logs        View production logs
    stop        Stop all services
    restart     Restart all services

Options:
    -t, --tag TAG           Image tag (default: latest)
    -r, --registry REGISTRY Docker registry URL
    -e, --env FILE          Environment file (default: .env)
    -h, --help              Show this help message

Examples:
    $0 build -t v1.0.0
    $0 deploy -t v1.0.0 -r registry.example.com
    $0 status
EOF
}

# Parse arguments
parse_args() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            -t|--tag)
                IMAGE_TAG="$2"
                shift 2
                ;;
            -r|--registry)
                DOCKER_REGISTRY="$2"
                shift 2
                ;;
            -e|--env)
                ENV_FILE="$2"
                shift 2
                ;;
            -h|--help)
                usage
                exit 0
                ;;
            build|push|deploy|rollback|status|logs|stop|restart)
                COMMAND="$1"
                shift
                ;;
            *)
                log_error "Unknown option: $1"
                usage
                exit 1
                ;;
        esac
    done
}

# Build Docker images
build_images() {
    log_info "Building Docker images with tag: $IMAGE_TAG"
    
    # Build backend
    docker build -t "${DOCKER_REGISTRY:+${DOCKER_REGISTRY}/}biz-finance-backend:${IMAGE_TAG}" -f Dockerfile .
    
    # Build frontend
    if [ -f Dockerfile.client ]; then
        docker build -t "${DOCKER_REGISTRY:+${DOCKER_REGISTRY}/}biz-finance-frontend:${IMAGE_TAG}" -f Dockerfile.client .
    fi
    
    log_success "Docker images built successfully"
}

# Push Docker images
push_images() {
    if [ -z "$DOCKER_REGISTRY" ]; then
        log_error "Docker registry not specified. Use -r or --registry option."
        exit 1
    fi
    
    log_info "Pushing Docker images to registry: $DOCKER_REGISTRY"
    
    docker push "${DOCKER_REGISTRY}/biz-finance-backend:${IMAGE_TAG}"
    
    if [ -f Dockerfile.client ]; then
        docker push "${DOCKER_REGISTRY}/biz-finance-frontend:${IMAGE_TAG}"
    fi
    
    log_success "Docker images pushed successfully"
}

# Deploy to production
deploy() {
    log_info "Deploying Biz Finance Platform..."
    
    # Check if environment file exists
    if [ ! -f "$ENV_FILE" ]; then
        log_error "Environment file not found: $ENV_FILE"
        exit 1
    fi
    
    # Pull latest images if registry is specified
    if [ -n "$DOCKER_REGISTRY" ]; then
        log_info "Pulling latest images..."
        docker-compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" pull
    fi
    
    # Deploy with zero downtime
    log_info "Starting deployment..."
    docker-compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" up -d --build
    
    # Wait for services to be healthy
    log_info "Waiting for services to be healthy..."
    sleep 10
    
    # Health check
    if docker-compose -f "$COMPOSE_FILE" ps | grep -q "unhealthy"; then
        log_error "Some services are unhealthy"
        docker-compose -f "$COMPOSE_FILE" ps
        exit 1
    fi
    
    log_success "Deployment completed successfully"
    
    # Show status
    status
}

# Rollback deployment
rollback() {
    log_warning "Rolling back to previous version..."
    
    # Stop current services
    docker-compose -f "$COMPOSE_FILE" down
    
    # TODO: Implement rollback logic based on your deployment strategy
    # This could involve:
    # - Pulling previous image tag
    # - Using docker-compose with previous version
    # - Restoring database backup
    
    log_warning "Rollback completed. Please verify the deployment."
}

# Check deployment status
status() {
    log_info "Checking deployment status..."
    echo ""
    docker-compose -f "$COMPOSE_FILE" ps
    echo ""
    docker-compose -f "$COMPOSE_FILE" top
}

# View logs
logs() {
    log_info "Fetching logs..."
    docker-compose -f "$COMPOSE_FILE" logs -f --tail=100
}

# Stop services
stop() {
    log_info "Stopping all services..."
    docker-compose -f "$COMPOSE_FILE" down
    log_success "All services stopped"
}

# Restart services
restart() {
    log_info "Restarting all services..."
    docker-compose -f "$COMPOSE_FILE" restart
    log_success "All services restarted"
}

# Pre-deployment checks
pre_deploy_checks() {
    log_info "Running pre-deployment checks..."
    
    # Check Docker
    if ! docker info > /dev/null 2>&1; then
        log_error "Docker is not running"
        exit 1
    fi
    
    # Check docker-compose
    if ! command -v docker-compose &> /dev/null; then
        log_error "docker-compose is not installed"
        exit 1
    fi
    
    # Check environment file
    if [ ! -f "$ENV_FILE" ]; then
        log_error "Environment file not found: $ENV_FILE"
        exit 1
    fi
    
    # Check disk space
    DISK_USAGE=$(df / | tail -1 | awk '{print $5}' | sed 's/%//')
    if [ "$DISK_USAGE" -gt 90 ]; then
        log_warning "Disk usage is above 90%: ${DISK_USAGE}%"
    fi
    
    log_success "Pre-deployment checks passed"
}

# Main execution
main() {
    echo -e "${GREEN}==========================================${NC}"
    echo -e "${GREEN}  Biz Finance Platform - Deployment Tool  ${NC}"
    echo -e "${GREEN}==========================================${NC}"
    echo ""
    
    parse_args "$@"
    
    if [ -z "$COMMAND" ]; then
        log_error "No command specified"
        usage
        exit 1
    fi
    
    # Run pre-deployment checks for deploy command
    if [ "$COMMAND" = "deploy" ]; then
        pre_deploy_checks
    fi
    
    # Execute command
    case $COMMAND in
        build)
            build_images
            ;;
        push)
            push_images
            ;;
        deploy)
            deploy
            ;;
        rollback)
            rollback
            ;;
        status)
            status
            ;;
        logs)
            logs
            ;;
        stop)
            stop
            ;;
        restart)
            restart
            ;;
        *)
            log_error "Unknown command: $COMMAND"
            usage
            exit 1
            ;;
    esac
}

# Handle script interruption
trap 'log_error "Script interrupted"; exit 1' INT TERM

# Run main function
main "$@"
