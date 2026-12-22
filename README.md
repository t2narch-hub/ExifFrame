<p align="center">
  <img src="assets/logo256.png" width="128" alt="ExifFrame logo">
</p>

<h1 align="center">ExifFrame</h1>

<p align="center">
  Thêm khung viền và thông tin chụp (EXIF) cho ảnh — portable, chạy offline trên <b>Windows</b> và <b>macOS</b>.<br>
  <i>Add clean borders and EXIF shooting info to your photos — portable, offline, Windows &amp; macOS.</i>
</p>

<p align="center">
  <a href="../../releases/latest"><b>⬇ Tải bản mới nhất / Download latest release</b></a>
</p>

![ExifFrame](docs/screenshot.png)

## Tính năng

- **4 bố cục**: Giữa (kiểu "Shot on …"), Hai bên, 1 dòng, Chỉ viền
- Khung trắng / đen / màu tùy ý; chỉnh viền, vùng chữ, tỉ lệ khung (1:1, 4:5, 9:16…), bóng đổ, bo góc, font, định dạng ngày
- Tự đọc EXIF: hãng, máy, ống kính, tiêu cự, khẩu độ, tốc độ, ISO, ngày chụp
- **Preset theo dòng máy**: gán preset cho từng máy ảnh, tự áp khi mở ảnh của máy đó; xuất / nhập file preset; preset giữ nguyên khi lên phiên bản mới
- Sửa tay tên máy / thông số / ngày cho tất cả ảnh, cho cùng dòng máy, hoặc từng ảnh
- Chọn nhiều ảnh để xuất (tick, Ctrl/⌘+click, Shift+click), xuất tất cả, reset danh sách
- Xuất hàng loạt vào thư mục `yymmdd_exif_styled_photos`, giữ nguyên EXIF gốc
- Ảnh được xử lý hoàn toàn trên máy, không gửi lên mạng
- **Giao diện tiếng Anh / tiếng Việt**: nút `EN | VI` trên thanh trên cùng (mặc định tiếng Anh)
- **Tự cập nhật**: khi mở app và có mạng, ExifFrame tự kiểm tra bản mới trên GitHub Releases, tải về, thay bản cũ tại chỗ và mở lại. Bấm vào số phiên bản cạnh logo để kiểm tra thủ công

## Cài đặt

Tải file zip trong mục [Releases](../../releases/latest).

**Windows 10/11** — giải nén, chạy `ExifFrame.exe`. Cần Microsoft Edge WebView2 Runtime (có sẵn trên Windows 10/11 cập nhật).
Nếu gặp cảnh báo SmartScreen: chuột phải file zip → *Properties* → tick **Unblock** → OK rồi mới giải nén (hoặc bấm *More info* → *Run anyway*).

**macOS 11+** (Apple Silicon & Intel) — giải nén, kéo `ExifFrame.app` vào Applications.
App chưa được Apple notarize nên lần đầu mở: *System Settings → Privacy & Security → Open Anyway*, hoặc chạy `xattr -cr /Applications/ExifFrame.app`.

| | Windows | macOS |
|---|---|---|
| Ảnh xuất | thư mục `output` cạnh exe | `~/Pictures/ExifFrame` |
| Preset | `%APPDATA%\ExifFrame\presets.json` | `~/Library/Application Support/ExifFrame/presets.json` |

## Build từ mã nguồn

Cần Go 1.24+, python3, zip (tùy chọn: [`rcodesign`](https://github.com/indygreg/apple-platform-rs) để ký ad-hoc app macOS).

```bash
scripts/build.sh 1.01     # -> dist/ExifFrame_v1.01_Windows.zip, dist/ExifFrame_v1.01_macOS.zip
```

Toàn bộ build chạy được trên Linux (không cần cgo / Xcode). Phát hành bản mới: đổi `var version = "v1.02"` trong `main.go` rồi push lên `main` — workflow `Release` tự build, tạo tag + bản phát hành, và các app đã cài sẽ tự cập nhật.

### Cấu trúc

| File | Vai trò |
|---|---|
| `index.html` | Giao diện + toàn bộ xử lý ảnh (đọc EXIF, vẽ khung, ghi JPEG) |
| `main.go` | Server cục bộ `127.0.0.1`, lưu ảnh / preset |
| `update.go` | Tự cập nhật từ GitHub Releases (kiểm tra, tải, thay app, mở lại) |
| `ui_windows.go` | Cửa sổ native bằng WebView2 |
| `ui_darwin.go` | Cửa sổ native NSWindow + WKWebView (qua purego) |
| `rsrc_windows_amd64.syso` | Icon + thông tin phiên bản cho exe |

## License

[MIT](LICENSE) © 2026 Van Phan
