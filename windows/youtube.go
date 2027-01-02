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
	"strconv"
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

	mẹ (người dùng bấm mở): canh để trả âm lượng, mở YouTube
	├─ con "--may": bộ xử lý và giao diện, không tự xử lý tiếng của mình
	└─ con "--yt": khung YouTube, hiện bên trong giao diện nhưng nằm ngoài cây của "--may" nên được xử lý như mọi ứng dụng khác

Khung không mở được thì giao diện báo lý do; người dùng có thể chọn mở ở cửa sổ trình duyệt riêng, cũng do mẹ mở.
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
	khung := &quanKhung{bao: func(l string) { fmt.Fprintln(in, l) }}
	go func() { // mỗi dòng là một lệnh cho khung YouTube (xem khung.go) hoặc "rieng <địa chỉ>"
		for sc := bufio.NewScanner(out); sc.Scan(); {
			viec, link, _ := strings.Cut(sc.Text(), " ")
			switch viec {
			case "rieng":
				openYouTube(yt.URL(link))
			case "mo":
				khung.lenh("mo " + yt.URL(link))
			case "o", "lui", "dong":
				khung.lenh(sc.Text())
			}
		}
	}()
	c.Process.Wait()
	in.Close()
	khung.tat()
	shut(windowsOf(uint32(os.Getpid()))) // con bị sập thì chưa kịp đóng YouTube
	bringBack()
}

func openYouTube(link string) {
	if b := browser(); b != "" {
		dir, _ := os.UserCacheDir()
		c := exec.Command(b, append(thuArgs, "--app="+link, "--user-data-dir="+filepath.Join(dir, "LoaXin", "youtube"), "--window-size=1120,760",
			"--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--autoplay-policy=no-user-gesture-required")...)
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
	owner       = user32.NewProc("GetWindow")
)

type youtube struct {
	mu  sync.Mutex
	out io.Writer // gửi lệnh cho tiến trình mẹ
	st  *ytState
	h   windows.HWND // khung đang mở, do chính nó báo về
	loi string       // lý do lần mở gần nhất không được
}

type ytState struct {
	Bai   string `json:"bai"`
	Trong bool   `json:"trong"` // nằm trong cửa sổ HinatechMusic
	Loi   string `json:"loi,omitempty"`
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

// ui là cửa sổ giao diện, 0 nếu không tìm thấy (khi đó không nhúng được, giao diện sẽ báo).
// Bong bóng dịch trang, hỏi quyền... của trình duyệt cũng là cửa sổ, nhưng chúng có cửa sổ chủ.
func (y *youtube) ui() (ui windows.HWND) {
	var to int64
	for _, h := range windowsOf(uint32(os.Getpid())) {
		if strings.HasPrefix(title(h), "HinatechMusic") { // tên trang giao diện
			return h
		}
		var r rect
		windowRect.Call(uintptr(h), uintptr(unsafe.Pointer(&r)))
		chu, _, _ := owner.Call(uintptr(h), 4)
		if s := int64(r.R-r.L+1) * int64(r.B-r.T+1); chu == 0 && s > to {
			ui, to = h, s
		}
	}
	return
}

func (y *youtube) windows() []windows.HWND { return windowsOf(uint32(os.Getppid())) }

// watch theo dõi tên bài đang mở để hiện trên màn hình.
func (y *youtube) watch() {
	for ; ; time.Sleep(500 * time.Millisecond) {
		var st *ytState
		y.mu.Lock()
		h, loi := y.h, y.loi
		y.mu.Unlock()
		if h != 0 && windows.IsWindow(h) {
			st = &ytState{Bai: yt.Title(title(h)), Trong: true}
		}
		for _, h := range y.windows() {
			if st == nil {
				st = &ytState{}
			} else if st.Trong {
				break
			}
			if t := yt.Title(title(h)); t != "" {
				st.Bai = t
			}
		}
		if st == nil && loi != "" {
			st = &ytState{Loi: loi}
		}
		y.mu.Lock()
		y.st = st
		y.mu.Unlock()
	}
}

// nghe nhận tin về khung từ tiến trình mẹ, tới khi mẹ mất.
func (y *youtube) nghe(r io.Reader) {
	for sc := bufio.NewScanner(r); sc.Scan(); {
		log.Print("YouTube: ", sc.Text())
		viec, con, _ := strings.Cut(sc.Text(), " ")
		y.mu.Lock()
		switch viec {
		case "khung":
			h, _ := strconv.Atoi(con)
			y.h, y.loi = windows.HWND(h), ""
		case "het":
			y.h = 0
		case "hong":
			y.h, y.loi = 0, con
		}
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
		Q         *string
		Dong, Lui bool
		O         []float64 // chỗ đặt khung trong trang: x, y, rộng, cao, rồi cỡ trang; điểm ảnh thật
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil || json.Unmarshal(b, &in) != nil {
		http.Error(rw, "sai dữ liệu", 400)
		return
	}
	old := y.windows()
	lenh := ""
	if len(in.O) == 6 {
		for _, v := range in.O {
			if !(v >= 0 && v < 1<<15) {
				http.Error(rw, "sai dữ liệu", 400)
				return
			}
		}
		if ui := y.ui(); ui != 0 {
			log.Printf("đặt khung vào cửa sổ %d %q", ui, title(ui))
			x, t := goc(ui, int32(in.O[4]), int32(in.O[5]))
			lenh = fmt.Sprintf("o %d %d %d %d %d\n", ui, int(in.O[0])+int(x), int(in.O[1])+int(t), int(in.O[2]), int(in.O[3]))
		}
	}
	switch {
	case in.Dong:
		shut(old)
		lenh = "dong\n"
	case in.Lui:
		lenh = "lui\n"
	case in.Q == nil: // chỉ dời chỗ
	case lenh != "":
		lenh += "mo " + yt.URL(*in.Q) + "\n"
	case len(in.O) == 6: // muốn nhúng nhưng không thấy cửa sổ để gắn vào: báo, không tự nhảy sang cửa sổ khác
		y.mu.Lock()
		y.h, y.loi = 0, "không tìm thấy cửa sổ HinatechMusic"
		y.mu.Unlock()
		log.Print(y.loi)
		return
	case *in.Q == "" && len(old) > 0:
		raise(old[0])
		return
	default:
		lenh = "rieng " + yt.URL(*in.Q) + "\n"
	}
	if in.Dong || in.Q != nil {
		y.mu.Lock()
		y.loi, y.st = "", nil
		if in.Dong {
			y.h = 0
		}
		y.mu.Unlock()
	}
	if _, err := io.WriteString(y.out, lenh); err != nil {
		log.Print("không gửi được yêu cầu mở YouTube: ", err)
		http.Error(rw, "hãy đóng rồi mở lại HinatechMusic", 500)
		return
	}
	if in.Q == nil {
		return
	}
	go func() { // nếu YouTube mở ở cửa sổ riêng: chờ cửa sổ mới, đưa nó lên trước rồi đóng cửa sổ cũ để không có hai bài cùng phát
		was := map[windows.HWND]bool{}
		for _, h := range old {
			was[h] = true
		}
		for t := time.Now(); time.Since(t) < 45*time.Second; time.Sleep(150 * time.Millisecond) {
			for _, h := range y.windows() {
				if !was[h] {
					raise(h)
					shut(old)
					return
				}
			}
		}
	}()
}
