<p align="center"><img src="images/banner-en.png" alt="HiTechCloud vCWAF"></p>

# HiTechCloud vCWAF: showcase

**English** · [Tiếng Việt](SHOWCASE.vi.md) · [Back to README](../../README.md)

Self-hosted web application firewall that filters HTTP traffic in front of your sites.

Download: [PowerPoint](hitechcloud_vcwaf-en.pptx) · [PDF](hitechcloud_vcwaf-en.pdf)

## Filter before the application

| Before | With this project |
| --- | --- |
| Attack requests reach the application code directly | A reverse proxy asks the detection engine first |
| Each site needs its own protection rules | One console manages all protected applications |
| An existing gateway means a second proxy hop | Kong, Traefik and OpenResty plugins call the same detector |

## What the firewall covers

<img src="images/features-en.png" alt="Web attack detection; Rate limiting; Bot challenge; Access authentication; Dynamic protection; MCP server">

## Path of one request

<img src="images/flow-en.png" alt="Client → Proxy → Detector → Verdict → Console">

## Containers and folders

| Part | What it does |
| --- | --- |
| mgt | Web console and management API, published on port 9443 |
| detect | Detection engine that inspects requests |
| tengine | Reverse proxy that carries the traffic |
| postgres, luigi, fvm, chaos | Database and supporting services of the console and proxy |
| extended | Go API on port 8443 for tenants, backups, webhooks, metrics and more |
| mcp_server/ | MCP server on port 5678 for AI assistants |
| sdk/, blazehttp/ | Gateway plugins and the WAF test tool, mostly git submodules |

## Bring it up with Docker Compose

1. Clone the repository with its submodules
2. Create .env with the image, subnet and database settings
3. Run docker compose up -d and open port 9443
4. Add the first application in the console

```bash
git clone --recurse-submodules \
  https://github.com/hitechcloudvn/HiTechCloud_vCWAF.git
cd HiTechCloud_vCWAF

# .env: IMAGE_PREFIX, IMAGE_TAG, SUBNET_PREFIX,
#       POSTGRES_PASSWORD, HITECHCLOUD_VCwAF_DIR
docker compose up -d

# console:       https://<server>:9443
# extended API:  port 8443, /health and /metrics
```

## Before you expose it

- **Extended API is unfinished.** GraphQL analysis, JWT validation, syslog, SIEM and cluster sync still contain TODO code
- **Keep port 8443 private.** The extended API is still under development, so allow trusted networks only
- **Secrets need your values.** Set the database password and the JWT secret, the compose file only has a placeholder for the JWT secret

## Deck preview

[<img src="images/deck-en.png" alt="Deck preview">](hitechcloud_vcwaf-en.pdf)
