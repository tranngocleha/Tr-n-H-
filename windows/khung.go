//go:build windows

package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"

	"loaxin/yt"
)

/*
Khung YouTube nằm ngay trong cửa sổ HinatechMusic. Đây là tiến trình riêng ("--yt") do tiến trình mẹ mở, nên:
  - tiếng của nó được xử lý như mọi ứng dụng khác (xem youtube.go);
  - nó có hỏng thì bộ xử lý và giao diện vẫn chạy.

Trang YouTube thật chạy trong WebView2, đặt trong một cửa sổ con gắn vào cửa sổ giao diện. Mẹ ra lệnh qua stdin, mỗi dòng một lệnh:

	o <cửa sổ giao diện> <x> <y> <rộng> <cao>    chỗ đặt khung, tính bằng điểm ảnh thật
	mo <địa chỉ>                                 mở trang
	lui                                          quay lại trang trước
	dong                                         đóng khung

Nó báo lại qua stdout: "khung <cửa sổ>" khi đã gắn vào giao diện, "san" khi xem được, "hong <lý do>" trước khi thoát vì lỗi.
*/

const (
	lopKhung = "LoaXinYouTube"
	wmLenh   = 0x8001 // có lệnh mới
	wmToan   = 0x8002 // vào hoặc ra toàn màn hình
)

// thay được khi thử nghiệm (xem thu.go)
var (
	khungBrowser, khungArgs string
	thuArgs                 []string          // thêm vào lệnh mở giao diện
	thuKhung                = func(string) {} // giả lập khung hỏng
)

const thieuWV2 = "thiếu WebView2"

type rect struct{ L, T, R, B int32 }

/* ---- gọi và nhận gọi COM ---- */

type com struct{ vtbl *[128]uintptr }

// call gọi hàm thứ i. uintptrescapes bắt buộc: thiếu nó thì con trỏ truyền vào có thể trỏ tới chỗ nhớ đã dời đi.
//
//go:uintptrescapes
//go:noinline
func (o *com) call(i int, a ...uintptr) error {
	args := make([]uintptr, 1, 8)
	args[0] = uintptr(unsafe.Pointer(o))
	r, _, _ := syscall.SyscallN(o.vtbl[i], append(args, a...)...)
	if int32(r) < 0 {
		return fmt.Errorf("lệnh %d: mã 0x%08X", i, uint32(r))
	}
	return nil
}

func (o *com) text(i int) string {
	var p *uint16
	if o.call(i, uintptr(unsafe.Pointer(&p))) != nil || p == nil {
		return ""
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(p))
	return windows.UTF16PtrToString(p)
}

func (o *com) flag(i int) bool {
	var v int32
	return o.call(i, uintptr(unsafe.Pointer(&v))) == nil && v != 0
}

// nghe là một đối tượng COM viết bằng Go: WebView2 gọi vào khi có sự kiện.
type nghe struct {
	vtbl *[4]uintptr
	f    func(a, b uintptr)
}

var (
	giuNghe  []*nghe // WebView2 giữ con trỏ tới các đối tượng này nên không được để bộ dọn rác thu mất
	ngheVtbl = [4]uintptr{
		syscall.NewCallback(func(this *nghe, id *windows.GUID, out **nghe) uintptr {
			if *id == (windows.GUID{Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}) { // IUnknown
				*out = this
				return 0
			}
			*out = nil
			return 0x80004002 // E_NOINTERFACE
		}),
		syscall.NewCallback(func(*nghe) uintptr { return 1 }),
		syscall.NewCallback(func(*nghe) uintptr { return 1 }),
		syscall.NewCallback(func(this *nghe, a, b uintptr) uintptr { this.f(a, b); return 0 }),
	}
)

func khi(f func(a, b uintptr)) uintptr {
	n := &nghe{&ngheVtbl, f}
	giuNghe = append(giuNghe, n)
	return uintptr(unsafe.Pointer(n))
}

