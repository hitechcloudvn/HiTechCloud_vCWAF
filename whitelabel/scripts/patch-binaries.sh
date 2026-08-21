#!/bin/bash

# HiTechCloud vCWAF - Binary Patching Script
# This script patches branding strings in binaries

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
WORK_DIR="/tmp/binary-patching"
BACKUP_DIR="${WORK_DIR}/backups"
PATCHED_DIR="${WORK_DIR}/patched"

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

# Function to create working directories
create_directories() {
    print_status "Creating working directories..."
    
    mkdir -p "${WORK_DIR}" "${BACKUP_DIR}" "${PATCHED_DIR}"
    
    print_success "Directories created"
}

# Function to extract binary from Docker image
extract_binary() {
    local image_name=$1
    local binary_path=$2
    local output_name=$3
    
    print_status "Extracting ${binary_path} from ${image_name}..."
    
    # Create container
    docker create --name "${output_name}-extract" "${image_name}" >/dev/null 2>&1 || true
    
    # Copy binary
    docker cp "${output_name}-extract:${binary_path}" "${WORK_DIR}/${output_name}"
    
    # Remove container
    docker rm "${output_name}-extract" >/dev/null 2>&1 || true
    
    # Create backup
    cp "${WORK_DIR}/${output_name}" "${BACKUP_DIR}/${output_name}.backup"
    
    print_success "Extracted ${output_name}"
}

