<p align="center"><img src="docs/presentation/images/banner-vi.png" alt="HiTechCloud vCWAF: Tường lửa ứng dụng web tự vận hành, lọc lưu lượng HTTP trước khi tới website"></p>

# HiTechCloud vCWAF

[English](README.md) · **Tiếng Việt**

HiTechCloud vCWAF là tường lửa ứng dụng web chạy trên máy chủ của bạn. Nó đứng làm reverse proxy: mỗi yêu cầu HTTP qua bộ phát hiện trước, chỉ yêu cầu sạch mới tới ứng dụng. Hệ thống gồm các container Docker và một trang quản trị web; Kong, Traefik, OpenResty, Ingress-NGINX hoặc mã Go của bạn cũng gọi được cùng bộ phát hiện này.

**Showcase**: [tính năng, luồng xử lý, thành phần](docs/presentation/SHOWCASE.vi.md) · **Bài giới thiệu**: [PowerPoint](docs/presentation/hitechcloud_vcwaf-vi.pptx), [PDF](docs/presentation/hitechcloud_vcwaf-vi.pdf)

<p align="center"><img src="docs/presentation/images/features-vi.png" alt="Tường lửa xử lý những gì: Phát hiện tấn công web; Giới hạn tần suất; Thử thách bot; Xác thực truy cập; Bảo vệ động; Máy chủ MCP"></p>

## Cách hoạt động

<p align="center"><img src="docs/presentation/images/flow-vi.png" alt="Người dùng → Proxy → Bộ phát hiện → Kết luận → Trang quản trị"></p>

## Các kiểu tấn công được kiểm tra

SQL injection, XSS, chèn mã, chèn lệnh hệ điều hành, CRLF injection, LDAP injection, XPath injection, thực thi mã từ xa, XXE, SSRF, path traversal, backdoor, dò mật khẩu, HTTP flood và lạm dụng bằng bot.

## Chức năng bật được cho từng ứng dụng

| Chức năng | Tác dụng |
| --- | --- |
| Chặn tấn công web | Kiểm tra từng yêu cầu và chặn yêu cầu mang mã tấn công |
| Giới hạn tần suất | Hạn chế flood, dò mật khẩu và lưu lượng tăng vọt từ một nguồn |
| Thử thách chống bot | Hiện trang kiểm tra, trình duyệt thật đi qua, chương trình tự động bị dừng |
| Thử thách xác thực | Hỏi mật khẩu trước khi cho vào ứng dụng |
| Bảo vệ động | Mã hoá HTML và JavaScript của trang khác nhau ở mỗi lượt truy cập |

## Yêu cầu

- Máy chủ Linux có Docker và Docker Compose
- Một dải mạng riêng `/24` còn trống cho các container (`SUBNET_PREFIX`)
- Cổng 80 và 443 cho proxy, 9443 cho trang quản trị

## Cài đặt

```bash
git clone --recurse-submodules https://github.com/hitechcloudvn/HiTechCloud_vCWAF.git
cd HiTechCloud_vCWAF
docker compose up -d
```

`compose.yaml` đọc các biến sau từ `.env` hoặc biến môi trường:

| Biến | Bắt buộc | Ý nghĩa |
| --- | --- | --- |
| `HITECHCLOUD_VCwAF_DIR` | có | Thư mục dữ liệu và nhật ký trên máy chủ |
| `IMAGE_PREFIX`, `IMAGE_TAG` | có | Tiền tố registry và phiên bản image |
| `ARCH_SUFFIX`, `REGION`, `RELEASE` | không | Hậu tố của tên image |
| `SUBNET_PREFIX` | có | Ba octet đầu của mạng container |
| `POSTGRES_PASSWORD` | có | Mật khẩu cơ sở dữ liệu |
| `MGT_PORT` | không | Cổng trang quản trị, mặc định `9443` |
| `EXTENDED_PORT` | không | Cổng API mở rộng, mặc định `8443` |
| `EXTENDED_JWT_SECRET`, `EXTENDED_ADMIN_TOKEN`, `EXTENDED_CLUSTER_SECRET` | nên đặt | Bí mật của API mở rộng |

Hướng dẫn từng bước nằm trên trang tài liệu: [triển khai](https://docs.hitechwaf.vn/en/GetStarted/Deploy) và [thêm ứng dụng](https://docs.hitechwaf.vn/en/GetStarted/AddApplication).

## API mở rộng

Container `extended` được dựng từ `Dockerfile.extended`. Nó phục vụ `/health`, `/metrics` và các nhóm sau dưới `/api/v2`: tenant, bảo mật API, JWT, GraphQL, bot, giới hạn tần suất, uy tín IP, dữ liệu mối đe doạ, GeoIP, SIEM, syslog, webhook, sao lưu, cụm, gateway, Prometheus và OpenTelemetry. Cấu trúc cơ sở dữ liệu nằm trong [`migrations/`](migrations).

> [!WARNING]
> API này đang được phát triển. Nhiều dịch vụ còn đoạn mã `TODO` (phân tích GraphQL, kiểm tra JWT, gửi syslog, chuyển tiếp SIEM, đồng bộ cụm). Hãy coi đây là dịch vụ nội bộ và không mở cổng 8443 ra internet.

## Tích hợp

- [Máy chủ MCP](mcp_server/README.md): công cụ để trợ lý AI tạo ứng dụng, luật cho phép, luật chặn và đọc sự kiện tấn công
- [Ingress-NGINX](sdk/ingress-nginx/README.md): plugin cho lưu lượng ingress của Kubernetes
- [Plugin Kong](https://github.com/hitechcloudvn/kong-hitechcloud-vcwaf), [plugin Traefik](https://github.com/hitechcloudvn/traefik-hitechcloud-vcwaf), [thư viện OpenResty](https://github.com/hitechcloudvn/lua-resty-t1k), [thư viện Go](https://github.com/hitechcloudvn/t1k-go)
- [BlazeHTTP](https://github.com/hitechcloudvn/blazehttp): đo WAF chặn được bao nhiêu mẫu tấn công và chặn nhầm bao nhiêu yêu cầu bình thường

## Hỗ trợ

Mở [GitHub issue](https://github.com/hitechcloudvn/HiTechCloud_vCWAF/issues) khi gặp lỗi hoặc có câu hỏi. Với bản PRO, liên hệ HiTechCloud để biết gói và giá.

## Giấy phép

Xem [LICENSE.md](LICENSE.md) (GPL-3.0).

## Tài liệu dự án

[Giấy phép](LICENSE.md) · [Chính sách bảo mật](SECURITY.md) · [Đóng góp](CONTRIBUTING.md) · [Quy tắc ứng xử](CODE_OF_CONDUCT.md) · [Hỗ trợ](SUPPORT.md)