func laCom(p uintptr) *com { return *(**com)(unsafe.Pointer(&p)) }

/* ---- tiến trình "--yt" ---- */

var (
	setParent   = user32.NewProc("SetParent")
	setLong     = user32.NewProc("SetWindowLongPtrW")
	moveWindow  = user32.NewProc("MoveWindow")
	clientRect  = user32.NewProc("GetClientRect")
	windowRect  = user32.NewProc("GetWindowRect")
	monitorOf   = user32.NewProc("MonitorFromWindow")
	monitorInfo = user32.NewProc("GetMonitorInfoW")
	setText     = user32.NewProc("SetWindowTextW")
	defProc     = user32.NewProc("DefWindowProcW")
	findChild   = user32.NewProc("FindWindowExW")
	mapPoints   = user32.NewProc("MapWindowPoints")
	dpiOf       = user32.NewProc("GetDpiForWindow")
	rootOf      = user32.NewProc("GetAncestor")
)

type khungYT struct {
	h, ui   uintptr // khung và cửa sổ giao diện chứa nó
	o, cu   rect    // chỗ đặt trong giao diện; vị trí trên màn hình lần xem gần nhất
	ctl, wv *com
	link    string // trang đang chờ mở
	toan    bool
	lenh    chan string
	hoSo    string // thư mục hồ sơ trình duyệt của khung
}

func (k *khungYT) hong(viec string, err error) {
	if err != nil {
		viec += ": " + err.Error()
	}
	log.Print(viec)
	fmt.Println("hong " + strings.ReplaceAll(viec, "\n", " "))
	os.Exit(3)
}

func khungMain(lan string) {
	base, _ := os.UserCacheDir()
	dir := filepath.Join(base, "LoaXin")
	if f, err := os.Create(filepath.Join(dir, "log-youtube"+lan+".txt")); err == nil {
		log.SetOutput(f)
	}
	runtime.LockOSThread()
	windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
	thuKhung(lan)
	k := &khungYT{lenh: make(chan string, 64), hoSo: filepath.Join(dir, "youtube-khung")}
	if lan == "3" { // hai lần đầu không lên, có thể do hồ sơ đang kẹt hoặc hỏng
		k.hoSo += "-2"
	}
	luong := windows.GetCurrentThreadId()
	var msg struct {
		h    uintptr
		m    uint32
		w, l uintptr
		t    uint32
		x, y int32
		_    uint32
	}
	user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0) // tạo hàng đợi trước khi có ai gửi tới
	go func() {
		for sc := bufio.NewScanner(os.Stdin); sc.Scan(); {
			k.lenh <- sc.Text()
			user32.NewProc("PostThreadMessageW").Call(uintptr(luong), wmLenh, 0, 0)
		}
		k.lenh <- "dong" // mẹ mất thì đóng theo
		user32.NewProc("PostThreadMessageW").Call(uintptr(luong), wmLenh, 0, 0)
		time.Sleep(3 * time.Second)
		os.Exit(0)
	}()
	if v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(khungBrowser); err != nil || v == "" {
		log.Print(err)
		k.hong(thieuWV2, nil)
	} else {
		log.Print("WebView2 ", v)
	}
	get, tran, dis := user32.NewProc("GetMessageW"), user32.NewProc("TranslateMessage"), user32.NewProc("DispatchMessageW")
	for {
		if r, _, _ := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0); int32(r) <= 0 {
			break
		}
		if msg.h == 0 && msg.m == wmLenh {
			for len(k.lenh) > 0 {
				k.lam(<-k.lenh)
			}
			continue
		}
		tran.Call(uintptr(unsafe.Pointer(&msg)))
		dis.Call(uintptr(unsafe.Pointer(&msg)))
	}
	log.Print("đóng")
	if k.ctl != nil {
		k.ctl.call(24) // Close
	}
}

