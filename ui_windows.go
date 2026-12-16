//go:build windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

func runUI(url, base string) bool {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  webviewDataDir(base),
		WindowOptions: webview2.WindowOptions{
			Title:  "ExifFrame - Khung ảnh & thông tin EXIF",
			Width:  1400,
			Height: 900,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		msg := "Không khởi động được cửa sổ ExifFrame.\n\n" +
			"Máy bạn cần Microsoft Edge WebView2 Runtime (Windows 10/11 thường có sẵn).\n" +
			"Bấm OK để mở trang tải WebView2."
		messageBox("ExifFrame", msg)
		openPath("https://developer.microsoft.com/microsoft-edge/webview2/#download")
		return true
	}
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
	return true
}

func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0,
		uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x40)
}

// Shared WebView2 profile so last-used settings survive version upgrades.
func webviewDataDir(base string) string {
	if d, err := os.UserCacheDir(); err == nil { // %LOCALAPPDATA%
		p := filepath.Join(d, "ExifFrame", "webview")
		if os.MkdirAll(p, 0755) == nil {
			return p
		}
	}
	return filepath.Join(base, "ExifFrame_data")
}
