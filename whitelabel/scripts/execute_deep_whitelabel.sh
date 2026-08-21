#!/bin/bash

# HiTechCloud vCWAF - Execute Deep Whitelabel
# This script executes the deep whitelabeling process

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Print colored output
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

# Configuration
WORKSPACE="/data/HiTechCloud_vCWAF"
DOCKER_EXPORTS="/data/docker-exports"
OUTPUT_DIR="/data/HiTechCloud_vCWAF/whitelabel/output"
SCRIPTS_DIR="/data/HiTechCloud_vCWAF/whitelabel/scripts"

# Check prerequisites
check_prerequisites() {
    print_status "Checking prerequisites..."
    
    # Check Python
    if ! command -v python3 &> /dev/null; then
        print_error "Python3 is not installed"
        exit 1
    fi
    
    # Check Docker
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed"
        exit 1
    fi
    
    # Check workspace
    if [ ! -d "$WORKSPACE" ]; then
        print_error "Workspace directory not found: $WORKSPACE"
        exit 1
    fi
    
    # Check Docker exports
    if [ ! -d "$DOCKER_EXPORTS" ]; then
        print_error "Docker exports directory not found: $DOCKER_EXPORTS"
        exit 1
    fi
    
    # Check scripts
    if [ ! -f "$SCRIPTS_DIR/deep_whitelabel.py" ]; then
        print_error "Deep whitelabel script not found"
        exit 1
    fi
    
    print_success "Prerequisites check passed"
}

# Create output directory
create_output_dir() {
    print_status "Creating output directory..."
    
    mkdir -p "$OUTPUT_DIR"
    mkdir -p "$OUTPUT_DIR/images"
    mkdir -p "$OUTPUT_DIR/logs"
    
    print_success "Output directory created"
}

# Execute deep whitelabel
execute_deep_whitelabel() {
    print_status "Executing deep whitelabel..."
    
    cd "$WORKSPACE"
    
    # Run deep whitelabel script
    python3 "$SCRIPTS_DIR/deep_whitelabel.py" \
        --workspace "$WORKSPACE" \
        --docker-exports "$DOCKER_EXPORTS" \
        --output "$OUTPUT_DIR" \
        2>&1 | tee "$OUTPUT_DIR/logs/deep_whitelabel.log"
    
    # Check exit code
    if [ ${PIPESTATUS[0]} -ne 0 ]; then
        print_error "Deep whitelabel failed"
        exit 1
    fi
    
    print_success "Deep whitelabel completed"
}

# Rebuild Docker images
rebuild_docker_images() {
    print_status "Rebuilding Docker images..."
    
    cd "$WORKSPACE"
    
    # List of images to rebuild
    images=(
        "mgt"
        "detector"
        "fvm"
        "luigi"
        "chaos"
        "tengine"
        "postgres"
        "redis"
    )
    
    for image in "${images[@]}"; do
        print_status "Rebuilding $image..."
        
        # Check if patched image exists
        patched_image="$OUTPUT_DIR/images/${image}-whitelabeled.tar"
        if [ ! -f "$patched_image" ]; then
            print_warning "Patched image not found: $patched_image"
            continue
        fi
        
        # Create Dockerfile for patched image
        dockerfile="$OUTPUT_DIR/images/Dockerfile.${image}"
        cat > "$dockerfile" << EOF
FROM scratch
ADD ${image}-whitelabeled.tar /
EOF
        
        # Build Docker image
        docker build -t "hitechcloudvn/vcwaf-${image}:latest" \
            -f "$dockerfile" \
            "$OUTPUT_DIR/images"
        
        if [ $? -eq 0 ]; then
            print_success "Built $image"
        else
            print_error "Failed to build $image"
        fi
    done
    
    print_success "Docker images rebuilt"
}

# Push images to Docker Hub
push_images() {
    print_status "Pushing images to Docker Hub..."
    
    # Login to Docker Hub
    docker login -u hitechcloudvn
    
    # List of images to push
    images=(
        "mgt"
        "detector"
        "fvm"
        "luigi"
        "chaos"
        "tengine"
        "postgres"
        "redis"
    )
    
    for image in "${images[@]}"; do
        print_status "Pushing $image..."
        
        # Push image
        docker push "hitechcloudvn/vcwaf-${image}:latest"
        
        if [ $? -eq 0 ]; then
            print_success "Pushed $image"
        else
            print_error "Failed to push $image"
        fi
    done
    
    print_success "Images pushed to Docker Hub"
}