func (k *khungYT) lam(l string) {
	f := strings.Fields(l)
	switch {
	case len(f) == 6 && f[0] == "o":
		var n [5]int
		for i := range n {
			n[i], _ = strconv.Atoi(f[i+1])
		}
		k.o = rect{int32(n[1]), int32(n[2]), int32(max(1, n[3])), int32(max(1, n[4]))}
		if k.h == 0 {
			k.ui = uintptr(n[0])
			k.dung()
		} else {
			k.dat()
		}
	case len(f) == 2 && f[0] == "mo" && yt.Trong(f[1]):
		k.link = f[1]
		k.di()
	case l == "lui" && k.wv != nil:
		if k.toan {
			return
		}
		if k.wv.flag(38) { // CanGoBack
			k.wv.call(40)
		}
	case l == "dong":
		if k.h != 0 {
			user32.NewProc("DestroyWindow").Call(k.h)
		}
		user32.NewProc("PostQuitMessage").Call(0)
	}
}

func (k *khungYT) di() {
	if k.wv == nil || k.link == "" {
		return
	}
	u, _ := windows.UTF16PtrFromString(k.link)
	if err := k.wv.call(5, uintptr(unsafe.Pointer(u))); err != nil {
		log.Print("mở trang ", err)
	}
	k.link = ""
}

func (k *khungYT) dat() {
	if !k.toan {
		setPos.Call(k.h, 0, uintptr(k.o.L), uintptr(k.o.T), uintptr(k.o.R), uintptr(k.o.B), 0x10|0x40) // trên cùng, không chiếm bàn phím
	}
}

func (k *khungYT) proc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x02: // WM_DESTROY: người dùng đóng khung hoặc đóng cả HinatechMusic
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	case 0x05: // WM_SIZE
		k.vua()
		return 0
	case 0x07: // WM_SETFOCUS
		if k.ctl != nil {
			k.ctl.call(12, 0)
		}
		return 0
	case 0x113: // WM_TIMER: giao diện bị kéo đi thì trình đơn, gợi ý của YouTube phải bật ra đúng chỗ
		var r rect
		windowRect.Call(h, uintptr(unsafe.Pointer(&r)))
		if r != k.cu && k.ctl != nil {
			k.cu = r
			k.ctl.call(23)
		}
		if t, _, _ := owner.Call(h, 3); t != 0 { // trình duyệt vừa đặt cửa sổ khác đè lên thì khung không nhận được chuột
			k.dat()
		}
		return 0
	case wmToan:
		k.toanManHinh(w != 0)
		return 0
	}
	r, _, _ := defProc.Call(h, m, w, l)
	return r
}

func (k *khungYT) vua() {
	if k.ctl != nil {
		var r rect
		clientRect.Call(k.h, uintptr(unsafe.Pointer(&r)))
		k.ctl.call(6, uintptr(unsafe.Pointer(&r)))
		if dpi, _, _ := dpiOf.Call(k.h); dpi > 0 { // YouTube cần rộng khoảng 705 điểm mới khỏi cuộn ngang, hẹp hơn thì thu nhỏ trang
			k.ctl.call(8, uintptr(math.Float64bits(min(1, max(.6, float64(r.R)*96/float64(dpi)/705)))))
		}
	}
}

const (
	kieuCon  = 0x40000000 | 0x10000000 | 0x02000000 | 0x04000000 // CHILD VISIBLE CLIPCHILDREN CLIPSIBLINGS
	kieuToan = 0x80000000 | 0x10000000 | 0x02000000 | 0x04000000 // POPUP ...
)

func (k *khungYT) toanManHinh(co bool) {
	if co == k.toan {
		return
	}
	k.toan = co
	const kieu = ^uintptr(15) // GWL_STYLE = -16
	if !co {
		setLong.Call(k.h, kieu, kieuCon)
		setParent.Call(k.h, k.ui)
		k.dat()
		setFront.Call(k.ui)
	} else {
		mi := struct {
			size       uint32
			toan, viec rect
			co         uint32
		}{size: 40}
		mon, _, _ := monitorOf.Call(k.ui, 2)
		monitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi)))
		setParent.Call(k.h, 0)
		setLong.Call(k.h, kieu, kieuToan)
		setPos.Call(k.h, 0, uintptr(mi.toan.L), uintptr(mi.toan.T), uintptr(mi.toan.R-mi.toan.L), uintptr(mi.toan.B-mi.toan.T), 0x20|0x40)
		setFront.Call(k.h)
	}
	if k.ctl != nil {
		k.ctl.call(23)
		k.ctl.call(12, 0)
	}
}

