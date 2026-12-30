<p align="center"><img src="images/banner-vi.png" alt="HiTechCloud vCWAF"></p>

# Showcase: HiTechCloud vCWAF

[English](SHOWCASE.md) · **Tiếng Việt** · [Về README](../../README.vi.md)

Tường lửa ứng dụng web tự vận hành, lọc lưu lượng HTTP trước khi tới website.

Tải về: [PowerPoint](hitechcloud_vcwaf-vi.pptx) · [PDF](hitechcloud_vcwaf-vi.pdf)

## Lọc trước khi tới ứng dụng

| Trước đây | Với dự án này |
| --- | --- |
| Yêu cầu tấn công đi thẳng vào mã ứng dụng | Reverse proxy hỏi bộ phát hiện trước rồi mới chuyển tiếp |
| Mỗi website phải tự có luật bảo vệ riêng | Một trang quản trị cho mọi ứng dụng được bảo vệ |
| Đã có gateway thì phải thêm một lớp proxy | Plugin Kong, Traefik, OpenResty gọi thẳng bộ phát hiện |

## Tường lửa xử lý những gì

<img src="images/features-vi.png" alt="Phát hiện tấn công web; Giới hạn tần suất; Thử thách bot; Xác thực truy cập; Bảo vệ động; Máy chủ MCP">

## Đường đi của một yêu cầu

<img src="images/flow-vi.png" alt="Người dùng → Proxy → Bộ phát hiện → Kết luận → Trang quản trị">

## Container và thư mục

| Thành phần | Nhiệm vụ |
| --- | --- |
| mgt | Trang quản trị web và API quản lý, mở ở cổng 9443 |
| detect | Bộ phát hiện, kiểm tra nội dung yêu cầu |
| tengine | Reverse proxy chuyển lưu lượng |
| postgres, luigi, fvm, chaos | Cơ sở dữ liệu và dịch vụ phụ của trang quản trị, proxy |
| extended | API Go ở cổng 8443: tenant, sao lưu, webhook, số đo và các nhóm khác |
| mcp_server/ | Máy chủ MCP ở cổng 5678 cho trợ lý AI |
| sdk/, blazehttp/ | Plugin gateway và công cụ kiểm thử WAF, phần lớn là git submodule |

## Chạy bằng Docker Compose

1. Clone repo kèm submodule
2. Tạo .env với thông tin image, dải mạng và cơ sở dữ liệu
3. Chạy docker compose up -d rồi mở cổng 9443
4. Thêm ứng dụng đầu tiên trong trang quản trị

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

## Trước khi mở ra ngoài

- **API mở rộng chưa xong.** Phân tích GraphQL, kiểm tra JWT, syslog, SIEM và đồng bộ cụm vẫn còn đoạn mã TODO
- **Giữ cổng 8443 trong mạng riêng.** API mở rộng còn đang phát triển, chỉ cho mạng tin cậy truy cập
- **Phải tự đặt bí mật.** Đặt mật khẩu cơ sở dữ liệu và khoá JWT, tệp compose chỉ có giá trị tạm cho khoá JWT

## Xem trước bài giới thiệu

[<img src="images/deck-vi.png" alt="Xem trước bài giới thiệu">](hitechcloud_vcwaf-vi.pdf)
