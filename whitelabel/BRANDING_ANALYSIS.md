# HiTechCloud vCWAF - Branding Analysis & Whitelabel Strategy

## Executive Summary

Complete analysis of all SafeLine CE Docker images for whitelabeling to HiTechCloud vCWAF branding.

## Docker Image Analysis

### 1. mgt (Management Backend)
- **Binary**: Go binary, UPX packed (13MB → 44MB unpacked)
- **Branding References**: 4,679 occurrences of "safeline"/"chaitin"
- **Frontend**: React + MUI bundled SPA with branding
- **Key Files**:
  - `/app/mgt` - Main binary
  - `/app/static/` - Frontend assets
  - `/app/migrations/` - Database migrations
- **Branding Locations**:
  - Binary: Go package names, gRPC proto definitions, API paths
  - Frontend: Logo SVG, JavaScript bundles, HTML title
  - Config: Database table names, API endpoints

### 2. detector (WAF Detection Engine)
- **Binary**: Rust binary, dynamically linked
- **Branding References**: 423 occurrences (mostly build paths)
- **Key Files**:
  - `/detector/snserver` - Main binary
  - `/detector/snserver.yml` - Configuration
  - `/detector/libfusion2.so` - Detection library
- **Branding Locations**:
  - Binary: Build paths (`mirrors.dev.in.chaitin.net`)
  - Config: `web_log: http://safeline-luigi/api/log/envelop`

### 3. fvm (Fusion Virtual Machine - Rule Engine)
- **Binary**: Go binary with debug info
- **Branding References**: 1,588 occurrences
- **Key Files**:
  - `/app/fvm` - Main binary
  - `/usr/lib/libfusion.so` - Fusion library
- **Branding Locations**:
  - Binary: Go package names, gRPC service definitions

### 4. luigi (Log Processor)
- **Binary**: Go binary, dynamically linked
- **Branding References**: 122 occurrences
- **Key Files**:
  - `/app/luigi` - Main binary
  - `/app/GeoLite2-City.mmdb` - IP geolocation database
- **Branding Locations**:
  - Binary: Go module paths (`git.in.chaitin.net/safeline-ce/`)
  - Dependencies: `git.in.chaitin.net/dev/go/errors`

### 5. chaos (Challenge/Auth Server)
- **Binaries**: Multiple Go/Rust binaries
  - `chaos-serve`: 9 references (Rust)
  - `waiting-serve`: 3 references (Go)
  - `challenge-server`: 128 references (Go)
  - `auth-serve`: 101 references (Rust)
- **Key Files**:
  - `/app/chaos-serve` - Main challenge server
  - `/app/waiting-serve` - Waiting room server
  - `/app/challenge-server` - Challenge validation
  - `/app/auth-serve` - Authentication server
  - `/app/config.toml` - Configuration

### 6. tengine (Web Server)
- **Binary**: Custom nginx build
- **Branding References**: 0 occurrences ✅
- **Key Files**:
  - `/usr/sbin/nginx` - nginx binary
  - `/root/nginx/nginx.conf` - Configuration
- **Status**: No branding changes needed

### 7. postgres (Database)
- **Type**: Standard PostgreSQL
- **Branding References**: None in binary
- **Status**: No branding changes needed

## Whitelabel Strategy

### Phase 1: Configuration Layer (Low Risk)
Replace branding in configuration files and environment variables.

**Files to Modify**:
- `detector/snserver.yml` - Update service URLs
- `chaos/config.toml` - Update service names
- `nginx/nginx.conf` - Update server names, headers
- Docker Compose files - Update service names, networks
- Environment variables - Update all SAFELINE_* vars

### Phase 2: Frontend Replacement (Medium Risk)
Replace the entire React frontend with custom HiTechCloud branding.

**Approach**:
1. Build new React + MUI frontend from scratch
2. Maintain API compatibility with mgt backend
3. Replace all branding assets (logos, colors, text)
4. Update HTML meta tags and titles

