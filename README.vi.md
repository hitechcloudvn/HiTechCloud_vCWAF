> [English](README.md) | **Tiếng Việt**

<p align="center">
  <img src="/images/banner.png" width="400" />
</p>

<h4 align="center">
  HiTechCloud vCWAF - Biến các ứng dụng web của bạn an toàn
</h4>

<p align="center">
  <a target="_blank" href="https://hitechwaf.vn/">🏠 Website</a> &nbsp; | &nbsp;
  <a target="_blank" href="https://docs.hitechwaf.vn/">📖 Tài liệu</a> &nbsp; | &nbsp;
  <a target="_blank" href="https://demo.hitechwaf.vn:9443/">🔍 Demo trực tiếp</a> &nbsp; | &nbsp;
  <a target="_blank" href="/README.md">English</a>
</p>

<h3 align="center">🏆 Thành tích</h3>

<p align="center">
  <a href="https://trendshift.io/repositories/30?utm_source=repository-badge&amp;utm_medium=badge&amp;utm_campaign=badge-repository-30" target="_blank" rel="noopener noreferrer">
    <img src="https://trendshift.io/api/badge/repositories/30" alt="hitechcloudvn/HiTechCloud_vCWAF — #1 GitHub Trending Repository" width="250" height="55" />
  </a>
  <a href="https://trendshift.io/repositories/30?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-30" target="_blank" rel="noopener noreferrer">
    <img src="https://trendshift.io/api/badge/trendshift/repositories/30/daily?language=Go" alt="hitechcloudvn/HiTechCloud_vCWAF — #1 Go Repository of the Day" width="250" height="55" />
  </a>
  <br /><br />
  <a href="https://trendshift.io/repositories/30?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-30" target="_blank" rel="noopener noreferrer">
    <img src="https://trendshift.io/api/badge/trendshift/repositories/30/weekly?language=Go" alt="hitechcloudvn/HiTechCloud_vCWAF — #1 Go Repository of the Week" width="250" height="55" />
  </a>
  <a href="https://trendshift.io/repositories/30?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-30" target="_blank" rel="noopener noreferrer">
    <img src="https://trendshift.io/api/badge/trendshift/repositories/30/monthly?language=Go" alt="hitechcloudvn/HiTechCloud_vCWAF — #9 Go Repository of the Month" width="250" height="55" />
  </a>
</p>

## 👋 GIỚI THIỆU

HiTechCloud vCWAF là **`WAF (Tường lửa ứng dụng web)`** tự lưu trữ để bảo vệ các ứng dụng web của bạn khỏi các cuộc tấn công và khai thác lỗ hổng.

Tường lửa ứng dụng web giúp bảo vệ các ứng dụng web bằng cách lọc và giám sát lưu lượng HTTP giữa ứng dụng web và Internet. WAF thường bảo vệ ứng dụng web khỏi các cuộc tấn công như `chèn SQL`, `XSS`, `chèn mã`, `chèn lệnh hệ điều hành`, `chèn CRLF`, `chèn ldap`, `chèn xpath`, `RCE`, `XXE`, `SSRF`, `traversal đường dẫn`, `backdoor`, `bruteforce`, `http-flood`, `lạm dụng bot`, v.v.

#### 💡 Nguyên lý hoạt động

<img src="/images/how-it-works.png" width="800" />

Bằng cách triển khai WAF trước ứng dụng web, một lớp khiên được đặt giữa ứng dụng web và Internet. Trong khi proxy bảo vệ danh tính của máy khách bằng một trung gian, WAF là một loại reverse-proxy, bảo vệ máy chủ khỏi bị lộ bằng cách cho các máy khách đi qua WAF trước khi đến máy chủ.

WAF bảo vệ các ứng dụng web của bạn bằng cách lọc, giám sát và chặn mọi lưu lượng HTTP/S độc hại đi tới ứng dụng web, đồng thời ngăn chặn mọi dữ liệu trái phép rời khỏi ứng dụng. WAF làm điều này bằng cách tuân theo một tập hợp chính sách giúp xác định lưu lượng nào là độc hại và lưu lượng nào là an toàn. Cũng như proxy hoạt động như một trung gian để bảo vệ danh tính của máy khách, WAF hoạt động tương tự nhưng đóng vai trò là trung gian reverse proxy bảo vệ máy chủ ứng dụng web khỏi máy khách có khả năng độc hại.

Các năng lực cốt lõi bao gồm:

- Phòng chống tấn công web
- Chủ động phòng chống lạm dụng bot
- Mã hoá HTML & JS
- Giới hạn tần suất theo IP
- Danh sách kiểm soát truy cập web

#### ⚡️ Ảnh chụp màn hình

| <img src="./images/screenshot-1.png" width=370 /> | <img src="./images/screenshot-2.png" width=370 /> |
| ------------------------------------------------- | ------------------------------------------------- | 
| <img src="./images/screenshot-3.png" width=370 /> | <img src="./images/screenshot-4.png" width=370 /> | 

