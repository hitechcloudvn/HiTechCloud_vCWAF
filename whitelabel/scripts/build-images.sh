#!/bin/bash

# HiTechCloud vCWAF - Build Whitelabeled Docker Images
# This script builds custom Docker images with HiTechCloud branding

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
REGISTRY=${REGISTRY:-hitechcloudvn}
TAG=${TAG:-latest}
BUILD_DATE=$(date -u +'%Y-%m-%dT%H:%M:%SZ')
VERSION=${VERSION:-1.0.0}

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

# Function to build image
build_image() {
    local image_name=$1
    local dockerfile=$2
    local context=$3
    
    print_status "Building ${image_name}..."
    
    if [ ! -f "${dockerfile}" ]; then
        print_error "Dockerfile not found: ${dockerfile}"
        return 1
    fi
    
    docker build \
        --build-arg BUILD_DATE="${BUILD_DATE}" \
        --build-arg VERSION="${VERSION}" \
        --build-arg REGISTRY="${REGISTRY}" \
        -t "${REGISTRY}/${image_name}:${TAG}" \
        -f "${dockerfile}" \
        "${context}"
    
    if [ $? -eq 0 ]; then
        print_success "Built ${image_name} successfully"
    else
        print_error "Failed to build ${image_name}"
        return 1
    fi
}