// dung tạo cửa sổ con trong giao diện rồi dựng WebView2 trong đó.
func (k *khungYT) dung() {
	cls := windows.StringToUTF16Ptr(lopKhung)
	brush, _, _ := windows.NewLazySystemDLL("gdi32.dll").NewProc("GetStockObject").Call(4) // nền đen
	wc := &struct {
		size, style                     uint32
		proc                            uintptr
		a, b                            int32
		inst, icon, cursor, brush, menu uintptr
		name                            *uint16
		small                           uintptr
	}{name: cls, brush: brush, proc: syscall.NewCallback(k.proc)}
	wc.size = uint32(unsafe.Sizeof(*wc))
	user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(wc)))
	var err error
	k.h, _, err = user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(cls)), 0, kieuCon, uintptr(k.o.L), uintptr(k.o.T), uintptr(k.o.R), uintptr(k.o.B), k.ui, 0, 0, 0)
	if k.h == 0 {
		k.hong("tạo khung", err)
	}
	k.dat()
	if g, _, _ := rootOf.Call(k.h, 2); g != k.ui {
		k.hong("khung không gắn được vào cửa sổ HinatechMusic", nil)
	}
	log.Printf("khung %d trong cửa sổ %d %q, chỗ %v", k.h, k.ui, title(windows.HWND(k.ui)), k.o)
	fmt.Println("khung", k.h)
	user32.NewProc("SetTimer").Call(k.h, 1, 500, 0)
	opt := []string{"--autoplay-policy=no-user-gesture-required"}
	if khungArgs != "" {
		opt = append(opt, khungArgs)
	}
	err = webviewloader.CreateCoreWebView2EnvironmentWithOptions(k, webviewloader.WithBrowserExecutableFolder(khungBrowser),
		webviewloader.WithUserDataFolder(k.hoSo), webviewloader.WithLanguage("vi"), webviewloader.WithAdditionalBrowserArguments(strings.Join(opt, " ")))
	if err != nil {
		k.hong("nạp WebView2", err)
	}
}

// EnvironmentCompleted được WebView2 gọi khi đã sẵn sàng tạo khung.
func (k *khungYT) EnvironmentCompleted(hr webviewloader.HRESULT, env *webviewloader.ICoreWebView2Environment) webviewloader.HRESULT {
	if env == nil {
		k.hong(fmt.Sprintf("khởi động WebView2: mã 0x%08X", uint32(hr)), nil)
	}
	err := (*com)(unsafe.Pointer(env)).call(3, k.h, khi(func(hr, ctl uintptr) {
		if ctl == 0 {
			k.hong(fmt.Sprintf("tạo WebView2: mã 0x%08X", uint32(hr)), nil)
		}
		k.ctl = laCom(ctl)
		k.ctl.call(1) // AddRef
		var wv *com
		if err := k.ctl.call(25, uintptr(unsafe.Pointer(&wv))); err != nil {
			k.hong("lấy WebView2", err)
		}
		k.wv = wv
		k.sanSang()
	}))
	if err != nil {
		k.hong("tạo WebView2", err)
	}
	return 0
}

