//go:build windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

func runUI(url, base string) bool {
	opts := webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  webviewDataDir(base),
		WindowOptions: webview2.WindowOptions{
			Title:  "ExifFrame",
			Width:  1400,
			Height: 900,
			IconId: 1,
			Center: true,
		},
	}
	w := webview2.NewWithOptions(opts)
	// right after a self-update the previous window may still be releasing the WebView2 profile
	for i := 0; w == nil && hasArg("--updated") && i < 8; i++ {
		time.Sleep(time.Second)
		w = webview2.NewWithOptions(opts)
	}
	if w == nil {
		msg := "ExifFrame could not open its window.\n" +
			"Microsoft Edge WebView2 Runtime is required (included in up-to-date Windows 10/11).\n" +
			"Click OK to open the WebView2 download page.\n\n" +
			"Không khởi động được cửa sổ ExifFrame. Máy cần Microsoft Edge WebView2 Runtime.\n" +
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
