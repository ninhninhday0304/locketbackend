# LOCKET CAMERA & FRAME ENGINE - SOURCE DEV KIT
> Thư mục mã nguồn chuẩn độc lập dành cho lập trình viên phát triển Lưới chọn, Khung viền & Bộ lọc AI Locket.

---

## 1. MÃ NGUỒN CHÍNH TRONG GÓI NÀY
Bạn có toàn quyền đọc, nghiên cứu và chỉnh sửa các file mã nguồn sau:

1. **`camera_filter_config.json`**:
   - Quản lý thanh cuộn tròn ở dưới đáy camera trên app Locket của iPhone.
   - Sửa trường `pickerFilters` để đổi thứ tự xuất hiện các khung từ trái sang phải.
   - Thêm đối tượng mới vào `remoteFilters` để tạo khung mới (đặt tên, icon, màu nút chụp tròn trên iPhone).

2. **`catalog_frames.json`**:
   - Danh mục metadata toàn bộ các khung viền hiện có của hệ thống.

3. **`locket_composite_filter.php`**:
   - Thuật toán nhận ảnh chụp từ camera iPhone $\rightarrow$ crop tỷ lệ 1:1 hoặc 3:4 $\rightarrow$ ghép khung viền PNG trong suốt lên trên.
   - Thuật toán ghép Photobooth Hàn Quốc 4 ô (4-cut haru), xử lý ô placeholder chờ chụp.

4. **`ai_filter_handler.php`**:
   - Logic nhận ảnh chụp chân dung và gọi API AI (Nano-Banana-2 / Flux Inpainting).
   - Bộ Prompt Map `$FILTER_PROMPTS_MAP` và Tiền tố giữ khuôn mặt `$FILTER_SYSTEM_PREFIX`.

5. **`assets/frames/`**:
   - Thư mục chứa 87+ file ảnh PNG khung viền trong suốt chuẩn kích thước của app.

---

## 2. CÁCH CHẠY THỬ TRÊN MÁY TÍNH (LOCALHOST)
Mở terminal trong thư mục này và chạy lệnh:
```bash
php -S 0.0.0.0:8080 router.php
```
Truy cập trình duyệt: `http://localhost:8080` để xem giao diện quản lý.

---

## 3. CÁCH KẾT NỐI IPHONE VÀO ĐỂ TEST TRỰC TIẾP TRÊN APP LOCKET

### Cách 1: Sử dụng Shadowrocket / Loon trên iPhone (Khuyên dùng)
1. Trên iPhone, bật Shadowrocket / Loon.
2. Thêm rule Map Local hoặc URL Rewrite:
   - `cloudfunctions.net/getFilters` $\rightarrow$ `http://<IP_MÁY_BẠN>:8080/getFilters`
   - `cloudfunctions.net/generateFilteredImage` $\rightarrow$ `http://<IP_MÁY_BẠN>:8080/generateFilteredImage`
3. Mở app Locket trên iPhone: Màn hình camera sẽ tải trực tiếp lưới khung từ file `camera_filter_config.json` trên máy tính của bạn!

### Cách 2: Sử dụng Cloudflare Tunnel hoặc Ngrok
1. Chạy lệnh: `cloudflared tunnel --url http://localhost:8080`
2. Bạn sẽ có 1 đường link HTTPS (ví dụ `https://your-tunnel.trycloudflare.com`).
3. Dùng link này để cấu hình cho iPhone gọi vào trực tiếp trên cả mạng 4G.