**Key Changes**:
- Replace `safeline_logo-*.svg` with HiTechCloud logo
- Update all JavaScript bundles
- Modify HTML template
- Change color scheme and typography

### Phase 3: Binary Patching (High Risk)
For binaries that cannot be rebuilt from source.

**Approach**:
1. **String Replacement**: Use `sed` or custom tool to replace ASCII strings
2. **UPX Unpack/Repack**: Unpack, modify, repack binaries
3. **Wrapper Scripts**: Create shell wrappers that set environment variables

**Limitations**:
- Cannot modify compiled code paths
- May break binary checksums
- Risk of corrupting binaries

### Phase 4: Reverse Proxy (Low Risk)
Use nginx to rewrite API responses in transit.

**Approach**:
1. Deploy nginx reverse proxy in front of mgt
2. Use `sub_filter` to replace branding in responses
3. Modify response headers
4. Cache rewritten responses

**Example Configuration**:
```nginx
server {
    listen 443 ssl;
    server_name waf.hitechcloud.vn;
    
    location / {
        proxy_pass http://mgt:1443;
        
        # Replace branding in responses
        sub_filter 'SafeLine' 'HiTechCloud vCWAF';
        sub_filter 'safeline' 'hitechcloud';
        sub_filter 'Chaitin' 'HiTechCloud';
        sub_filter_once off;
        sub_filter_types text/html application/javascript application/json;
        
        # Update headers
        proxy_hide_header X-Powered-By;
        add_header X-Powered-By "HiTechCloud vCWAF";
    }
}
```

### Phase 5: Docker Image Rebuilding (Medium Risk)
Create custom Docker images with branding changes.

**Approach**:
1. Use existing images as base
2. Add branding overlay layer
3. Replace configuration files
4. Update entrypoint scripts

**Dockerfile Example**:
```dockerfile
FROM safeline-mgt:latest as base

# Copy custom frontend
COPY --chown=mgt:mgt ./frontend/dist/ /app/static/

# Copy custom configuration
COPY ./config/ /app/config/

# Update entrypoint
COPY ./entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

ENTRYPOINT ["/app/entrypoint.sh"]
```

## Implementation Priority

### Immediate (Phase 1)
1. ✅ Update Docker Compose service names
2. ✅ Replace environment variables
3. ✅ Update configuration files
4. ✅ Modify nginx configuration

### Short-term (Phase 2)
1. Build custom React frontend
2. Replace mgt static assets
3. Update HTML templates
4. Test API compatibility

### Medium-term (Phase 3-4)
1. Implement reverse proxy for API rewriting
2. Patch binaries where possible
3. Create wrapper scripts for branding

### Long-term (Phase 5)
1. Rebuild Docker images from source
2. Maintain custom image registry
3. Automate branding updates

## Risk Assessment

| Phase | Risk Level | Impact | Effort |
|-------|------------|--------|--------|
| 1. Configuration | Low | Medium | Low |
| 2. Frontend | Medium | High | High |
| 3. Binary Patching | High | Low | Medium |
| 4. Reverse Proxy | Low | Medium | Low |
| 5. Image Rebuilding | Medium | High | High |

## Recommended Approach

**Primary Strategy**: Phase 1 + Phase 2 + Phase 4

1. **Configuration Layer**: Update all config files and environment variables
2. **Frontend Replacement**: Build custom React frontend with HiTechCloud branding
3. **Reverse Proxy**: Deploy nginx to rewrite any remaining branding in API responses

**Why This Approach**:
- Low risk of breaking functionality
- High impact on user-facing branding
- Maintainable and updatable
- No binary modification required

## Next Steps

1. Create custom React frontend
2. Build nginx reverse proxy configuration
3. Update Docker Compose with new service names
4. Test complete system with new branding
5. Document maintenance procedures

---

**Document Version**: 1.0  
**Last Updated**: $(date)  
**Author**: HiTechCloud Engineering Team
