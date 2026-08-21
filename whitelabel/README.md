# HiTechCloud vCWAF - Whitelabel Package

This directory contains all the necessary files to whitelabel the SafeLine CE WAF system to HiTechCloud vCWAF branding.

## Overview

The whitelabel package includes:

1. **Branding Analysis** - Complete analysis of all Docker images and branding references
2. **Configuration Files** - Whitelabeled configuration for all services
3. **Docker Compose** - Production-ready Docker Compose configuration
4. **Build Scripts** - Scripts to build custom Docker images
5. **Deployment Scripts** - Automated deployment scripts

## Directory Structure

```
whitelabel/
├── README.md                    # This file
├── BRANDING_ANALYSIS.md         # Complete branding analysis
├── .env.example                 # Environment configuration template
├── config/                      # Configuration files
│   ├── detector.yml            # Detector configuration
│   ├── nginx.conf              # Nginx reverse proxy configuration
│   └── ...                     # Other service configurations
├── docker-compose.whitelabel.yaml  # Docker Compose configuration
├── scripts/                     # Build and deployment scripts
│   ├── build-images.sh         # Build custom Docker images
│   └── deploy.sh               # Deploy the system
└── frontend/                    # Custom frontend (to be built)
    └── dist/                   # Built frontend assets
```

## Quick Start

### Prerequisites

- Docker 20.10+
- Docker Compose 2.0+
- OpenSSL (for SSL certificate generation)
- curl (for health checks)

### Deployment

1. **Clone the repository** (if not already done):
   ```bash
   git clone https://github.com/hitechcloud-vietnam/HiTechCloud_vCWAF.git
   cd HiTechCloud_vCWAF/whitelabel
   ```

2. **Run the deployment script**:
   ```bash
   chmod +x scripts/deploy.sh
   ./scripts/deploy.sh
   ```

3. **Access the system**:
   - Management UI: https://waf.hitechcloud.vn
   - Default credentials: admin/admin (change immediately!)

### Manual Deployment

If you prefer manual deployment:

1. **Create environment file**:
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

2. **Create SSL certificates**:
   ```bash
   mkdir -p ssl
   openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
       -keyout ssl/server.key \
       -out ssl/server.crt \
       -subj "/CN=waf.hitechcloud.vn"
   ```

3. **Build Docker images**:
   ```bash
   chmod +x scripts/build-images.sh
   ./scripts/build-images.sh
   ```

4. **Start services**:
   ```bash
   docker-compose -f docker-compose.whitelabel.yaml up -d
   ```

5. **Check service status**:
   ```bash
   docker-compose -f docker-compose.whitelabel.yaml ps
   ```

## Configuration

### Environment Variables

The `.env` file contains all configurable parameters. Key variables include:

- **Database**: `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_USER`
- **Redis**: `REDIS_PASSWORD`
- **Ports**: `MGT_PORT`, `HTTP_PORT`, `HTTPS_PORT`, `EXTENDED_PORT`
- **Security**: `JWT_SECRET`, `ENCRYPTION_KEY`
- **Branding**: `APP_NAME`, `COMPANY_NAME`, `PRODUCT_NAME`

### Service Configuration

Each service has its own configuration file in the `config/` directory:

