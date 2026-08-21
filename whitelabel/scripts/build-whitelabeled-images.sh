#!/bin/bash

# HiTechCloud vCWAF - Build Whitelabeled Docker Images
# This script builds Docker images from whitelabeled tarballs

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

print_status() { echo -e "${BLUE}[INFO]${NC} $1"; }
print_success() { echo -e "${GREEN}[SUCCESS]${NC} $1"; }
print_error() { echo -e "${RED}[ERROR]${NC} $1"; }

IMAGES_DIR="/data/HiTechCloud_vCWAF/whitelabel/images"
DOCKER_PREFIX="hitechcloudvn/vcwaf"

# List of images to build
IMAGES=(
    "mgt"
    "detector"
    "fvm"
    "luigi"
    "chaos"
    "tengine"
    "postgres"
)

print_status "Building whitelabeled Docker images..."

for image in "${IMAGES[@]}"; do
    print_status "Building ${image}..."
    
    # Check if whitelabeled tar exists
    tar_file="${IMAGES_DIR}/${image}-whitelabeled.tar"
    if [ ! -f "$tar_file" ]; then
        print_error "Whitelabeled tar not found: ${tar_file}"
        continue
    fi
    
    # Create temporary Dockerfile
    dockerfile=$(mktemp)
    cat > "$dockerfile" << DOCKERFILE
FROM scratch
ADD ${image}-whitelabeled.tar /
DOCKERFILE
    
    # Build Docker image
    docker build -t "${DOCKER_PREFIX}-${image}:latest" \
        -f "$dockerfile" \
        "$IMAGES_DIR"
    
    if [ $? -eq 0 ]; then
        print_success "Built ${DOCKER_PREFIX}-${image}:latest"
    else
        print_error "Failed to build ${image}"
    fi
    
    # Cleanup
    rm -f "$dockerfile"
done

print_success "All images built successfully!"
print_status "Images:"
docker images | grep "${DOCKER_PREFIX}"
