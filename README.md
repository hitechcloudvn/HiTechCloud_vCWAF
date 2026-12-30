<p align="center"><img src="docs/presentation/images/banner-en.png" alt="HiTechCloud vCWAF: Self-hosted web application firewall that filters HTTP traffic in front of your sites"></p>

# HiTechCloud vCWAF

**English** · [Tiếng Việt](README.vi.md)

HiTechCloud vCWAF is a web application firewall you run on your own server. It works as a reverse proxy: each HTTP request goes to a detection engine first, and only clean requests reach the web application. The stack is a set of Docker containers with a web console, and it can also be called from Kong, Traefik, OpenResty, Ingress-NGINX or your own Go code.

**Showcase**: [features, flow, components](docs/presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](docs/presentation/hitechcloud_vcwaf-en.pptx), [PDF](docs/presentation/hitechcloud_vcwaf-en.pdf)

<p align="center"><img src="docs/presentation/images/features-en.png" alt="What the firewall covers: Web attack detection; Rate limiting; Bot challenge; Access authentication; Dynamic protection; MCP server"></p>

## How it works

<p align="center"><img src="docs/presentation/images/flow-en.png" alt="Client → Proxy → Detector → Verdict → Console"></p>

## Attacks it looks for

SQL injection, XSS, code injection, OS command injection, CRLF injection, LDAP injection, XPath injection, remote code execution, XXE, SSRF, path traversal, backdoors, brute force, HTTP floods and bot abuse.

## What you can switch on per application

| Function | What it does |
| --- | --- |
| Block web attacks | Inspects each request and blocks the ones that carry an attack |
| Rate limiting | Limits floods, brute-force attempts and traffic peaks from one source |
| Anti-bot challenge | Shows a check page, real browsers pass and automated clients stop |
| Authentication challenge | Asks for a password before the application is shown |
| Dynamic protection | Encrypts the HTML and JavaScript of a page differently on each visit |

## Requirements

- A Linux server with Docker and Docker Compose
- A free `/24` private subnet for the containers (`SUBNET_PREFIX`)
- Ports 80 and 443 for the proxy, 9443 for the console

## Installation

```bash
git clone --recurse-submodules https://github.com/hitechcloudvn/HiTechCloud_vCWAF.git
cd HiTechCloud_vCWAF
docker compose up -d
```

`compose.yaml` reads these variables from `.env` or the environment:

| Variable | Required | Meaning |
| --- | --- | --- |
| `HITECHCLOUD_VCwAF_DIR` | yes | Data and log directory on the host |
| `IMAGE_PREFIX`, `IMAGE_TAG` | yes | Registry prefix and version of the images |
| `ARCH_SUFFIX`, `REGION`, `RELEASE` | no | Suffixes of the image names |
| `SUBNET_PREFIX` | yes | First three octets of the container network |
| `POSTGRES_PASSWORD` | yes | Database password |
| `MGT_PORT` | no | Console port, default `9443` |
| `EXTENDED_PORT` | no | Extended API port, default `8443` |
| `EXTENDED_JWT_SECRET`, `EXTENDED_ADMIN_TOKEN`, `EXTENDED_CLUSTER_SECRET` | set them | Secrets of the extended API |

The step-by-step guides are on the documentation site: [deploy](https://docs.hitechwaf.vn/en/GetStarted/Deploy) and [add an application](https://docs.hitechwaf.vn/en/GetStarted/AddApplication).

## Extended API

The `extended` container is built from `Dockerfile.extended`. It serves `/health`, `/metrics` and these groups under `/api/v2`: tenants, API security, JWT, GraphQL, bots, rate limits, IP reputation, threat intelligence, GeoIP, SIEM, syslog, webhooks, backups, cluster, gateway, Prometheus and OpenTelemetry. The database schema is in [`migrations/`](migrations).

> [!WARNING]
> This API is under development. Several services still have `TODO` code (GraphQL analysis, JWT validation, syslog delivery, SIEM forwarding, cluster sync). Treat it as an internal service and do not publish port 8443 to the internet.

## Integrations

- [MCP server](mcp_server/README.md): tools for AI assistants to create applications, allow and deny rules, and read attack events
- [Ingress-NGINX](sdk/ingress-nginx/README.md): plugin for Kubernetes ingress traffic
- [Kong plugin](https://github.com/hitechcloudvn/kong-hitechcloud-vcwaf), [Traefik plugin](https://github.com/hitechcloudvn/traefik-hitechcloud-vcwaf), [OpenResty library](https://github.com/hitechcloudvn/lua-resty-t1k), [Go library](https://github.com/hitechcloudvn/t1k-go)
- [BlazeHTTP](https://github.com/hitechcloudvn/blazehttp): measures how many attack samples a WAF blocks, and how many normal requests it blocks by mistake

## Support

Open a [GitHub issue](https://github.com/hitechcloudvn/HiTechCloud_vCWAF/issues) for bugs and questions. For the PRO edition, contact HiTechCloud for plans and prices.

## License

See [LICENSE.md](LICENSE.md) (GPL-3.0).

## Project documents

[License](LICENSE.md) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md)