Xem [Demo trực tiếp](https://demo.hitechwaf.vn:9443/)

## 🔥 TÍNH NĂNG

Danh sách các tính năng chính như sau:

- **`Chặn tấn công web`**
  - Phòng chống mọi loại tấn công web, như `chèn SQL`, `XSS`, `chèn mã`, `chèn lệnh hệ điều hành`, `chèn CRLF`, `XXE`, `SSRF`, `traversal đường dẫn`, v.v.
- **`Giới hạn tần suất`**
  - Bảo vệ ứng dụng web của bạn khỏi `tấn công DoS`, `thử bruteforce`, `lưu lượng tăng đột biến` và các loại lạm dụng khác bằng cách kiểm soát lưu lượng vượt quá giới hạn đã định.
- **`Xác thực Anti-Bot`**
  - Các thử thách Anti-Bot để bảo vệ trang web của bạn khỏi `tấn công bot`; người dùng thật sẽ được cho phép, trình thu thập và bot sẽ bị chặn.
- **`Xác thực mật khẩu`**
  - Khi bật xác thực mật khẩu, khách truy cập cần nhập mật khẩu, nếu không sẽ bị chặn.
- **`Bảo vệ động`**
  - Khi bật bảo vệ động, mã HTML và JS trong máy chủ web của bạn sẽ được mã hoá động trong mỗi lần truy cập.

#### 🧩 Minh hoạ

|                               | Người dùng hợp lệ                                  | Người dùng độc hại                                                 |
| ----------------------------- | --------------------------------------------------- | ---------------------------------------------------------------- | 
| **`Chặn tấn công web`**       | <img src="./images/skeleton.png" width=270 />       | <img src="./images/blocked-for-attack-detected.png" width=270 /> |
| **`Giới hạn tần suất`**       | <img src="./images/skeleton.png" width=270 />       | <img src="./images/blocked-for-access-too-fast.png" width=270 /> |
| **`Xác thực Anti-Bot`**       | <img src="./images/captcha-1.gif" width=270 />      | <img src="./images/captcha-2.gif" width=270 />                    |
| **`Xác thực mật khẩu`**       | <img src="./images/auth-1.gif" width=270 />         | <img src="./images/auth-2.gif" width=270 />                       |
| **`Bảo vệ động HTML`**        | <img src="./images/dynamic-html-1.png" width=270 /> | <img src="./images/dynamic-html-2.png" width=270 />               |
| **`Bảo vệ động JS`**          | <img src="./images/dynamic-js-1.png" width=270 />   | <img src="./images/dynamic-js-2.png" width=270 />                 | 

## 🚀 Bắt đầu nhanh

#### 📦 Cài đặt

Thông tin về cách cài đặt HiTechCloud vCWAF có trong [Hướng dẫn cài đặt](https://docs.hitechwaf.vn/en/GetStarted/Deploy)

#### ⚙️ Bảo vệ ứng dụng web

Xem [Cấu hình](https://docs.hitechwaf.vn/en/GetStarted/AddApplication)

## 📋 Thông tin thêm

#### Đánh giá hiệu quả

| Chỉ số            | ModSecurity, Cấp 1     | CloudFlare, Miễn phí   | HiTechCloud vCWAF, Balance | HiTechCloud vCWAF, Strict |
| ----------------- | -------------------- | -------------------- | ---------------------- | --------------------- |
| Tổng số mẫu       | 33669                | 33669                | 33669                  | 33669                 |
| **Phát hiện**     | 69.74%               | 10.70%               | 71.65%                 | **76.17%**            |
| **Dương tính giả**| 17.58%               | 0.07%                | **0.07%**              | 0.22%                 |
| **Độ chính xác**  | 82.20%               | 98.40%               | **99.45%**             | 99.38%                |


#### HiTechCloud vCWAF đã sẵn sàng cho sản phẩm chưa?

Có, HiTechCloud vCWAF đã sẵn sàng cho sản phẩm.

- Hơn 400.000 lượt cài đặt trên toàn thế giới
- Bảo vệ hơn 1.000.000 trang web
- Xử lý hơn 30.000.000.000 yêu cầu HTTP mỗi ngày

#### 🌟 Ghi nhận từ cộng đồng

- Được chấm **10.0/10** bởi [HelloGitHub](https://hellogithub.com/en/repository/0d07cfe266af4c25ba3eadf2c3d06f50)
- Được liệt kê trong [awesome-selfhosted](https://github.com/awesome-selfhosted/awesome-selfhosted)
- Được công nhận là tường lửa web mã nguồn mở phổ biến nhất trên GitHub

#### 🔌 Tích hợp hệ sinh thái

- [HiTechCloud vCWAF MCP Server](./mcp_server/README.md) để quản lý và điều khiển với sự hỗ trợ của AI
- Plugin [Ingress-NGINX](./sdk/ingress-nginx/README.md) để bảo vệ lưu lượng ingress Kubernetes
- Plugin [Kong Gateway](./sdk/kong/Readme.md) để bảo vệ API và dịch vụ

#### 🙋‍♂️ Cộng đồng

Để được hỗ trợ, vui lòng [mở một GitHub issue](https://github.com/hitechcloudvn/HiTechCloud_vCWAF/issues). Bạn cũng có thể theo dõi chúng tôi trên X để nhận tin tức và cập nhật.

<p align="left">
  <a target="_blank" href="https://x.com/hitechcloud_vcwf"><img src="https://img.shields.io/badge/X.com-000000?style=flat&logo=x&logoColor=white"></a>
</p>

#### 💪 Phiên bản PRO

HiTechCloud vCWAF PRO đã sẵn sàng! Liên hệ với chúng tôi để biết gói dịch vụ và bảng giá.

#### 📝 Giấy phép

Xem [Giấy phép](/LICENSE.md) để biết chi tiết.
