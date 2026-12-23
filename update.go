package main

// Self-update from GitHub Releases.
// check  -> asks the GitHub API for the latest release and compares versions (v1.01 < v1.02 < v2.0)
// download -> fetches the zip for this platform and unpacks the new app next to the current one
// apply  -> swaps the new app in place, starts it with --updated and exits this process.

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const githubAPI = "https://api.github.com/repos/t2narch-hub/ExifFrame/releases/latest"

// EXIFFRAME_UPDATE_API points the updater at a test server (used only for testing).
var testAPI = os.Getenv("EXIFFRAME_UPDATE_API")

func releaseAPI() string {
	if testAPI != "" {
		return testAPI
	}
	return githubAPI
}

const updDirPrefix = ".exifframe-update-"

type ghRelease struct {
	Tag    string `json:"tag_name"`
	Body   string `json:"body"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		Size int64  `json:"size"`
	} `json:"assets"`
}

var upd struct {
	sync.Mutex
	State    string // idle | downloading | ready | error
	Latest   string
	Err      string
	Got      int64
	Total    int64
	stageDir string // temp dir holding the unpacked new app
	newPath  string // new ExifFrame.exe (Windows) or ExifFrame.app (macOS) inside stageDir
}

// parseVer turns "v1.01" / "1.10" / "v2.0" into (major, minor). Minor is read as a number, so 1.10 > 1.09.
func parseVer(s string) (int, int, bool) {
	s = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "v"), "V")
	p := strings.SplitN(s, ".", 3)
	ma, err := strconv.Atoi(p[0])
	if err != nil {
		return 0, 0, false
	}
	mi := 0
	if len(p) > 1 {
		if mi, err = strconv.Atoi(p[1]); err != nil {
			return 0, 0, false
		}
	}
	return ma, mi, true
}

func isNewer(latest, current string) bool {
	a1, b1, ok1 := parseVer(latest)
	a2, b2, ok2 := parseVer(current)
	if !ok1 || !ok2 {
		return false
	}
	return a1 > a2 || (a1 == a2 && b1 > b2)
}

func assetSuffix() string {
	switch runtime.GOOS {
	case "windows":
		return "_Windows.zip"
	case "darwin":
		return "_macOS.zip"
	case "linux":
		return "_Linux.zip" // not published; lets the update flow be tested on Linux
	}
	return ""
}

// installTarget: the file (Windows exe) or bundle (macOS .app) that gets replaced.
func installTarget() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	switch runtime.GOOS {
	case "windows", "linux":
		return exe, nil
	case "darwin":
		app := filepath.Dir(filepath.Dir(filepath.Dir(exe))) // X.app/Contents/MacOS/X
		if !strings.HasSuffix(app, ".app") {
			return "", errors.New("not running from an .app bundle")
		}
		if strings.Contains(app, "/AppTranslocation/") {
			return "", errors.New("move ExifFrame.app to the Applications folder first")
		}
		return app, nil
	}
	return "", errors.New("self-update is not supported on this system")
}

var httpc = &http.Client{Timeout: 15 * time.Minute}

func fetchLatest() (*ghRelease, error) {
	req, _ := http.NewRequest("GET", releaseAPI(), nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ExifFrame/"+version)
	c := &http.Client{Timeout: 15 * time.Second}
	r, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub: %s", r.Status)
	}
	var rel ghRelease
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func releaseAsset(rel *ghRelease) (string, int64) {
	suf := assetSuffix()
	if suf == "" {
		return "", 0
	}
	if runtime.GOOS == "windows" { // Windows releases ship a plain ExifFrame.exe
		for _, a := range rel.Assets {
			if strings.EqualFold(a.Name, "ExifFrame.exe") {
				return a.URL, a.Size
			}
		}
	}
	for _, a := range rel.Assets {
		if strings.HasSuffix(a.Name, suf) && strings.HasPrefix(a.Name, "ExifFrame_") {
			return a.URL, a.Size
		}
	}
	return "", 0
}

func trustedURL(s string) bool {
	if testAPI != "" {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && strings.EqualFold(u.Host, "github.com") &&
		strings.HasPrefix(strings.ToLower(u.Path), "/t2narch-hub/exifframe/releases/download/")
}

type progressWriter struct{ n *int64 }

func (p progressWriter) Write(b []byte) (int, error) {
	upd.Lock()
	*p.n += int64(len(b))
	upd.Unlock()
	return len(b), nil
}

func updSet(state, errMsg string) {
	upd.Lock()
	upd.State, upd.Err = state, errMsg
	upd.Unlock()
}

// downloadUpdate runs in the background; the UI polls /api/update/status.
func downloadUpdate() {
	fail := func(err error) { updSet("error", err.Error()) }
	target, err := installTarget()
	if err != nil {
		fail(err)
		return
	}
	rel, err := fetchLatest()
	if err != nil {
		fail(err)
		return
	}
	if !isNewer(rel.Tag, version) {
		fail(errors.New("no newer version"))
		return
	}
	asset, size := releaseAsset(rel)
	if asset == "" || !trustedURL(asset) {
		fail(errors.New("no download for this system in release " + rel.Tag))
		return
	}
	upd.Lock()
	upd.Latest, upd.Total, upd.Got = rel.Tag, size, 0
	upd.Unlock()

	// stage next to the target so the final swap is a same-disk rename
	stage, err := os.MkdirTemp(filepath.Dir(target), updDirPrefix)
	if err != nil {
		fail(fmt.Errorf("cannot write to %s: %v", filepath.Dir(target), err))
		return
	}
	zipPath := filepath.Join(stage, "update.zip")
	direct := strings.HasSuffix(strings.ToLower(asset), ".exe")
	if direct {
		zipPath = filepath.Join(stage, "ExifFrame.exe")
	}
	req, _ := http.NewRequest("GET", asset, nil)
	req.Header.Set("User-Agent", "ExifFrame/"+version)
	r, err := httpc.Do(req)
	if err == nil && r.StatusCode != 200 {
		r.Body.Close()
		err = fmt.Errorf("download: %s", r.Status)
	}
	if err != nil {
		os.RemoveAll(stage)
		fail(err)
		return
	}
	f, err := os.Create(zipPath)
	if err == nil {
		_, err = io.Copy(io.MultiWriter(f, progressWriter{&upd.Got}), io.LimitReader(r.Body, 500<<20))
		f.Close()
	}
	r.Body.Close()
	if err != nil {
		os.RemoveAll(stage)
		fail(err)
		return
	}
	var newPath string
	if direct {
		newPath, err = zipPath, checkExe(zipPath)
	} else {
		newPath, err = unpack(zipPath, stage)
		os.Remove(zipPath)
	}
	if err != nil {
		os.RemoveAll(stage)
		fail(err)
		return
	}
	upd.Lock()
	upd.State, upd.stageDir, upd.newPath = "ready", stage, newPath
	upd.Unlock()
}

// checkExe makes sure a downloaded exe is a real Windows program, not an error page.
func checkExe(p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	b := make([]byte, 2)
	if _, err := io.ReadFull(f, b); err != nil || string(b) != "MZ" {
		return errors.New("downloaded file is not a valid ExifFrame.exe")
	}
	if st, _ := f.Stat(); st.Size() < 1<<20 {
		return errors.New("downloaded ExifFrame.exe is incomplete")
	}
	return nil
}

// unpack extracts what this platform needs from the release zip and returns its path.
func unpack(zipPath, stage string) (string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	switch runtime.GOOS {
	case "windows", "linux":
		name := "ExifFrame"
		if runtime.GOOS == "windows" {
			name = "ExifFrame.exe"
		}
		for _, f := range zr.File {
			if strings.EqualFold(filepath.Base(f.Name), name) {
				dst := filepath.Join(stage, name)
				if err := extractFile(f, dst); err != nil {
					return "", err
				}
				return dst, nil
			}
		}
		return "", errors.New(name + " not found in the update")
	case "darwin":
		root := filepath.Join(stage, "ExifFrame.app")
		found := false
		for _, f := range zr.File {
			i := strings.Index(f.Name, "ExifFrame.app/")
			if i < 0 {
				continue
			}
			rel := f.Name[i+len("ExifFrame.app/"):]
			if rel == "" {
				continue
			}
			clean := filepath.Clean(rel)
			if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
				return "", errors.New("bad path in update: " + f.Name)
			}
			dst := filepath.Join(root, clean)
			if f.FileInfo().IsDir() {
				os.MkdirAll(dst, 0755)
				continue
			}
			if err := extractFile(f, dst); err != nil {
				return "", err
			}
			found = true
		}
		if st, err := os.Stat(filepath.Join(root, "Contents", "MacOS", "ExifFrame")); !found || err != nil || st.Size() == 0 {
			return "", errors.New("ExifFrame.app not found in the update")
		}
		return root, nil
	}
	return "", errors.New("unsupported system")
}

func extractFile(f *zip.File, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	mode := f.Mode()
	if mode&os.ModeSymlink != 0 {
		b, err := io.ReadAll(io.LimitReader(rc, 4096))
		if err != nil {
			return err
		}
		t := string(b)
		if filepath.IsAbs(t) || strings.Contains(t, "..") {
			return errors.New("bad link in update: " + f.Name)
		}
		return os.Symlink(t, dst)
	}
	perm := mode.Perm()
	if perm == 0 {
		perm = 0644
	}
	if strings.HasSuffix(dst, ".exe") || filepath.Base(dst) == "ExifFrame" || strings.Contains(dst, "/Contents/MacOS/") {
		perm |= 0755
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, io.LimitReader(rc, 500<<20))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

// applyUpdate swaps the staged app in, launches it and exits this process.
func applyUpdate() error {
	upd.Lock()
	state, stage, newPath := upd.State, upd.stageDir, upd.newPath
	upd.Unlock()
	if state != "ready" {
		return errors.New("update not downloaded")
	}
	target, err := installTarget()
	if err != nil {
		return err
	}
	old := filepath.Join(stage, "old_"+filepath.Base(target))
	if err := os.Rename(target, old); err != nil {
		return fmt.Errorf("cannot replace %s: %v", target, err)
	}
	if err := os.Rename(newPath, target); err != nil {
		os.Rename(old, target) // roll back
		return err
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", "-n", target, "--args", "--updated")
	} else {
		cmd = exec.Command(target, "--updated")
		cmd.Dir = filepath.Dir(target)
	}
	if err := cmd.Start(); err != nil {
		os.Rename(target, newPath) // roll back
		os.Rename(old, target)
		return err
	}
	go func() { time.Sleep(400 * time.Millisecond); os.Exit(0) }()
	return nil
}

// cleanupUpdates removes leftovers of a previous update (old app, temp folders).
func cleanupUpdates() {
	target, err := installTarget()
	if err != nil {
		return
	}
	go func() {
		for i := 0; i < 10; i++ { // the old process may still be closing
			m, _ := filepath.Glob(filepath.Join(filepath.Dir(target), updDirPrefix+"*"))
			left := 0
			for _, d := range m {
				if os.RemoveAll(d) != nil {
					left++
				}
			}
			if left == 0 {
				return
			}
			time.Sleep(2 * time.Second)
		}
	}()
}

func registerUpdateAPI(mux *http.ServeMux) {
	mux.HandleFunc("/api/update/check", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		res := map[string]any{"current": version, "supported": assetSuffix() != ""}
		if _, err := installTarget(); err != nil {
			res["supported"], res["reason"] = false, err.Error()
		}
		rel, err := fetchLatest()
		if err != nil {
			res["error"] = err.Error()
		} else {
			a, _ := releaseAsset(rel)
			res["latest"], res["notes"] = rel.Tag, rel.Body
			res["available"] = isNewer(rel.Tag, version) && a != ""
		}
		json.NewEncoder(w).Encode(res)
	})
	mux.HandleFunc("/api/update/download", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !auth(w, r) {
			return
		}
		upd.Lock()
		busy := upd.State == "downloading" || upd.State == "ready"
		if !busy {
			upd.State, upd.Err = "downloading", ""
		}
		upd.Unlock()
		if !busy {
			go downloadUpdate()
		}
		w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/update/status", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		upd.Lock()
		res := map[string]any{"state": upd.State, "latest": upd.Latest, "error": upd.Err, "got": upd.Got, "total": upd.Total}
		upd.Unlock()
		json.NewEncoder(w).Encode(res)
	})
	mux.HandleFunc("/api/update/apply", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !auth(w, r) {
			return
		}
		if err := applyUpdate(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	})
}
