//go:build windows

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"loaxin/yt"
)

/*
Windows chỉ cho bộ xử lý loại trừ đúng một cây tiến trình: chính nó và mọi thứ nó mở ra. Vì vậy có hai tiến trình:

	mẹ (người dùng bấm mở): canh để trả âm lượng, mở cửa sổ YouTube
	├─ con "--may": bộ xử lý và giao diện, không tự xử lý tiếng của mình
	└─ YouTube: nằm ngoài cây của con nên được xử lý như mọi ứng dụng khác
*/

// parent chạy tiến trình con rồi chờ. Con dừng vì bất kỳ lý do gì thì trả lại âm lượng cho các ứng dụng.
func parent() {
	exe, err := os.Executable()
	if err != nil {
		say("Không khởi động được.\n" + err.Error())
		return
	}
	c := exec.Command(exe, "--may")
	in, err1 := c.StdinPipe() // giữ mở: mẹ mất thì con biết để dừng
	out, err2 := c.StdoutPipe()
	if err1 == nil && err2 == nil {
		err1 = c.Start()
	}
	if err1 != nil || err2 != nil {
		say(fmt.Sprintf("Không khởi động được. %v %v", err1, err2))
		return
	}
	go func() { // mỗi dòng là một địa chỉ YouTube cần mở
		for sc := bufio.NewScanner(out); sc.Scan(); {
			openYouTube(yt.URL(sc.Text()))
		}
	}()
	c.Process.Wait()
	in.Close()
	shut(windowsOf(uint32(os.Getpid()))) // con bị sập thì chưa kịp đóng YouTube
	bringBack()
}

func openYouTube(link string) {
	if b := browser(); b != "" {
		dir, _ := os.UserCacheDir()
		c := exec.Command(b, "--app="+link, "--user-data-dir="+filepath.Join(dir, "LoaXin", "youtube"), "--window-size=1120,760",
			"--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--autoplay-policy=no-user-gesture-required")
		if c.Start() == nil {
			go c.Wait()
			return
		}
	}
	windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(link), nil, nil, windows.SW_SHOWNORMAL)
}

/* ---- cửa sổ YouTube, nhìn từ tiến trình con ---- */

var (
	user32      = windows.NewLazySystemDLL("user32.dll")
	postMessage = user32.NewProc("PostMessageW")
	setPos      = user32.NewProc("SetWindowPos")
	showWindow  = user32.NewProc("ShowWindow")
	isIconic    = user32.NewProc("IsIconic")
	setFront    = user32.NewProc("SetForegroundWindow")
	windowText  = user32.NewProc("GetWindowTextW")
)

type youtube struct {
	mu  sync.Mutex
	out io.Writer // gửi địa chỉ cho tiến trình mẹ
	st  *ytState
}

type ytState struct {
	Bai string `json:"bai"`
}

var (
	enumMu    sync.Mutex
	enumFound []windows.HWND
	enumProc  = syscall.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		var cls [64]uint16
		if n, _ := windows.GetClassName(h, &cls[0], int32(len(cls))); n > 0 && windows.IsWindowVisible(h) && strings.HasPrefix(windows.UTF16ToString(cls[:n]), "Chrome_WidgetWin_") {
			enumFound = append(enumFound, h)
		}
		return 1
	})
)

// windowsOf liệt kê cửa sổ trình duyệt do tiến trình pid trực tiếp mở.
func windowsOf(pid uint32) (list []windows.HWND) {
	enumMu.Lock()
	enumFound = nil
	windows.EnumWindows(enumProc, nil)
	all := enumFound
	enumMu.Unlock()
	if len(all) == 0 {
		return
	}
	parents := processes()
	for _, h := range all {
		var p uint32
		windows.GetWindowThreadProcessId(h, &p)
		if parents[p] == pid {
			list = append(list, h)
		}
	}
	return
}

func title(h windows.HWND) string {
	var t [512]uint16
	n, _, _ := windowText.Call(uintptr(h), uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)))
	return windows.UTF16ToString(t[:n])
}

// raise đưa cửa sổ lên trên. Windows có thể không cho chiếm bàn phím nhưng cửa sổ vẫn hiện ra.
func raise(h windows.HWND) {
	if r, _, _ := isIconic.Call(uintptr(h)); r != 0 {
		showWindow.Call(uintptr(h), 9) // SW_RESTORE
	}
	for _, after := range []int{-1, -2} { // lên trên cùng, rồi trở lại bình thường
		setPos.Call(uintptr(h), uintptr(after), 0, 0, 0, 0, 0x13|0x40) // NOSIZE NOMOVE NOACTIVATE SHOWWINDOW
	}
	setFront.Call(uintptr(h))
}

func shut(list []windows.HWND) {
	for _, h := range list {
		postMessage.Call(uintptr(h), 0x10, 0, 0) // WM_CLOSE
	}
}

func (y *youtube) windows() []windows.HWND { return windowsOf(uint32(os.Getppid())) }

// watch theo dõi tên bài đang mở để hiện trên màn hình.
func (y *youtube) watch() {
	for ; ; time.Sleep(time.Second) {
		var st *ytState
		for _, h := range y.windows() {
			if st == nil {
				st = &ytState{}
			}
			if t := yt.Title(title(h)); t != "" {
				st.Bai = t
			}
		}
		y.mu.Lock()
		y.st = st
		y.mu.Unlock()
	}
}

func (y *youtube) state() *ytState {
	y.mu.Lock()
	defer y.mu.Unlock()
	return y.st
}

func (y *youtube) handle(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Q    string
		Dong bool
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil || json.Unmarshal(b, &in) != nil {
		http.Error(rw, "sai dữ liệu", 400)
		return
	}
	old := y.windows()
	switch {
	case in.Dong:
		shut(old)
		return
	case in.Q == "" && len(old) > 0:
		raise(old[0])
		return
	}
	if _, err := fmt.Fprintln(y.out, yt.URL(in.Q)); err != nil {
		log.Print("không gửi được yêu cầu mở YouTube: ", err)
		http.Error(rw, "hãy đóng rồi mở lại Loa Xịn", 500)
		return
	}
	go func() { // chờ cửa sổ mới, đưa nó lên trước rồi đóng cửa sổ cũ để không có hai bài cùng phát
		was := map[windows.HWND]bool{}
		for _, h := range old {
			was[h] = true
		}
		for t := time.Now(); time.Since(t) < 20*time.Second; time.Sleep(150 * time.Millisecond) {
			for _, h := range y.windows() {
				if !was[h] {
					raise(h)
					shut(old)
					return
				}
			}
		}
		log.Print("không thấy cửa sổ YouTube")
	}()
}