func (k *khungYT) sanSang() {
	var the int64
	on := func(i int, f func(a, b uintptr)) {
		if err := k.wv.call(i, khi(f), uintptr(unsafe.Pointer(&the))); err != nil {
			log.Print("đăng ký sự kiện ", err)
		}
	}
	on(7, func(_, a uintptr) { // sắp sang trang khác
		if e := laCom(a); !yt.Trong(e.text(3)) {
			e.call(8, 1) // Cancel
			if e.flag(4) {
				ngoai(e.text(3))
			}
		}
	})
	on(44, func(_, a uintptr) { // trang muốn mở thẻ mới: mở luôn trong khung, không bật cửa sổ nào
		e := laCom(a)
		e.call(6, 1) // Handled
		if u := e.text(3); yt.Trong(u) {
			k.link = u
			k.di()
		} else if e.flag(8) {
			ngoai(u)
		}
	})
	on(46, func(_, _ uintptr) { // tên bài: ghi lên khung để bộ máy đọc
		t, _ := windows.UTF16PtrFromString(strings.ReplaceAll(k.wv.text(48), "\x00", ""))
		setText.Call(k.h, uintptr(unsafe.Pointer(t)))
	})
	on(25, func(_, a uintptr) { // một phần của trình duyệt bị sập
		var loai int32
		laCom(a).call(3, uintptr(unsafe.Pointer(&loai)))
		log.Print("trình duyệt sập, loại ", loai)
		switch loai {
		case 0: // cả trình duyệt: khởi động lại khung
			k.hong("WebView2 bị sập", nil)
		case 1, 2: // trang bị sập hoặc treo
			k.wv.call(31)
		}
	})
	on(52, func(_, _ uintptr) {
		co := uintptr(0)
		if k.wv.flag(54) {
			co = 1
		}
		postMessage.Call(k.h, wmToan, co, 0)
	})
	k.vua()
	k.di()
	fmt.Println("san")
	log.Print("khung đã sẵn sàng")
}

// ngoai mở liên kết không thuộc YouTube (người dùng bấm vào) bằng trình duyệt của máy.
func ngoai(u string) {
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return
	}
	windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(u), nil, nil, windows.SW_SHOWNORMAL)
}

/* ---- phía tiến trình mẹ: mở, canh và ra lệnh cho khung ---- */

type quanKhung struct {
	bao func(string) // báo cho bộ máy: "khung <cửa sổ>", "san", "het", "hong <lý do>"

	mu   sync.Mutex
	in   io.WriteCloser // nil khi chưa có khung
	stop func()
	o    string // chỗ đặt mới nhất
	link string // trang được yêu cầu gần nhất
	lai  time.Time
}

func (q *quanKhung) lenh(l string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if strings.HasPrefix(l, "o ") {
		q.o = l
	}
	link, mo := strings.CutPrefix(l, "mo ")
	if mo {
		q.link = link
	}
	if q.in != nil {
		_, err := fmt.Fprintln(q.in, l)
		if l == "dong" || err != nil { // mở lại ngay sau đó thì dùng khung mới
			go q.stop()
			q.in = nil
		}
		if err == nil {
			return
		}
	}
	if mo {
		q.chay(1)
	}
}

