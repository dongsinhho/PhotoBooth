# Hướng dẫn dùng thử PhotoBooth trên Windows

PhotoBooth là phần mềm mã nguồn mở dành cho người tự làm booth. Bản 0.1.0-preview.2 là bản thử nghiệm sớm: hãy dùng máy thử và ảnh thử, không phụ thuộc vào ứng dụng trong sự kiện quan trọng.

Nếu bạn muốn xem từng bước kèm hình minh họa, hãy mở [hướng dẫn trên trang PhotoBooth](https://dongsinhho.github.io/PhotoBooth/). Trang cũng có phần hướng dẫn riêng cho người vận hành booth.

## Trước khi tải

- Cần Windows 11 x64, Microsoft Edge WebView2 Runtime, camera tương thích và đủ dung lượng lưu ảnh. Logitech B525 đã được kiểm tra trên một máy Windows 11; camera khác cần thử riêng.
- **Bộ cài chưa được ký**, Windows có thể hiện cảnh báo. Kiểm tra nguồn tải và tự quyết định có cài trên máy thử hay không.
- **Lần cài đầu có thể thay đổi SMB trên toàn máy sau khi xác nhận**, khiến chia sẻ tệp, máy in hoặc quản trị từ xa phụ thuộc SMB không hoạt động. Đọc kỹ hộp thoại; không cài nếu thay đổi này không phù hợp. Sao lưu dữ liệu trước khi thử.
- Ảnh lưu cục bộ theo mặc định. Máy in vật lý, cloud và thanh toán chưa thuộc phạm vi đã nghiệm thu của bản này. SignPath Foundation chưa chấp nhận hồ sơ và chưa ký bộ cài.

## Tải và kiểm tra

1. Mở [trang phát hành preview](https://github.com/dongsinhho/PhotoBooth/releases/tag/v0.1.0-preview.2), đọc cảnh báo và tải `PhotoBooth-0.1.0-preview.2-Setup.exe` cùng tệp `.sha256`.
2. Trong PowerShell tại thư mục tải, chạy `Get-FileHash .\PhotoBooth-0.1.0-preview.2-Setup.exe -Algorithm SHA256` và so sánh với nội dung tệp `.sha256`. Hai giá trị phải giống nhau. Checksum giúp kiểm tra tệp có khớp bản công bố, **không thay thế chữ ký nhà phát hành**.
3. Nếu đồng ý với các thay đổi được trình cài đặt mô tả, chạy Setup và làm theo hướng dẫn. Nếu không phù hợp, dừng cài đặt.

## Trải nghiệm

1. Kết nối camera và đóng các ứng dụng khác đang dùng camera. Mở PhotoBooth, hoàn tất thiết lập người vận hành nếu được yêu cầu.
2. Bắt đầu phiên, chụp ảnh thử, chọn ảnh, khung và bộ lọc, xem trước rồi xác nhận lưu.
3. Mở ảnh JPEG đã lưu và kiểm tra bố cục, độ sáng, chất lượng và nơi lưu. Có thể thử lại sau khi khởi động lại ứng dụng. Không sử dụng ảnh khách thật nếu chưa có sự đồng ý phù hợp.
4. Nếu muốn gỡ, dùng mục Ứng dụng của Windows; sao lưu dữ liệu PhotoBooth dưới `%LOCALAPPDATA%\PhotoBooth` trước. Việc gỡ ứng dụng không được coi là tự động khôi phục mọi thay đổi SMB.

## Gửi phản hồi

Tạo [báo lỗi hoặc báo cáo tương thích](https://github.com/dongsinhho/PhotoBooth/issues/new/choose): cho biết bản Windows, model camera, các bước, kết quả mong đợi và kết quả thực tế. Ảnh chụp màn hình chỉ gửi khi đã xóa nội dung riêng tư; không gửi ảnh khách, mã PIN, mật khẩu hoặc cấu hình nhạy cảm. Xem thêm [xử lý sự cố Windows](troubleshooting/WINDOWS_TROUBLESHOOTING.md).
