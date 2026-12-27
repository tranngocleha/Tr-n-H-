//go:build windows

// Loa Xịn cho Windows: chép giao diện ra máy rồi mở thành cửa sổ riêng bằng Edge/Chrome có sẵn.
package main

import (
	_ "embed"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed index.html
var page []byte

func fail(msg string) {
	t, _ := windows.UTF16PtrFromString(msg)
	c, _ := windows.UTF16PtrFromString("Loa Xịn")
	windows.MessageBox(0, t, c, windows.MB_OK|windows.MB_ICONERROR)
	os.Exit(1)
}

// browser tìm Edge, sau đó Chrome, qua registry rồi tới các thư mục cài đặt thường gặp.
func browser() string {
	for _, b := range [][2]string{{"msedge.exe", `Microsoft\Edge\Application`}, {"chrome.exe", `Google\Chrome\Application`}} {
		var found []string
		for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
			if k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+b[0], registry.QUERY_VALUE); err == nil {
				if v, _, err := k.GetStringValue(""); err == nil {
					found = append(found, v)
				}
				k.Close()
			}
		}
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
			if d := os.Getenv(env); d != "" {
				found = append(found, filepath.Join(d, b[1], b[0]))
			}
		}
		for _, p := range found {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

func main() {
	base, err := os.UserCacheDir() // %LocalAppData%
	if err != nil {
		fail("Không tìm thấy thư mục dữ liệu của người dùng.\n" + err.Error())
	}
	dir := filepath.Join(base, "LoaXin")
	file := filepath.Join(dir, "index.html")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("Không tạo được thư mục " + dir + "\n" + err.Error())
	}
	if err := os.WriteFile(file, page, 0o644); err != nil {
		fail("Không ghi được file " + file + "\n" + err.Error())
	}
	link := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(file)}).String()
	if b := browser(); b != "" {
		if exec.Command(b, "--app="+link, "--window-size=1160,900").Start() == nil {
			return
		}
	}
	// không có Edge/Chrome: mở bằng trình duyệt mặc định
	verb, _ := windows.UTF16PtrFromString("open")
	target, _ := windows.UTF16PtrFromString(file)
	if err := windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		fail("Không mở được trình duyệt. Hãy cài Microsoft Edge hoặc Chrome.\n" + err.Error())
	}
}