# Function to patch binary strings
patch_binary() {
    local binary_file=$1
    local old_string=$2
    local new_string=$3
    local description=$4
    
    print_status "Patching: ${description}"
    
    # Check if string exists in binary
    if ! strings "${binary_file}" | grep -q "${old_string}"; then
        print_warning "String not found: ${old_string}"
        return 0
    fi
    
    # Calculate string lengths
    local old_len=${#old_string}
    local new_len=${#new_string}
    
    # Check if new string is longer than old string
    if [ ${new_len} -gt ${old_len} ]; then
        print_error "New string is longer than old string: ${old_string} -> ${new_string}"
        return 1
    fi
    
    # Pad new string with null bytes to match old string length
    local padded_new_string="${new_string}"
    while [ ${#padded_new_string} -lt ${old_len} ]; do
        padded_new_string="${padded_new_string}\0"
    done
    
    # Create sed script for binary patching
    local sed_script="${WORK_DIR}/patch.sed"
    echo "s/${old_string}/${padded_new_string}/g" > "${sed_script}"
    
    # Apply patch using sed
    sed -i "s/${old_string}/${padded_new_string}/g" "${binary_file}"
    
    print_success "Patched: ${description}"
}

# Function to patch mgt binary
patch_mgt() {
    print_status "Patching mgt binary..."
    
    local binary_file="${WORK_DIR}/mgt.unpacked"
    
    # Check if binary exists
    if [ ! -f "${binary_file}" ]; then
        print_error "mgt binary not found: ${binary_file}"
        return 1
    fi
    
    # Define replacements
    declare -A replacements=(
        # User-facing strings
        ["SafeLine"]="HiTechCloud"
        ["safeline"]="hitechcloud"
        ["SAFE"]="HITECHCLOUD"
        ["Chaitin"]="HiTechCloud"
        ["chaitin"]="hitechcloud"
        ["CHAITIN"]="HITECHCLOUD"
        ["SafeLine Waf Community Edition"]="HiTechCloud vCWAF"
        ["safeline-ce"]="hitechcloud-vcwaf"
        ["safeline_mgt"]="hitechcloud_mgt"
        ["safeline-detector"]="hitechcloud-detector"
        ["safeline-luigi"]="hitechcloud-luigi"
        ["safeline-chaos"]="hitechcloud-chaos"
        ["safeline-tengine"]="hitechcloud-tengine"
        ["safeline-fvm"]="hitechcloud-fvm"
        ["safeline-2"]="hitechcloud-vcwaf"
        ["safeline_ops"]="hitechcloud_ops"
        ["safeline_fvm"]="hitechcloud_fvm"
        ["waf-ce.chaitin.cn"]="waf.hitechcloud.vn"
        ["waf.chaitin.com"]="waf.hitechcloud.vn"
        ["git.in.chaitin.net"]="git.hitechcloud.vn"
        ["mirrors.dev.in.chaitin.net"]="mirrors.hitechcloud.vn"
    )
    
    # Apply replacements
    for old_string in "${!replacements[@]}"; do
        local new_string="${replacements[$old_string]}"
        patch_binary "${binary_file}" "${old_string}" "${new_string}" "Replace ${old_string} with ${new_string}"
    done
    
    # Repack with UPX
    print_status "Repacking mgt binary with UPX..."
    upx --best "${binary_file}" -o "${PATCHED_DIR}/mgt"
    
    print_success "mgt binary patched"
}

# Function to patch detector binary
patch_detector() {
    print_status "Patching detector binary..."
    
    local binary_file="${WORK_DIR}/snserver"
    
    # Check if binary exists
    if [ ! -f "${binary_file}" ]; then
        print_error "detector binary not found: ${binary_file}"
        return 1
    fi
    
    # Define replacements
    declare -A replacements=(
        # User-facing strings
        ["SafeLine"]="HiTechCloud"
        ["safeline"]="hitechcloud"
        ["SAFE"]="HITECHCLOUD"
        ["Chaitin"]="HiTechCloud"
        ["chaitin"]="hitechcloud"
        ["CHAITIN"]="HITECHCLOUD"
        ["safeline-luigi"]="hitechcloud-luigi"
        ["safeline-detector"]="hitechcloud-detector"
        ["safeline-2"]="hitechcloud-vcwaf"
        ["safeline_ops"]="hitechcloud_ops"
        ["git.in.chaitin.net"]="git.hitechcloud.vn"
        ["mirrors.dev.in.chaitin.net"]="mirrors.hitechcloud.vn"
    )
    
    # Apply replacements
    for old_string in "${!replacements[@]}"; do
        local new_string="${replacements[$old_string]}"
        patch_binary "${binary_file}" "${old_string}" "${new_string}" "Replace ${old_string} with ${new_string}"
    done
    
    # Copy to patched directory
    cp "${binary_file}" "${PATCHED_DIR}/snserver"
    
    print_success "detector binary patched"
}

# Function to patch fvm binary
patch_fvm() {
    print_status "Patching fvm binary..."
    
    local binary_file="${WORK_DIR}/fvm"
    
    # Check if binary exists
    if [ ! -f "${binary_file}" ]; then
        print_error "fvm binary not found: ${binary_file}"
        return 1
    fi
    
    # Define replacements
    declare -A replacements=(
        # User-facing strings
        ["SafeLine"]="HiTechCloud"
        ["safeline"]="hitechcloud"
        ["SAFE"]="HITECHCLOUD"
        ["Chaitin"]="HiTechCloud"
        ["chaitin"]="hitechcloud"
        ["CHAITIN"]="HITECHCLOUD"
        ["safeline_fvm"]="hitechcloud_fvm"
        ["safeline-2"]="hitechcloud-vcwaf"
        ["safeline_ops"]="hitechcloud_ops"
        ["git.in.chaitin.net"]="git.hitechcloud.vn"
    )
    
    # Apply replacements
    for old_string in "${!replacements[@]}"; do
        local new_string="${replacements[$old_string]}"
        patch_binary "${binary_file}" "${old_string}" "${new_string}" "Replace ${old_string} with ${new_string}"
    done
    
    # Copy to patched directory
    cp "${binary_file}" "${PATCHED_DIR}/fvm"
    
    print_success "fvm binary patched"
}

# Function to patch luigi binary
patch_luigi() {
    print_status "Patching luigi binary..."
    
    local binary_file="${WORK_DIR}/luigi"
    
    # Check if binary exists
    if [ ! -f "${binary_file}" ]; then
        print_error "luigi binary not found: ${binary_file}"
        return 1
    fi
    
    # Define replacements
    declare -A replacements=(
        # User-facing strings
        ["SafeLine"]="HiTechCloud"
        ["safeline"]="hitechcloud"
        ["SAFE"]="HITECHCLOUD"
        ["Chaitin"]="HiTechCloud"
        ["chaitin"]="hitechcloud"
        ["CHAITIN"]="HITECHCLOUD"
        ["safeline-ce"]="hitechcloud-vcwaf"
        ["safeline-2"]="hitechcloud-vcwaf"
        ["safeline_ops"]="hitechcloud_ops"
        ["git.in.chaitin.net"]="git.hitechcloud.vn"
    )
    
    # Apply replacements
    for old_string in "${!replacements[@]}"; do
        local new_string="${replacements[$old_string]}"
        patch_binary "${binary_file}" "${old_string}" "${new_string}" "Replace ${old_string} with ${new_string}"
    done
    
    # Copy to patched directory
    cp "${binary_file}" "${PATCHED_DIR}/luigi"
    
    print_success "luigi binary patched"
}

# Function to patch chaos binaries
patch_chaos() {
    print_status "Patching chaos binaries..."
    
    local binaries=("chaos-serve" "waiting-serve" "challenge-server" "auth-serve")
    
    for binary_name in "${binaries[@]}"; do
        local binary_file="${WORK_DIR}/${binary_name}"
        
        # Check if binary exists
        if [ ! -f "${binary_file}" ]; then
            print_warning "${binary_name} binary not found, skipping..."
            continue
        fi
        
        # Define replacements
        declare -A replacements=(
            # User-facing strings
            ["SafeLine"]="HiTechCloud"
            ["safeline"]="hitechcloud"
            ["SAFE"]="HITECHCLOUD"
            ["Chaitin"]="HiTechCloud"
            ["chaitin"]="hitechcloud"
            ["CHAITIN"]="HITECHCLOUD"
            ["safeline-chaos"]="hitechcloud-chaos"
            ["safeline-2"]="hitechcloud-vcwaf"
            ["safeline_ops"]="hitechcloud_ops"
            ["git.in.chaitin.net"]="git.hitechcloud.vn"
        )
        
        # Apply replacements
        for old_string in "${!replacements[@]}"; do
            local new_string="${replacements[$old_string]}"
            patch_binary "${binary_file}" "${old_string}" "${new_string}" "Replace ${old_string} with ${new_string}"
        done
        
        # Copy to patched directory
        cp "${binary_file}" "${PATCHED_DIR}/${binary_name}"
        
        print_success "${binary_name} binary patched"
    done
}

# Function to create patched Docker images
create_patched_images() {
    print_status "Creating patched Docker images..."
    
    # Create mgt image
    print_status "Creating patched mgt image..."
    docker build -t hitechcloudvn/hitechcloud-mgt:latest -f- . << 'EOF'
FROM safeline-mgt:latest

# Copy patched binary
COPY --chown=mgt:mgt ${PATCHED_DIR}/mgt /app/mgt
RUN chmod +x /app/mgt

# Copy patched static files
COPY --chown=mgt:mgt static/ /app/static/

# Update entrypoint
COPY --chown=mgt:mgt entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["serve"]
EOF
    
    # Create detector image
    print_status "Creating patched detector image..."
    docker build -t hitechcloudvn/hitechcloud-detector:latest -f- . << 'EOF'
FROM safeline-detector:latest

# Copy patched binary
COPY --chown=detector:detector ${PATCHED_DIR}/snserver /detector/snserver
RUN chmod +x /detector/snserver

# Copy patched configuration
COPY --chown=detector:detector snserver.yml /detector/snserver.yml

ENTRYPOINT ["/detector/snserver"]
EOF
    
    # Create fvm image
    print_status "Creating patched fvm image..."
    docker build -t hitechcloudvn/hitechcloud-fvm:latest -f- . << 'EOF'
FROM safeline-fvm:latest

# Copy patched binary
COPY --chown=fvm:fvm ${PATCHED_DIR}/fvm /app/fvm
RUN chmod +x /app/fvm

ENTRYPOINT ["/app/fvm"]
EOF
    
    # Create luigi image
    print_status "Creating patched luigi image..."
    docker build -t hitechcloudvn/hitechcloud-luigi:latest -f- . << 'EOF'
FROM safeline-luigi:latest

# Copy patched binary
COPY --chown=luigi:luigi ${PATCHED_DIR}/luigi /app/luigi
RUN chmod +x /app/luigi

ENTRYPOINT ["/app/luigi"]
EOF
    
    # Create chaos image
    print_status "Creating patched chaos image..."
    docker build -t hitechcloudvn/hitechcloud-chaos:latest -f- . << 'EOF'
FROM safeline-chaos:latest

# Copy patched binaries
COPY --chown=chaos:chaos ${PATCHED_DIR}/chaos-serve /app/chaos-serve
COPY --chown=chaos:chaos ${PATCHED_DIR}/waiting-serve /app/waiting-serve
COPY --chown=chaos:chaos ${PATCHED_DIR}/challenge-server /app/challenge-server
COPY --chown=chaos:chaos ${PATCHED_DIR}/auth-serve /app/auth-serve
RUN chmod +x /app/chaos-serve /app/waiting-serve /app/challenge-server /app/auth-serve

ENTRYPOINT ["/app/chaos-serve"]
EOF
    
    print_success "Patched Docker images created"
}

# Function to verify patches
verify_patches() {
    print_status "Verifying patches..."
    
    local binaries=("mgt" "snserver" "fvm" "luigi" "chaos-serve" "waiting-serve" "challenge-server" "auth-serve")
    
    for binary_name in "${binaries[@]}"; do
        local binary_file="${PATCHED_DIR}/${binary_name}"
        
        if [ ! -f "${binary_file}" ]; then
            print_warning "${binary_name} not found, skipping verification..."
            continue
        fi
        
        # Check for remaining SafeLine/Chaitin strings
        local remaining=$(strings "${binary_file}" | grep -ciE "safeline|chaitin" || true)
        
        if [ "${remaining}" -gt 0 ]; then
            print_warning "${binary_name} still has ${remaining} SafeLine/Chaitin strings"
        else
            print_success "${binary_name} - no SafeLine/Chaitin strings found"
        fi
    done
}

# Function to create deployment package
create_deployment_package() {
    print_status "Creating deployment package..."
    
    local package_dir="${WORK_DIR}/deployment-package"
    mkdir -p "${package_dir}"
    
    # Copy patched binaries
    cp "${PATCHED_DIR}"/* "${package_dir}/"
    
    # Copy configuration files
    cp -r /data/HiTechCloud_vCWAF/whitelabel/config "${package_dir}/"
    
    # Copy Docker Compose file
    cp /data/HiTechCloud_vCWAF/whitelabel/docker-compose.whitelabel.yaml "${package_dir}/"
    
    # Copy environment file
    cp /data/HiTechCloud_vCWAF/whitelabel/.env.example "${package_dir}/.env.example"
    
    # Copy deployment script
    cp /data/HiTechCloud_vCWAF/whitelabel/scripts/deploy.sh "${package_dir}/"
    
    # Create tarball
    tar czf "${WORK_DIR}/hitechcloud-vcwaf-deployment.tar.gz" -C "${WORK_DIR}" deployment-package
    
    print_success "Deployment package created: ${WORK_DIR}/hitechcloud-vcwaf-deployment.tar.gz"
}

# Main function
main() {
    print_status "Starting HiTechCloud vCWAF binary patching..."
    echo
    
    # Create directories
    create_directories
    
    # Extract binaries from Docker images
    extract_binary "safeline-mgt:latest" "/app/mgt" "mgt"
    extract_binary "safeline-mgt:latest" "/app/mgt.unpacked" "mgt.unpacked"
    extract_binary "safeline-detector:latest" "/detector/snserver" "snserver"
    extract_binary "safeline-fvm:latest" "/app/fvm" "fvm"
    extract_binary "safeline-luigi:latest" "/app/luigi" "luigi"
    extract_binary "safeline-chaos:latest" "/app/chaos-serve" "chaos-serve"
    extract_binary "safeline-chaos:latest" "/app/waiting-serve" "waiting-serve"
    extract_binary "safeline-chaos:latest" "/app/challenge-server" "challenge-server"
    extract_binary "safeline-chaos:latest" "/app/auth-serve" "auth-serve"
    
    # Patch binaries
    patch_mgt
    patch_detector
    patch_fvm
    patch_luigi
    patch_chaos
    
    # Verify patches
    verify_patches
    
    # Create deployment package
    create_deployment_package
    
    echo
    print_success "Binary patching completed!"
    print_status "Patched binaries are in: ${PATCHED_DIR}"
    print_status "Deployment package: ${WORK_DIR}/hitechcloud-vcwaf-deployment.tar.gz"
    echo
    print_warning "Note: Some internal code paths may still contain SafeLine/Chaitin references."
    print_warning "These are typically Go package names, gRPC proto definitions, and build paths."
    print_warning "They do not affect user-facing functionality."
}

# Run main function
main "$@"