// chay mở tiến trình "--yt" (đang giữ mu). Không lên được thì thử lại, lần 3 dùng hồ sơ trình duyệt mới;
// vẫn không được thì báo lý do lên màn hình.
func (q *quanKhung) chay(lan int) {
	c := self("--yt", strconv.Itoa(lan))
	in, err1 := c.StdinPipe()
	out, err2 := c.StdoutPipe()
	if err1 != nil || err2 != nil {
		q.bao("hong không tạo được đường truyền")
		return
	}
	if err := c.Start(); err != nil {
		q.bao("hong không chạy được tiến trình YouTube: " + err.Error())
		return
	}
	xong, tu := make(chan struct{}), time.Now()
	q.in, q.stop = in, func() { // chờ khung tự đóng, quá lâu thì tắt hẳn
		in.Close()
		select {
		case <-xong:
		case <-time.After(3 * time.Second):
			c.Process.Kill()
		}
	}
	fmt.Fprintln(in, q.o)
	fmt.Fprintln(in, "mo "+q.link)

	var mu sync.Mutex
	buoc, lyDo := "khởi động", ""
	con := func() bool { q.mu.Lock(); defer q.mu.Unlock(); return q.in == in } // khung này vẫn là khung đang dùng
	het := make(chan struct{})
	go func() {
		defer close(het)
		for sc := bufio.NewScanner(out); sc.Scan(); {
			t := sc.Text()
			mu.Lock()
			if s, ok := strings.CutPrefix(t, "hong "); ok {
				lyDo = s
			} else if strings.HasPrefix(t, "khung ") {
				buoc = "nạp WebView2"
			} else if t == "san" {
				buoc = ""
			}
			mu.Unlock()
			if !strings.HasPrefix(t, "hong ") && con() {
				q.bao(t)
			}
		}
	}()
	canh := func(sau time.Duration, dangO string) { // kẹt ở một bước quá lâu thì tắt để thử lại
		select {
		case <-xong:
		case <-time.After(sau):
			mu.Lock()
			ket := buoc == dangO
			if ket {
				lyDo = "chờ quá lâu ở bước " + buoc
			}
			mu.Unlock()
			if ket {
				c.Process.Kill()
			}
		}
	}
	go canh(8*time.Second, "khởi động")
	go canh(25*time.Second, "nạp WebView2")
	go func() {
		st, _ := c.Process.Wait()
		close(xong)
		select { // không chờ hết ống: tiến trình trình duyệt có thể còn giữ nó
		case <-het:
		case <-time.After(500 * time.Millisecond):
		}
		out.Close()
		q.mu.Lock()
		defer q.mu.Unlock()
		if q.in != in { // người dùng đã đóng hoặc đã có khung mới
			return
		}
		q.in = nil
		in.Close()
		mu.Lock()
		daSan, ly := buoc == "", lyDo
		mu.Unlock()
		if st != nil && st.Success() {
			q.bao("het")
			return
		}
		if ly == "" {
			ly = "khung YouTube dừng đột ngột"
			if st != nil {
				ly += fmt.Sprintf(" (mã %d)", uint32(st.ExitCode()))
			}
		}
		switch {
		case daSan && time.Since(q.lai) > time.Minute: // đang xem thì hỏng: mở lại một lần
			q.lai = time.Now()
			q.bao("het")
			q.chay(1)
		case !daSan && lan < 3 && ly != thieuWV2:
			q.bao("het")
			if lan++; time.Since(tu) > 7*time.Second { // bị kẹt: thử lại y như cũ chỉ tốn thời gian chờ
				lan = 3
			}
			time.Sleep(700 * time.Millisecond) // khung cũ có thể còn đang nhả hồ sơ
			q.chay(lan)
		default:
			q.bao("hong " + ly)
		}
	}()
}

func (q *quanKhung) tat() {
	q.mu.Lock()
	stop := q.stop
	if q.in == nil {
		stop = nil
	}
	q.in = nil
	q.mu.Unlock()
	if stop != nil {
		stop()
	}
}

/* ---- phía bộ máy: tính chỗ đặt ---- */

// goc tính góc trên bên trái của trang web trong cửa sổ trình duyệt (phía trên nó còn thanh tiêu đề).
func goc(ui windows.HWND, w, h int32) (x, y int32) {
	var c rect
	clientRect.Call(uintptr(ui), uintptr(unsafe.Pointer(&c)))
	if r, _, _ := findChild.Call(uintptr(ui), 0, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Chrome_RenderWidgetHostHWND"))), 0); r != 0 {
		var v rect
		windowRect.Call(r, uintptr(unsafe.Pointer(&v)))
		if gan(v.R-v.L, w) && gan(v.B-v.T, h) {
			mapPoints.Call(0, uintptr(ui), uintptr(unsafe.Pointer(&v)), 1)
			return v.L, v.T
		}
	}
	x = max(0, (c.R-w)/2)
	return x, max(0, c.B-h-x)
}

func gan(a, b int32) bool { return a-b < 4 && b-a < 4 }
