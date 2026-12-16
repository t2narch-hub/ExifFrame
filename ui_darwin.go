//go:build darwin

package main

// Native macOS window (NSWindow + WKWebView) built with purego, so no cgo / Xcode is
// needed to compile. If a native start ever crashes, the next launch falls back to the
// default browser automatically.

import (
	"os"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func init() { runtime.LockOSThread() } // AppKit must run on the main thread

type nsPoint struct{ X, Y float64 }
type nsSize struct{ Width, Height float64 }
type nsRect struct {
	Origin nsPoint
	Size   nsSize
}

var sel = objc.RegisterName

func cls(n string) objc.ID   { return objc.ID(objc.GetClass(n)) }
func nsstr(s string) objc.ID { return cls("NSString").Send(sel("stringWithUTF8String:"), s) }
func newObj(n string) objc.ID {
	return cls(n).Send(sel("alloc")).Send(sel("init"))
}

// callBlock invokes an Objective-C block received from the system with one object argument.
func callBlock(b objc.Block, arg objc.ID) {
	if b == 0 {
		return
	}
	invoke := *(*uintptr)(unsafe.Add(unsafe.Pointer(uintptr(b)), 16)) // Block_layout.invoke
	purego.SyscallN(invoke, uintptr(b), uintptr(arg))
}

func runUI(url, base string) bool {
	state := appDataDir()
	if state == "" {
		state = os.TempDir()
	}
	os.MkdirAll(state, 0755)
	marker := filepath.Join(state, "native_ui_starting")
	if _, err := os.Stat(marker); err == nil {
		os.Remove(marker) // last native start did not survive -> use the browser this time
		return false
	}
	os.WriteFile(marker, []byte(version), 0644)
	go func() { time.Sleep(8 * time.Second); os.Remove(marker) }()

	if _, err := purego.Dlopen("/System/Library/Frameworks/Cocoa.framework/Cocoa", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		os.Remove(marker)
		return false
	}
	if _, err := purego.Dlopen("/System/Library/Frameworks/WebKit.framework/WebKit", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		os.Remove(marker)
		return false
	}

	app := cls("NSApplication").Send(sel("sharedApplication"))
	app.Send(sel("setActivationPolicy:"), 0) // regular app: Dock icon + menu bar

	// App delegate: quit when the window is closed.
	appDel, err := objc.RegisterClass("EFAppDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"), Fn: func(self objc.ID, cmd objc.SEL, sender objc.ID) bool { return true }},
	})
	if err == nil {
		app.Send(sel("setDelegate:"), objc.ID(appDel).Send(sel("alloc")).Send(sel("init")))
	}

	// WKUIDelegate: makes <input type=file> open a native Finder panel.
	uiDel, _ := objc.RegisterClass("EFUIDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler:"),
			Fn: func(self objc.ID, cmd objc.SEL, webView, params, frame objc.ID, handler objc.Block) {
				panel := cls("NSOpenPanel").Send(sel("openPanel"))
				panel.Send(sel("setAllowsMultipleSelection:"), objc.Send[bool](params, sel("allowsMultipleSelection")))
				panel.Send(sel("setCanChooseDirectories:"), false)
				panel.Send(sel("setCanChooseFiles:"), true)
				var urls objc.ID
				if objc.Send[int](panel, sel("runModal")) == 1 {
					urls = panel.Send(sel("URLs"))
				}
				callBlock(handler, urls)
			}},
	})

	buildMenu(app)

	// Window sized to the screen.
	w, h := 1360.0, 860.0
	if scr := cls("NSScreen").Send(sel("mainScreen")); scr != 0 {
		vf := objc.Send[nsRect](scr, sel("visibleFrame"))
		if vf.Size.Width > 0 {
			w = min(w, vf.Size.Width*0.94)
			h = min(h, vf.Size.Height*0.94)
		}
	}
	rect := nsRect{nsPoint{0, 0}, nsSize{w, h}}
	const style = 1 | 2 | 4 | 8 // titled | closable | miniaturizable | resizable
	win := cls("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), rect, uint(style), uint(2), false)
	win.Send(sel("setReleasedWhenClosed:"), false)
	win.Send(sel("setTitle:"), nsstr("ExifFrame"))
	win.Send(sel("setMinSize:"), nsSize{900, 600})
	win.Send(sel("center"))

	conf := newObj("WKWebViewConfiguration")
	wv := cls("WKWebView").Send(sel("alloc")).Send(sel("initWithFrame:configuration:"), rect, conf)
	if uiDel != 0 {
		wv.Send(sel("setUIDelegate:"), objc.ID(uiDel).Send(sel("alloc")).Send(sel("init")))
	}
	win.Send(sel("setContentView:"), wv)

	nsurl := cls("NSURL").Send(sel("URLWithString:"), nsstr(url))
	wv.Send(sel("loadRequest:"), cls("NSURLRequest").Send(sel("requestWithURL:"), nsurl))

	win.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	app.Send(sel("activateIgnoringOtherApps:"), true)
	app.Send(sel("run")) // returns only via terminate (which exits the process)
	return true
}

func buildMenu(app objc.ID) {
	bar := newObj("NSMenu")
	add := func(title string, items [][3]string) {
		top := newObj("NSMenuItem")
		bar.Send(sel("addItem:"), top)
		m := cls("NSMenu").Send(sel("alloc")).Send(sel("initWithTitle:"), nsstr(title))
		for _, it := range items {
			if it[0] == "-" {
				m.Send(sel("addItem:"), cls("NSMenuItem").Send(sel("separatorItem")))
				continue
			}
			m.Send(sel("addItemWithTitle:action:keyEquivalent:"), nsstr(it[0]), sel(it[1]), nsstr(it[2]))
		}
		top.Send(sel("setSubmenu:"), m)
	}
	add("ExifFrame", [][3]string{
		{"Ẩn ExifFrame", "hide:", "h"},
		{"-", "", ""},
		{"Thoát ExifFrame", "terminate:", "q"},
	})
	add("Sửa", [][3]string{
		{"Hoàn tác", "undo:", "z"},
		{"Làm lại", "redo:", "Z"},
		{"-", "", ""},
		{"Cắt", "cut:", "x"},
		{"Sao chép", "copy:", "c"},
		{"Dán", "paste:", "v"},
		{"Chọn tất cả", "selectAll:", "a"},
	})
	add("Cửa sổ", [][3]string{
		{"Thu nhỏ", "performMiniaturize:", "m"},
		{"Phóng to", "performZoom:", ""},
		{"Đóng", "performClose:", "w"},
	})
	app.Send(sel("setMainMenu:"), bar)
}
