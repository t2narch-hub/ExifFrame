<p align="center">
  <img src="assets/logo256.png" width="128" alt="ExifFrame logo">
</p>

<h1 align="center">ExifFrame</h1>

<p align="center">
  Thêm khung viền và thông tin chụp (EXIF) cho ảnh.<br>Portable, chạy offline trên <b>Windows</b> và <b>macOS</b>.
</p>

<p align="center"><a href="README.md">English</a> · <b>Tiếng Việt</b></p>

<p align="center">
  <a href="https://github.com/t2narch-hub/ExifFrame/releases/latest/download/ExifFrame.exe"><b>⬇ Windows: ExifFrame.exe</b></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/t2narch-hub/ExifFrame/releases/latest/download/ExifFrame_macOS.zip"><b>⬇ macOS: ExifFrame_macOS.zip</b></a>
  <br><sub>Luôn là bản mới nhất</sub>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="License: MIT"></a>
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/t2narch-hub/ExifFrame" alt="Latest release"></a>
</p>

![ExifFrame, giao diện tối](docs/screenshot.png)

<details>
<summary>Giao diện sáng</summary>

![Giao diện sáng](docs/screenshot-light.png)

</details>

### Bốn bố cục

![Bốn bố cục](docs/layouts.jpg)

<sub>Ảnh và thông số chụp trong hình là dữ liệu mẫu.</sub>

## Tính năng

- **4 bố cục**: Giữa (kiểu "Shot on …"), Hai bên, 1 dòng, Chỉ viền
- Khung trắng / đen / màu tùy ý; chỉnh viền, vùng chữ, tỉ lệ khung (1:1, 4:5, 9:16…), bóng đổ, bo góc, font, định dạng ngày
- Tự đọc EXIF: hãng, máy, ống kính, tiêu cự, khẩu độ, tốc độ, ISO, ngày chụp
- **Preset theo dòng máy**: gán preset cho từng máy ảnh, tự áp khi mở ảnh của máy đó; xuất / nhập file preset; preset giữ nguyên khi lên phiên bản mới
- Sửa tay tên máy / thông số / ngày cho tất cả ảnh, cho cùng dòng máy, hoặc từng ảnh
- Chọn nhiều ảnh để xuất (tick, Ctrl/⌘+click, Shift+click), xuất tất cả, reset danh sách
- Xuất hàng loạt vào thư mục `yymmdd_exif_styled_photos`, giữ nguyên EXIF gốc
- Ảnh được xử lý hoàn toàn trên máy, không gửi lên mạng
- **Giao diện tối / sáng**: nút mặt trời / mặt trăng trên thanh trên cùng
- **Giao diện tiếng Anh / tiếng Việt**: nút `EN | VI` trên thanh trên cùng (mặc định tiếng Anh)
- **Tự cập nhật**: khi mở app và có mạng, ExifFrame tự kiểm tra bản mới trên GitHub Releases, tải về, thay bản cũ tại chỗ và mở lại. Bấm vào số phiên bản cạnh logo để kiểm tra thủ công

## Cài đặt

**Windows 10/11** — tải [**ExifFrame.exe**](https://github.com/t2narch-hub/ExifFrame/releases/latest/download/ExifFrame.exe) và chạy luôn, không cần giải nén hay cài đặt.
Nên đặt file exe vào một thư mục riêng (vd. `Documents\ExifFrame`), vì ảnh xuất ra nằm trong thư mục `output` cạnh exe.
Cần Microsoft Edge WebView2 Runtime (có sẵn trên Windows 10/11 cập nhật).
Lần đầu chạy, nếu Windows SmartScreen cảnh báo: bấm *More info* → *Run anyway*.

**macOS 11+** (Apple Silicon & Intel) — tải [**ExifFrame_macOS.zip**](https://github.com/t2narch-hub/ExifFrame/releases/latest/download/ExifFrame_macOS.zip), giải nén, kéo `ExifFrame.app` vào Applications.
App chưa được Apple notarize nên lần đầu mở: *System Settings → Privacy & Security → Open Anyway*, hoặc chạy `xattr -cr /Applications/ExifFrame.app`.

| | Windows | macOS |
|---|---|---|
| Ảnh xuất | thư mục `output` cạnh exe | `~/Pictures/ExifFrame` |
| Preset | `%APPDATA%\ExifFrame\presets.json` | `~/Library/Application Support/ExifFrame/presets.json` |

## Cách dùng

1. **Thêm ảnh**: kéo thả vào cửa sổ hoặc bấm **+ Thêm ảnh**.
2. **Chọn kiểu khung** ở khung bên trái: dùng preset có sẵn hoặc tự chỉnh bố cục, khung, chữ.
3. **Xuất**: *Xuất ảnh này*, *Xuất đã chọn* hoặc *Xuất tất cả*. Bấm **📂 Thư mục output** để mở. Ảnh gốc không bị thay đổi.

**Preset theo dòng máy**: chỉnh khung như ý, gõ tên rồi bấm **+ Lưu mới**. Sau đó mở một ảnh chụp từ máy đó, chọn preset và bấm **🔗 Gán cho máy**. Từ đó ảnh của máy này tự áp preset.

## Build từ mã nguồn

Cần Go 1.24+, python3, zip (tùy chọn: [`rcodesign`](https://github.com/indygreg/apple-platform-rs) để ký ad-hoc app macOS).

```bash
scripts/build.sh 1.05     # -> dist/ExifFrame.exe, dist/ExifFrame_macOS.zip
```

Toàn bộ build chạy được trên Linux (không cần cgo / Xcode). Phát hành bản mới: đổi `var version` trong `main.go` rồi push lên `main` — workflow `Release` tự build, tạo tag + bản phát hành, và các app đã cài sẽ tự cập nhật.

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

[MIT](LICENSE) © 2026 Tu Thanh Nhan