# Create deployment package
create_deployment_package() {
    print_status "Creating deployment package..."
    
    cd "$WORKSPACE"
    
    # Create deployment directory
    deployment_dir="$OUTPUT_DIR/deployment"
    mkdir -p "$deployment_dir"
    
    # Copy whitelabel files
    cp -r whitelabel/* "$deployment_dir/"
    
    # Copy Docker Compose files
    cp compose.yaml "$deployment_dir/"
    cp compose.dev.yaml "$deployment_dir/"
    
    # Copy environment file
    cp whitelabel/.env.example "$deployment_dir/.env"
    
    # Create deployment archive
    tar -czf "$OUTPUT_DIR/hitechcloud-vcwaf-whitelabel.tar.gz" \
        -C "$OUTPUT_DIR" deployment
    
    print_success "Deployment package created"
}

# Generate deployment instructions
generate_instructions() {
    print_status "Generating deployment instructions..."
    
    cat > "$OUTPUT_DIR/DEPLOYMENT_INSTRUCTIONS.md" << 'EOF'
# HiTechCloud vCWAF - Whitelabeled Deployment Instructions

## Overview

This package contains the whitelabeled version of SafeLine CE, rebranded as HiTechCloud vCWAF.

## Prerequisites

- Docker 20.10+
- Docker Compose 2.0+
- 4GB+ RAM
- 20GB+ disk space

## Deployment Steps

### 1. Extract Package

```bash
tar -xzf hitechcloud-vcwaf-whitelabel.tar.gz
cd deployment
```

### 2. Configure Environment

Edit the `.env` file with your configuration:

```bash
nano .env
```

Key settings:
- `POSTGRES_PASSWORD`: Database password
- `REDIS_PASSWORD`: Redis password
- `DOMAIN`: Your domain name
- `SSL_CERT_PATH`: Path to SSL certificate
- `SSL_KEY_PATH`: Path to SSL private key

### 3. Start Services

```bash
docker compose up -d
```

### 4. Verify Deployment

```bash
docker compose ps
docker compose logs -f
```

### 5. Access Web Interface

Open your browser and navigate to:
- https://your-domain:9443

Default credentials:
- Username: admin
- Password: changeme

## Service Ports

| Service | Port | Description |
|---------|------|-------------|
| Web UI | 9443 | HTTPS Web Interface |
| HTTP | 80 | HTTP Traffic |
| HTTPS | 443 | HTTPS Traffic |
| API | 18630 | Management API |
| Detector | 18640 | Detection Engine |
| FVM | 18650 | FVM Service |
| Luigi | 18660 | Luigi Service |
| Chaos | 18670 | Chaos Service |
| Tengine | 18680 | Tengine Service |
| PostgreSQL | 5432 | Database |
| Redis | 6379 | Cache |

## Troubleshooting

### Check Service Status

```bash
docker compose ps
```

### View Logs

```bash
docker compose logs -f [service_name]
```

### Restart Services

```bash
docker compose restart
```

### Stop Services

```bash
docker compose down
```

## Support

For support, contact: support@hitechcloud.vn

## License

HiTechCloud vCWAF - Enterprise Web Application Firewall
EOF
    
    print_success "Deployment instructions generated"
}

# Main function
main() {
    echo "=============================================="
    echo "HiTechCloud vCWAF - Deep Whitelabel Execution"
    echo "=============================================="
    echo ""
    
    # Check prerequisites
    check_prerequisites
    
    # Create output directory
    create_output_dir
    
    # Execute deep whitelabel
    execute_deep_whitelabel
    
    # Rebuild Docker images
    rebuild_docker_images
    
    # Push images to Docker Hub
    push_images
    
    # Create deployment package
    create_deployment_package
    
    # Generate instructions
    generate_instructions
    
    echo ""
    echo "=============================================="
    echo "Deep Whitelabel Completed Successfully!"
    echo "=============================================="
    echo ""
    echo "Output directory: $OUTPUT_DIR"
    echo "Deployment package: $OUTPUT_DIR/hitechcloud-vcwaf-whitelabel.tar.gz"
    echo "Instructions: $OUTPUT_DIR/DEPLOYMENT_INSTRUCTIONS.md"
    echo ""
}

# Run main function
main "$@"