- **detector.yml** - Detection engine configuration
- **nginx.conf** - Reverse proxy configuration
- **mgt/** - Management backend configuration
- **luigi/** - Log processor configuration
- **chaos/** - Challenge server configuration
- **fvm/** - Rule engine configuration

## Architecture

### Services

1. **hitechcloud-mgt** - Management backend (Go binary)
2. **hitechcloud-detector** - WAF detection engine (Rust binary)
3. **hitechcloud-luigi** - Log processor (Go binary)
4. **hitechcloud-chaos** - Challenge/auth server (Go/Rust binaries)
5. **hitechcloud-tengine** - Web server (nginx)
6. **hitechcloud-fvm** - Rule engine (Go binary)
7. **hitechcloud-extended** - Extended features service (Go binary)
8. **hitechcloud-proxy** - Nginx reverse proxy (branding layer)
9. **hitechcloud-postgres** - PostgreSQL database
10. **hitechcloud-redis** - Redis cache

### Network

All services communicate over the `hitechcloud_network` bridge network (172.20.0.0/16).

### Data Persistence

Data is persisted using Docker volumes:

- `hitechcloud_postgres_data` - Database data
- `hitechcloud_redis_data` - Cache data
- `hitechcloud_mgt_data` - Management data
- `hitechcloud_mgt_cert` - SSL certificates
- `hitechcloud_mgt_logs` - Management logs
- `hitechcloud_detector_data` - Detection data
- `hitechcloud_detector_config` - Detector configuration
- `hitechcloud_detector_logs` - Detector logs
- `hitechcloud_luigi_data` - Luigi data
- `hitechcloud_luigi_logs` - Luigi logs
- `hitechcloud_chaos_data` - Chaos data
- `hitechcloud_chaos_logs` - Chaos logs
- `hitechcloud_tengine_config` - Tengine configuration
- `hitechcloud_tengine_logs` - Tengine logs
- `hitechcloud_fvm_data` - FVM data
- `hitechcloud_fvm_logs` - FVM logs
- `hitechcloud_extended_data` - Extended service data
- `hitechcloud_extended_logs` - Extended service logs
- `hitechcloud_proxy_logs` - Proxy logs

## Branding Strategy

### Phase 1: Configuration Layer (Implemented)
- Update all configuration files
- Replace environment variables
- Modify Docker Compose service names

### Phase 2: Frontend Replacement (To Do)
- Build custom React frontend
- Replace all branding assets
- Update HTML templates

### Phase 3: Reverse Proxy (Implemented)
- Deploy nginx reverse proxy
- Use `sub_filter` to rewrite branding in responses
- Modify response headers

### Phase 4: Binary Patching (Optional)
- Patch binaries where possible
- Create wrapper scripts for branding

## Maintenance

### Updating Services

To update a service:

1. **Pull latest images**:
   ```bash
   docker-compose -f docker-compose.whitelabel.yaml pull
   ```

2. **Restart services**:
   ```bash
   docker-compose -f docker-compose.whitelabel.yaml up -d
   ```

### Backups

To backup the system:

1. **Backup database**:
   ```bash
   docker exec hitechcloud-postgres pg_dump -U hitechcloud hitechcloud_vcwaf > backup.sql
   ```

2. **Backup volumes**:
   ```bash
   docker run --rm -v hitechcloud_postgres_data:/data -v $(pwd):/backup alpine tar czf /backup/postgres_data.tar.gz /data
   ```

### Logs

To view logs:

```bash
# All services
docker-compose -f docker-compose.whitelabel.yaml logs -f

# Specific service
docker-compose -f docker-compose.whitelabel.yaml logs -f hitechcloud-mgt
```

### Troubleshooting

1. **Service not starting**:
   ```bash
   docker-compose -f docker-compose.whitelabel.yaml logs hitechcloud-mgt
   ```

2. **Database connection issues**:
   ```bash
   docker exec hitechcloud-postgres pg_isready -U hitechcloud -d hitechcloud_vcwaf
   ```

3. **SSL certificate issues**:
   ```bash
   openssl x509 -in ssl/server.crt -text -noout
   ```

## Security Considerations

1. **Change default passwords** immediately after deployment
2. **Use strong secrets** for JWT_SECRET and ENCRYPTION_KEY
3. **Enable HTTPS** in production
4. **Regularly update** Docker images
5. **Monitor logs** for suspicious activity
6. **Backup data** regularly

## Support

For support, contact:

- **Email**: support@hitechcloud.vn
- **Documentation**: https://docs.hitechcloud.vn/vcwaf
- **GitHub**: https://github.com/hitechcloud-vietnam/HiTechCloud_vCWAF

## License

HiTechCloud vCWAF is licensed under the HiTechCloud Enterprise License.

---

**Version**: 1.0.0  
**Last Updated**: $(date)  
**Maintainer**: HiTechCloud Engineering Team
