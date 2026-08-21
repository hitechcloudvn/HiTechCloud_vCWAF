#!/bin/bash

# HiTechCloud vCWAF - Deploy Whitelabeled System
# This script deploys the complete whitelabeled WAF system

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "${SCRIPT_DIR}")"
ENV_FILE="${PROJECT_DIR}/.env"
COMPOSE_FILE="${PROJECT_DIR}/docker-compose.whitelabel.yaml"

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check prerequisites
check_prerequisites() {
    print_status "Checking prerequisites..."
    
    # Check if Docker is installed
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed. Please install Docker and try again."
        exit 1
    fi
    
    # Check if Docker Compose is installed
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is not installed. Please install Docker Compose and try again."
        exit 1
    fi
    
    # Check if Docker is running
    if ! docker info >/dev/null 2>&1; then
        print_error "Docker is not running. Please start Docker and try again."
        exit 1
    fi
    
    print_success "Prerequisites check passed"
}

# Function to create environment file
create_env_file() {
    print_status "Creating environment file..."
    
    if [ -f "${ENV_FILE}" ]; then
        print_warning "Environment file already exists: ${ENV_FILE}"
        read -p "Do you want to overwrite it? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_status "Keeping existing environment file"
            return
        fi
    fi
    
    # Copy example environment file
    cp "${PROJECT_DIR}/.env.example" "${ENV_FILE}"
    
    # Generate random secrets
    JWT_SECRET=$(openssl rand -hex 32)
    ENCRYPTION_KEY=$(openssl rand -hex 32)
    POSTGRES_PASSWORD=$(openssl rand -hex 16)
    REDIS_PASSWORD=$(openssl rand -hex 16)
    
    # Update environment file with generated secrets
    sed -i "s|hitechcloud_jwt_secret_key_change_me_to_random_string|${JWT_SECRET}|g" "${ENV_FILE}"
    sed -i "s|hitechcloud_encryption_key_change_me_to_random_string|${ENCRYPTION_KEY}|g" "${ENV_FILE}"
    sed -i "s|hitechcloud_secure_password_change_me|${POSTGRES_PASSWORD}|g" "${ENV_FILE}"
    sed -i "s|hitechcloud_redis_password_change_me|${REDIS_PASSWORD}|g" "${ENV_FILE}"
    
    print_success "Environment file created: ${ENV_FILE}"
    print_warning "Please review and update the environment file as needed"
}

# Function to create SSL certificates
create_ssl_certificates() {
    print_status "Creating SSL certificates..."
    
    local ssl_dir="${PROJECT_DIR}/ssl"
    mkdir -p "${ssl_dir}"
    
    if [ -f "${ssl_dir}/server.crt" ] && [ -f "${ssl_dir}/server.key" ]; then
        print_warning "SSL certificates already exist"
        read -p "Do you want to regenerate them? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_status "Keeping existing SSL certificates"
            return
        fi
    fi
    
    # Generate self-signed certificate
    openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
        -keyout "${ssl_dir}/server.key" \
        -out "${ssl_dir}/server.crt" \
        -subj "/C=VN/ST=Ho Chi Minh/L=Ho Chi Minh/O=HiTechCloud/OU=IT/CN=waf.hitechcloud.vn"
    
    # Set permissions
    chmod 600 "${ssl_dir}/server.key"
    chmod 644 "${ssl_dir}/server.crt"
    
    print_success "SSL certificates created"
}

# Function to create necessary directories
create_directories() {
    print_status "Creating necessary directories..."
    
    local dirs=(
        "config/mgt"
        "config/detector"
        "config/luigi"
        "config/chaos"
        "config/fvm"
        "config/nginx"
        "migrations"
        "logs"
        "backups"
    )
    
    for dir in "${dirs[@]}"; do
        mkdir -p "${PROJECT_DIR}/${dir}"
    done
    
    print_success "Directories created"
}

# Function to copy configuration files
copy_configurations() {
    print_status "Copying configuration files..."
    
    # Copy detector configuration
    cp "${PROJECT_DIR}/whitelabel/config/detector.yml" "${PROJECT_DIR}/config/detector/snserver.yml"
    
    # Copy nginx configuration
    cp "${PROJECT_DIR}/whitelabel/config/nginx.conf" "${PROJECT_DIR}/config/nginx/nginx.conf"
    
    print_success "Configuration files copied"
}

# Function to pull Docker images
pull_images() {
    print_status "Pulling Docker images..."
    
    # Pull base images
    docker pull postgres:15-alpine
    docker pull redis:7-alpine
    docker pull nginx:alpine
    
    print_success "Docker images pulled"
}