# Function to build mgt image
build_mgt() {
    print_status "Building mgt (management backend)..."
    
    # Create temporary directory for mgt build
    local build_dir="/tmp/hitechcloud-mgt-build"
    rm -rf "${build_dir}"
    mkdir -p "${build_dir}"
    
    # Copy mgt binary from existing image
    print_status "Extracting mgt binary from existing image..."
    docker create --name mgt-extract safeline-mgt:latest >/dev/null 2>&1 || true
    docker cp mgt-extract:/app/mgt "${build_dir}/mgt"
    docker rm mgt-extract >/dev/null 2>&1 || true
    
    # Copy whitelabeled frontend
    print_status "Copying whitelabeled frontend..."
    cp -r ../frontend/dist/* "${build_dir}/static/"
    
    # Copy configuration
    cp -r ../config/mgt "${build_dir}/config"
    
    # Create Dockerfile
    cat > "${build_dir}/Dockerfile" << 'EOF'
FROM alpine:3.19

# Install dependencies
RUN apk add --no-cache \
    curl \
    ca-certificates \
    tzdata \
    && rm -rf /var/cache/apk/*

# Create user
RUN addgroup -g 1000 -S mgt && \
    adduser -u 1000 -S mgt -G mgt

# Set working directory
WORKDIR /app

# Copy binary
COPY --chown=mgt:mgt mgt /app/mgt
RUN chmod +x /app/mgt

# Copy static files
COPY --chown=mgt:mgt static/ /app/static/

# Copy configuration
COPY --chown=mgt:mgt config/ /app/config/

# Create directories
RUN mkdir -p /app/data /app/cert /app/logs && \
    chown -R mgt:mgt /app

# Switch to non-root user
USER mgt

# Expose port
EXPOSE 1443

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:1443/api/v1/health || exit 1

# Start application
ENTRYPOINT ["/app/mgt"]
CMD ["serve"]
EOF
    
    # Build image
    build_image "hitechcloud-mgt" "${build_dir}/Dockerfile" "${build_dir}"
    
    # Cleanup
    rm -rf "${build_dir}"
}

# Function to build detector image
build_detector() {
    print_status "Building detector (detection engine)..."
    
    # Create temporary directory for detector build
    local build_dir="/tmp/hitechcloud-detector-build"
    rm -rf "${build_dir}"
    mkdir -p "${build_dir}"
    
    # Copy detector binary from existing image
    print_status "Extracting detector binary from existing image..."
    docker create --name detector-extract safeline-detector:latest >/dev/null 2>&1 || true
    docker cp detector-extract:/detector/snserver "${build_dir}/snserver"
    docker cp detector-extract:/detector/libfusion2.so "${build_dir}/libfusion2.so"
    docker cp detector-extract:/detector/GeoLite2-City.mmdb "${build_dir}/GeoLite2-City.mmdb"
    docker rm detector-extract >/dev/null 2>&1 || true
    
    # Copy whitelabeled configuration
    cp ../config/detector.yml "${build_dir}/snserver.yml"
    
    # Create Dockerfile
    cat > "${build_dir}/Dockerfile" << 'EOF'
FROM alpine:3.19

# Install dependencies
RUN apk add --no-cache \
    curl \
    ca-certificates \
    tzdata \
    lmdb \
    && rm -rf /var/cache/apk/*

# Create user
RUN addgroup -g 1000 -S detector && \
    adduser -u 1000 -S detector -G detector

# Set working directory
WORKDIR /detector

# Copy binaries
COPY --chown=detector:detector snserver /detector/snserver
COPY --chown=detector:detector libfusion2.so /detector/libfusion2.so
COPY --chown=detector:detector GeoLite2-City.mmdb /detector/GeoLite2-City.mmdb
RUN chmod +x /detector/snserver /detector/libfusion2.so

# Copy configuration
COPY --chown=detector:detector snserver.yml /detector/snserver.yml

# Create directories
RUN mkdir -p /detector/config /detector/data /logs/detector && \
    chown -R detector:detector /detector /logs/detector

# Switch to non-root user
USER detector

# Expose ports
EXPOSE 8000 8001

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8001/health || exit 1

# Start application
ENTRYPOINT ["/detector/snserver"]
EOF
    
    # Build image
    build_image "hitechcloud-detector" "${build_dir}/Dockerfile" "${build_dir}"
    
    # Cleanup
    rm -rf "${build_dir}"
}

# Function to build luigi image
build_luigi() {
    print_status "Building luigi (log processor)..."
    
    # Create temporary directory for luigi build
    local build_dir="/tmp/hitechcloud-luigi-build"
    rm -rf "${build_dir}"
    mkdir -p "${build_dir}"
    
    # Copy luigi binary from existing image
    print_status "Extracting luigi binary from existing image..."
    docker create --name luigi-extract safeline-luigi:latest >/dev/null 2>&1 || true
    docker cp luigi-extract:/app/luigi "${build_dir}/luigi"
    docker cp luigi-extract:/app/GeoLite2-City.mmdb "${build_dir}/GeoLite2-City.mmdb"
    docker rm luigi-extract >/dev/null 2>&1 || true
    
    # Create Dockerfile
    cat > "${build_dir}/Dockerfile" << 'EOF'
FROM alpine:3.19

# Install dependencies
RUN apk add --no-cache \
    curl \
    ca-certificates \
    tzdata \
    && rm -rf /var/cache/apk/*

# Create user
RUN addgroup -g 1000 -S luigi && \
    adduser -u 1000 -S luigi -G luigi

# Set working directory
WORKDIR /app

# Copy binaries
COPY --chown=luigi:luigi luigi /app/luigi
COPY --chown=luigi:luigi GeoLite2-City.mmdb /app/GeoLite2-City.mmdb
RUN chmod +x /app/luigi

# Create directories
RUN mkdir -p /app/data /app/logs /app/config && \
    chown -R luigi:luigi /app

# Switch to non-root user
USER luigi

# Expose port
EXPOSE 8888

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8888/health || exit 1

# Start application
ENTRYPOINT ["/app/luigi"]
EOF
    
    # Build image
    build_image "hitechcloud-luigi" "${build_dir}/Dockerfile" "${build_dir}"
    
    # Cleanup
    rm -rf "${build_dir}"
}

# Function to build chaos image
build_chaos() {
    print_status "Building chaos (challenge/auth server)..."
    
    # Create temporary directory for chaos build
    local build_dir="/tmp/hitechcloud-chaos-build"
    rm -rf "${build_dir}"
    mkdir -p "${build_dir}"
    
    # Copy chaos binaries from existing image
    print_status "Extracting chaos binaries from existing image..."
    docker create --name chaos-extract safeline-chaos:latest >/dev/null 2>&1 || true
    docker cp chaos-extract:/app/chaos-serve "${build_dir}/chaos-serve"
    docker cp chaos-extract:/app/waiting-serve "${build_dir}/waiting-serve"
    docker cp chaos-extract:/app/challenge-server "${build_dir}/challenge-server"
    docker cp chaos-extract:/app/auth-serve "${build_dir}/auth-serve"
    docker cp chaos-extract:/app/config.toml "${build_dir}/config.toml"
    docker cp chaos-extract:/app/waiting.yaml "${build_dir}/waiting.yaml"
    docker rm chaos-extract >/dev/null 2>&1 || true
    
    # Create Dockerfile
    cat > "${build_dir}/Dockerfile" << 'EOF'
FROM alpine:3.19

# Install dependencies
RUN apk add --no-cache \
    curl \
    ca-certificates \
    tzdata \
    && rm -rf /var/cache/apk/*

# Create user
RUN addgroup -g 1000 -S chaos && \
    adduser -u 1000 -S chaos -G chaos

# Set working directory
WORKDIR /app

# Copy binaries
COPY --chown=chaos:chaos chaos-serve /app/chaos-serve
COPY --chown=chaos:chaos waiting-serve /app/waiting-serve
COPY --chown=chaos:chaos challenge-server /app/challenge-server
COPY --chown=chaos:chaos auth-serve /app/auth-serve
RUN chmod +x /app/chaos-serve /app/waiting-serve /app/challenge-server /app/auth-serve

# Copy configuration
COPY --chown=chaos:chaos config.toml /app/config.toml
COPY --chown=chaos:chaos waiting.yaml /app/waiting.yaml

# Create directories
RUN mkdir -p /app/data /app/logs /app/config /app/workdir && \
    chown -R chaos:chaos /app

# Switch to non-root user
USER chaos

# Expose ports
EXPOSE 8888

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8888/health || exit 1

# Start application
ENTRYPOINT ["/app/chaos-serve"]
EOF
    
    # Build image
    build_image "hitechcloud-chaos" "${build_dir}/Dockerfile" "${build_dir}"
    
    # Cleanup
    rm -rf "${build_dir}"
}

# Function to build tengine image
build_tengine() {
    print_status "Building tengine (web server)..."
    
    # Create temporary directory for tengine build
    local build_dir="/tmp/hitechcloud-tengine-build"
    rm -rf "${build_dir}"
    mkdir -p "${build_dir}"
    
    # Copy tengine binary from existing image
    print_status "Extracting tengine binary from existing image..."
    docker create --name tengine-extract safeline-tengine:latest >/dev/null 2>&1 || true
    docker cp tengine-extract:/usr/sbin/nginx "${build_dir}/nginx"
    docker cp tengine-extract:/root/nginx/nginx.conf "${build_dir}/nginx.conf"
    docker rm tengine-extract >/dev/null 2>&1 || true
    
    # Copy whitelabeled configuration
    cp ../config/nginx.conf "${build_dir}/nginx.conf"
    
    # Create Dockerfile
    cat > "${build_dir}/Dockerfile" << 'EOF'
FROM alpine:3.19

# Install dependencies
RUN apk add --no-cache \
    curl \
    ca-certificates \
    tzdata \
    pcre \
    zlib \
    && rm -rf /var/cache/apk/*

# Create user
RUN addgroup -g 1000 -S nginx && \
    adduser -u 1000 -S nginx -G nginx

# Set working directory
WORKDIR /etc/nginx

# Copy binary
COPY --chown=nginx:nginx nginx /usr/sbin/nginx
RUN chmod +x /usr/sbin/nginx

# Copy configuration
COPY --chown=nginx:nginx nginx.conf /etc/nginx/nginx.conf

# Create directories
RUN mkdir -p /var/log/nginx /var/cache/nginx /var/run /etc/nginx/ssl && \
    chown -R nginx:nginx /var/log/nginx /var/cache/nginx /var/run /etc/nginx

# Switch to non-root user
USER nginx

# Expose ports
EXPOSE 80 443

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost/health || exit 1

# Start application
ENTRYPOINT ["/usr/sbin/nginx"]
CMD ["-g", "daemon off;"]
EOF
    
    # Build image
    build_image "hitechcloud-tengine" "${build_dir}/Dockerfile" "${build_dir}"
    
    # Cleanup
    rm -rf "${build_dir}"
}

# Function to build fvm image
build_fvm() {
    print_status "Building fvm (rule engine)..."
    
    # Create temporary directory for fvm build
    local build_dir="/tmp/hitechcloud-fvm-build"
    rm -rf "${build_dir}"
    mkdir -p "${build_dir}"
    
    # Copy fvm binary from existing image
    print_status "Extracting fvm binary from existing image..."
    docker create --name fvm-extract safeline-fvm:latest >/dev/null 2>&1 || true
    docker cp fvm-extract:/app/fvm "${build_dir}/fvm"
    docker cp fvm-extract:/usr/lib/libfusion.so "${build_dir}/libfusion.so"
    docker rm fvm-extract >/dev/null 2>&1 || true
    
    # Create Dockerfile
    cat > "${build_dir}/Dockerfile" << 'EOF'
FROM alpine:3.19

# Install dependencies
RUN apk add --no-cache \
    curl \
    ca-certificates \
    tzdata \
    && rm -rf /var/cache/apk/*

# Create user
RUN addgroup -g 1000 -S fvm && \
    adduser -u 1000 -S fvm -G fvm

# Set working directory
WORKDIR /app

# Copy binaries
COPY --chown=fvm:fvm fvm /app/fvm
COPY --chown=fvm:fvm libfusion.so /usr/lib/libfusion.so
RUN chmod +x /app/fvm

# Create directories
RUN mkdir -p /app/data /app/logs /app/config && \
    chown -R fvm:fvm /app

# Switch to non-root user
USER fvm

# Expose port
EXPOSE 8888

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8888/health || exit 1

# Start application
ENTRYPOINT ["/app/fvm"]
EOF
    
    # Build image
    build_image "hitechcloud-fvm" "${build_dir}/Dockerfile" "${build_dir}"
    
    # Cleanup
    rm -rf "${build_dir}"
}

# Main function
main() {
    print_status "Starting HiTechCloud vCWAF image build..."
    print_status "Registry: ${REGISTRY}"
    print_status "Tag: ${TAG}"
    print_status "Version: ${VERSION}"
    print_status "Build Date: ${BUILD_DATE}"
    echo
    
    # Check if Docker is running
    if ! docker info >/dev/null 2>&1; then
        print_error "Docker is not running. Please start Docker and try again."
        exit 1
    fi
    
    # Build images
    build_mgt
    build_detector
    build_luigi
    build_chaos
    build_tengine
    build_fvm
    
    echo
    print_success "All images built successfully!"
    print_status "Images:"
    echo "  - ${REGISTRY}/hitechcloud-mgt:${TAG}"
    echo "  - ${REGISTRY}/hitechcloud-detector:${TAG}"
    echo "  - ${REGISTRY}/hitechcloud-luigi:${TAG}"
    echo "  - ${REGISTRY}/hitechcloud-chaos:${TAG}"
    echo "  - ${REGISTRY}/hitechcloud-tengine:${TAG}"
    echo "  - ${REGISTRY}/hitechcloud-fvm:${TAG}"
    echo
    print_status "To push images to registry, run:"
    echo "  docker push ${REGISTRY}/hitechcloud-mgt:${TAG}"
    echo "  docker push ${REGISTRY}/hitechcloud-detector:${TAG}"
    echo "  docker push ${REGISTRY}/hitechcloud-luigi:${TAG}"
    echo "  docker push ${REGISTRY}/hitechcloud-chaos:${TAG}"
    echo "  docker push ${REGISTRY}/hitechcloud-tengine:${TAG}"
    echo "  docker push ${REGISTRY}/hitechcloud-fvm:${TAG}"
}

# Run main function
main "$@"
