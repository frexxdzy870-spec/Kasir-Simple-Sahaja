//go:build windows

// Sahaja Admin - launcher desktop untuk halaman admin POS Kedai Kopi Sahaja.
//
// Program ini membuka halaman admin dalam jendela aplikasi tersendiri
// (tanpa address bar dan tab) memakai Microsoft Edge yang sudah ada di
// Windows 10/11. Data login, ukuran dan posisi jendela disimpan di profil
// terpisah (%LOCALAPPDATA%\SahajaAdmin), jadi tidak tercampur dengan browser
// biasa.
//
// Build (dari Linux/Mac/Windows):
//   GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -o SahajaAdmin.exe
package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	defaultURL = "https://kasir-simple-sahaja.vercel.app/admin"
	appTitle   = "Admin Kedai Kopi Sahaja"
)

func main() {
	url := flag.String("url", defaultURL, "alamat halaman admin")
	flag.Parse()

	// URL bisa diganti tanpa build ulang lewat file url.txt di samping exe.
	if exe, err := os.Executable(); err == nil {
		if b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "url.txt")); err == nil {
			if u := strings.TrimSpace(string(b)); strings.HasPrefix(u, "http") {
				*url = u
			}
		}
	}

	browser := findBrowser()
	if browser == "" {
		msgBox("Microsoft Edge atau Google Chrome tidak ditemukan.\n\n"+
			"Install Microsoft Edge dari https://www.microsoft.com/edge lalu buka aplikasi ini lagi.", 0x10)
		os.Exit(1)
	}

	profile := filepath.Join(os.Getenv("LOCALAPPDATA"), "SahajaAdmin", "profile")
	_ = os.MkdirAll(profile, 0o755)

	cmd := exec.Command(browser,
		"--app="+*url,
		"--user-data-dir="+profile,
		"--window-size=1280,820",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-features=Translate",
		// Supaya data monitoring tetap diperbarui walau jendela diminimize.
		"--disable-background-timer-throttling",
		"--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows",
	)
	if err := cmd.Start(); err != nil {
		msgBox("Gagal membuka halaman admin:\n"+err.Error(), 0x10)
		os.Exit(1)
	}
}

func findBrowser() string {
	pf := os.Getenv("ProgramFiles")
	pf86 := os.Getenv("ProgramFiles(x86)")
	local := os.Getenv("LOCALAPPDATA")
	candidates := []string{
		filepath.Join(pf86, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(local, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(pf86, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(local, `Google\Chrome\Application\chrome.exe`),
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	for _, name := range []string{"msedge.exe", "chrome.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func msgBox(text string, flags uintptr) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(appTitle)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0,
		uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), flags)
}
