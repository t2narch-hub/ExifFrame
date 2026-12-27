<p align="center">
  <img src="assets/logo256.png" width="128" alt="ExifFrame logo">
</p>

<h1 align="center">ExifFrame</h1>

<p align="center">
  Add clean borders and EXIF shooting info to your photos.<br>Portable and offline, for <b>Windows</b> and <b>macOS</b>.
</p>

<p align="center"><b>English</b> · <a href="README.vi.md">Tiếng Việt</a></p>

<p align="center">
  <a href="https://github.com/t2narch-hub/ExifFrame/releases/latest/download/ExifFrame.exe"><b>⬇ Windows: ExifFrame.exe</b></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/t2narch-hub/ExifFrame/releases/latest/download/ExifFrame_macOS.zip"><b>⬇ macOS: ExifFrame_macOS.zip</b></a>
  <br><sub>Always the latest version</sub>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="License: MIT"></a>
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/t2narch-hub/ExifFrame" alt="Latest release"></a>
</p>

![ExifFrame, dark theme](docs/screenshot.png)

<details>
<summary>Light theme</summary>

![Light theme](docs/screenshot-light.png)

</details>

### Four layouts

![Four layouts](docs/layouts.jpg)

<sub>The pictures and shooting info shown here are generated samples.</sub>

## Features

- **4 layouts**: Center ("Shot on …"), Split, One line, Border only
- White, black or any custom frame color; adjustable borders, text area, aspect ratio (1:1, 4:5, 9:16…), shadow, corner radius, font and date format
- Reads EXIF automatically: brand, camera, lens, focal length, aperture, shutter speed, ISO, date taken
- **Presets per camera model**: assign a preset to a camera and it is applied whenever you open a photo from it. Presets can be exported and imported, and are kept when the app updates
- Manual override of camera name, shooting info and date: for all photos, for one camera model, or for a single photo
- Select several photos to export, or export everything at once; the original EXIF is kept in exported files by default
- Photos are processed entirely on your computer and never uploaded
- **Dark and light themes**, **English and Vietnamese** interface
- **Self-updating** from GitHub Releases

## Install

### Windows 10/11

1. Download [**ExifFrame.exe**](https://github.com/t2narch-hub/ExifFrame/releases/latest/download/ExifFrame.exe). There is nothing to unzip or install.
2. Put it in a folder of its own (e.g. `Documents\ExifFrame`), because exported photos go to an `output` folder next to the exe.
3. Run it. If Windows SmartScreen shows a warning the first time, click *More info* → *Run anyway*.

Microsoft Edge WebView2 Runtime is required; it is already included in up-to-date Windows 10/11.

### macOS 11+ (Apple Silicon & Intel)

1. Download [**ExifFrame_macOS.zip**](https://github.com/t2narch-hub/ExifFrame/releases/latest/download/ExifFrame_macOS.zip), unzip it and drag `ExifFrame.app` to Applications.
2. The app is not notarized by Apple, so macOS blocks it the first time. Go to *System Settings → Privacy & Security → Open Anyway*, or run `xattr -cr /Applications/ExifFrame.app` in Terminal.

## How to use

1. **Add photos**: drag and drop them into the window, or click **+ Add photos**. JPGs straight from a camera or phone work best, since they contain EXIF.
2. **Choose a look** in the left panel: a preset, or your own layout, frame and text settings. The preview updates as you go.
3. **Export**:
   - **Export this photo** saves the current photo to the output folder.
   - **Export selected** saves only the photos you picked. Tick the box on a thumbnail, Ctrl/⌘+click to add photos one by one, or Shift+click for a range.
   - **Export all** saves the whole list.

   Selected and all exports go to a dated subfolder, `yymmdd_exif_styled_photos`. Click **📂 Output folder** to open it. Your original files are never changed.

**Presets for each camera**

1. Adjust the settings, type a name and click **+ Save new**.
2. Open a photo taken with that camera, select the preset and click **🔗 Assign to camera**.
3. Keep **Auto-apply preset by camera model** on. Photos from that camera now get the preset automatically, even in a mixed batch.

To move presets to another computer, use **⬇ Export presets** and **⬆ Import presets**.

**Missing or wrong info?** Fill in the **Manual override** fields. Leave a field empty to use the EXIF value.

**Theme, language, updates**: the buttons in the top bar switch between dark and light, and between EN and VI. ExifFrame checks for a new version when it starts; click the version number next to the logo to check manually.

### Where files are stored

| | Windows | macOS |
|---|---|---|
| Exported photos | `output` folder next to the exe | `~/Pictures/ExifFrame` |
| Presets | `%APPDATA%\ExifFrame\presets.json` | `~/Library/Application Support/ExifFrame/presets.json` |

## Build from source

Requires Go 1.24+, python3 and zip (optional: [`rcodesign`](https://github.com/indygreg/apple-platform-rs) to ad-hoc sign the macOS app).

```bash
scripts/build.sh 1.05     # -> dist/ExifFrame.exe, dist/ExifFrame_macOS.zip
```

The whole build runs on Linux (no cgo or Xcode needed). To release a new version, change `var version` in `main.go` and push to `main`: the `Build & Release` workflow builds it, creates the tag and release, and installed apps update themselves.

| File | Purpose |
|---|---|
| `index.html` | Interface and all image processing (reading EXIF, drawing the frame, writing JPEG) |
| `main.go` | Local server on `127.0.0.1`, saves photos and presets |
| `update.go` | Self-update from GitHub Releases |
| `ui_windows.go` | Native window using WebView2 |
| `ui_darwin.go` | Native window using NSWindow + WKWebView (via purego) |
| `rsrc_windows_amd64.syso` | Icon and version info for the exe |

## License

[MIT](LICENSE) © 2026 Tu Thanh Nhan