# Function to build custom images
build_images() {
    print_status "Building custom Docker images..."
    
    # Run build script
    "${SCRIPT_DIR}/build-images.sh"
    
    print_success "Custom Docker images built"
}

# Function to start services
start_services() {
    print_status "Starting services..."
    
    # Start services
    docker-compose -f "${COMPOSE_FILE}" --env-file "${ENV_FILE}" up -d
    
    print_success "Services started"
}

# Function to wait for services
wait_for_services() {
    print_status "Waiting for services to be ready..."
    
    local services=(
        "hitechcloud-postgres"
        "hitechcloud-redis"
        "hitechcloud-mgt"
        "hitechcloud-detector"
        "hitechcloud-luigi"
        "hitechcloud-chaos"
        "hitechcloud-tengine"
        "hitechcloud-fvm"
        "hitechcloud-extended"
        "hitechcloud-proxy"
    )
    
    for service in "${services[@]}"; do
        print_status "Waiting for ${service}..."
        
        local max_attempts=30
        local attempt=1
        
        while [ $attempt -le $max_attempts ]; do
            if docker-compose -f "${COMPOSE_FILE}" ps "${service}" | grep -q "Up"; then
                print_success "${service} is ready"
                break
            fi
            
            if [ $attempt -eq $max_attempts ]; then
                print_error "${service} failed to start"
                return 1
            fi
            
            sleep 2
            attempt=$((attempt + 1))
        done
    done
    
    print_success "All services are ready"
}

# Function to run health checks
run_health_checks() {
    print_status "Running health checks..."
    
    local endpoints=(
        "http://localhost:1443/api/v1/health"
        "http://localhost:8001/health"
        "http://localhost:8888/health"
        "http://localhost:8443/health"
        "http://localhost:8080/health"
    )
    
    for endpoint in "${endpoints[@]}"; do
        print_status "Checking ${endpoint}..."
        
        if curl -f -s "${endpoint}" >/dev/null; then
            print_success "${endpoint} is healthy"
        else
            print_warning "${endpoint} is not responding"
        fi
    done
    
    print_success "Health checks completed"
}

# Function to display deployment information
display_info() {
    echo
    print_success "HiTechCloud vCWAF deployed successfully!"
    echo
    echo "Access Information:"
    echo "==================="
    echo "Management UI: https://waf.hitechcloud.vn"
    echo "API Endpoint: https://waf.hitechcloud.vn/api/v1"
    echo "Extended API: https://waf.hitechcloud.vn/api/v2/extended"
    echo
    echo "Default Credentials:"
    echo "==================="
    echo "Username: admin"
    echo "Password: admin (change immediately)"
    echo
    echo "Service Ports:"
    echo "==============="
    echo "Management (mgt): 1443"
    echo "Web Server (tengine): 80, 443"
    echo "Extended Service: 8443"
    echo "Reverse Proxy: 8080, 8443"
    echo
    echo "Useful Commands:"
    echo "================"
    echo "View logs: docker-compose -f ${COMPOSE_FILE} logs -f"
    echo "Stop services: docker-compose -f ${COMPOSE_FILE} down"
    echo "Restart services: docker-compose -f ${COMPOSE_FILE} restart"
    echo "View status: docker-compose -f ${COMPOSE_FILE} ps"
    echo
    echo "Configuration Files:"
    echo "==================="
    echo "Environment: ${ENV_FILE}"
    echo "Docker Compose: ${COMPOSE_FILE}"
    echo "SSL Certificates: ${PROJECT_DIR}/ssl/"
    echo
    print_warning "Please change the default password immediately!"
    echo
}

# Function to cleanup on error
cleanup() {
    print_error "Deployment failed. Cleaning up..."
    
    # Stop services
    docker-compose -f "${COMPOSE_FILE}" down 2>/dev/null || true
    
    # Remove containers
    docker rm -f hitechcloud-postgres hitechcloud-redis hitechcloud-mgt hitechcloud-detector hitechcloud-luigi hitechcloud-chaos hitechcloud-tengine hitechcloud-fvm hitechcloud-extended hitechcloud-proxy 2>/dev/null || true
    
    print_error "Cleanup completed. Please check the logs and try again."
    exit 1
}

# Main function
main() {
    print_status "Starting HiTechCloud vCWAF deployment..."
    echo
    
    # Set trap for cleanup on error
    trap cleanup ERR
    
    # Run deployment steps
    check_prerequisites
    create_env_file
    create_ssl_certificates
    create_directories
    copy_configurations
    pull_images
    build_images
    start_services
    wait_for_services
    run_health_checks
    display_info
    
    print_success "Deployment completed successfully!"
}

# Run main function
main "$@"
