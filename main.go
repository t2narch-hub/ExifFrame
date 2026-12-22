package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed index.html
var indexHTML []byte

// version is set at build time from the release tag (scripts/build.sh -X main.version=...).
var version = "v1.01"

var outDir string
var token string

func main() {
	exe, err := os.Executable()
	base := "."
	if err == nil {
		base = filepath.Dir(exe)
	}
	outDir = filepath.Join(base, "output")
	if runtime.GOOS == "darwin" {
		// inside an .app bundle: never write next to the executable
		if home, err := os.UserHomeDir(); err == nil {
			outDir = filepath.Join(home, "Pictures", "ExifFrame")
		}
	}
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		outDir = os.Args[1]
	}
	presetFile := resolvePresetFile(base)
	mirrorFile := filepath.Join(base, "presets.json")
	if runtime.GOOS == "darwin" {
		mirrorFile = presetFile
	}

	b := make([]byte, 12)
	rand.Read(b)
	token = hex.EncodeToString(b)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		w.Write(indexHTML)
	})
	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"outDir": outDir, "version": version, "presetFile": presetFile})
	})
	mux.HandleFunc("/api/save", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !auth(w, r) {
			return
		}
		name := filepath.Base(strings.ReplaceAll(r.URL.Query().Get("name"), "\\", "/"))
		if name == "" || name == "." || name == "/" {
			name = "photo_frame.jpg"
		}
		dir := outDir
		if sub := filepath.Base(strings.ReplaceAll(r.URL.Query().Get("dir"), "\\", "/")); sub != "" && sub != "." && sub != "/" && sub != ".." {
			dir = filepath.Join(outDir, sub)
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		ext := filepath.Ext(name)
		stem := strings.TrimSuffix(name, ext)
		p := filepath.Join(dir, name)
		for i := 1; ; i++ {
			if _, err := os.Stat(p); os.IsNotExist(err) {
				break
			}
			p = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
		}
		f, err := os.Create(p)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		_, err = io.Copy(f, http.MaxBytesReader(w, r.Body, 300<<20))
		f.Close()
		if err != nil {
			os.Remove(p)
			http.Error(w, err.Error(), 500)
			return
		}
		fmt.Println("Saved:", p)
		json.NewEncoder(w).Encode(map[string]string{"path": p})
	})
	mux.HandleFunc("/api/presets", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
			if err != nil || !json.Valid(data) {
				http.Error(w, "invalid preset data", 400)
				return
			}
			tmp := presetFile + ".tmp"
			if err := os.WriteFile(tmp, data, 0644); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			if err := os.Rename(tmp, presetFile); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			// portable copy next to the exe (so a USB copy / the next version can pick it up)
			if mirrorFile != presetFile {
				os.WriteFile(mirrorFile, data, 0644)
			}
			w.Write([]byte(`{"ok":true}`))
			return
		}
		data, err := os.ReadFile(presetFile)
		if err != nil || !json.Valid(data) {
			data = []byte("null")
		}
		w.Write(data)
	})
	mux.HandleFunc("/api/presets/export", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !auth(w, r) {
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		if err != nil || !json.Valid(data) {
			http.Error(w, "invalid", 400)
			return
		}
		os.MkdirAll(outDir, 0755)
		p := filepath.Join(outDir, "ExifFrame_presets_"+time.Now().Format("060102_150405")+".json")
		if err := os.WriteFile(p, data, 0644); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		revealFile(p)
		json.NewEncoder(w).Encode(map[string]string{"path": p})
	})
	registerUpdateAPI(mux)
	cleanupUpdates()
	mux.HandleFunc("/api/open", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		dir := outDir
		if sub := filepath.Base(r.URL.Query().Get("dir")); sub != "" && sub != "." && sub != ".." && sub != string(filepath.Separator) {
			if st, err := os.Stat(filepath.Join(outDir, sub)); err == nil && st.IsDir() {
				dir = filepath.Join(outDir, sub)
			}
		}
		os.MkdirAll(dir, 0755)
		openPath(dir)
		w.Write([]byte("ok"))
	})

	// fixed port so browser-saved settings persist between runs; fallback to random
	ln, err := net.Listen("tcp", "127.0.0.1:17871")
	// just updated: the previous version may still be closing and holding the port
	for i := 0; err != nil && hasArg("--updated") && i < 40; i++ {
		time.Sleep(250 * time.Millisecond)
		ln, err = net.Listen("tcp", "127.0.0.1:17871")
	}
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		fmt.Println("Lỗi:", err)
		fmt.Scanln()
		return
	}
	url := fmt.Sprintf("http://%s/#%s", ln.Addr().String(), token)
	go http.Serve(ln, mux)

	// Native window (WebView2 on Windows). Falls back to the default browser elsewhere.
	if os.Getenv("EXIFFRAME_NOBROWSER") == "" && runUI(url, base) {
		return
	}
	fmt.Println("ExifFrame:", url)
	fmt.Println("Output:", outDir)
	if os.Getenv("EXIFFRAME_NOBROWSER") == "" {
		openPath(url)
	}
	select {}
}

func hasArg(a string) bool {
	for _, x := range os.Args[1:] {
		if x == a {
			return true
		}
	}
	return false
}

func auth(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("X-Token") != token {
		http.Error(w, "forbidden", 403)
		return false
	}
	return true
}

func openPath(p string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", p).Start()
	case "darwin":
		exec.Command("open", p).Start()
	default:
		exec.Command("xdg-open", p).Start()
	}
}

// appDataDir: %APPDATA%\ExifFrame on Windows (shared by every version of the app).
func appDataDir() string {
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "ExifFrame")
	}
	return ""
}

// resolvePresetFile returns the shared preset file. On first run it migrates presets
// from older versions: presets.json next to this exe or in sibling folders
// (e.g. ..\ExifFrame\presets.json, ..\ExifFrame_v5\presets.json) – newest wins.
func resolvePresetFile(base string) string {
	dir := appDataDir()
	if dir == "" || os.MkdirAll(dir, 0755) != nil {
		return filepath.Join(base, "presets.json")
	}
	target := filepath.Join(dir, "presets.json")
	if _, err := os.Stat(target); err == nil {
		return target
	}
	cands := []string{filepath.Join(base, "presets.json")}
	if runtime.GOOS == "darwin" {
		cands = nil
	}
	if m, err := filepath.Glob(filepath.Join(filepath.Dir(base), "*", "presets.json")); err == nil && runtime.GOOS != "darwin" {
		cands = append(cands, m...)
	}
	var best string
	var bestT time.Time
	for _, c := range cands {
		st, err := os.Stat(c)
		if err != nil || st.IsDir() {
			continue
		}
		data, err := os.ReadFile(c)
		if err != nil || !json.Valid(data) {
			continue
		}
		if best == "" || st.ModTime().After(bestT) {
			best, bestT = c, st.ModTime()
		}
	}
	if best != "" {
		if data, err := os.ReadFile(best); err == nil {
			os.WriteFile(target, data, 0644)
			fmt.Println("Migrated presets from", best)
		}
	}
	return target
}

func revealFile(p string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("explorer", "/select,", p).Start()
	case "darwin":
		exec.Command("open", "-R", p).Start()
	default:
		openPath(filepath.Dir(p))
	}
}
