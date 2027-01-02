//go:build windows

// HinatechMusic cho Windows: xử lý mọi âm thanh đang phát trên máy khi ứng dụng mở, trả lại như cũ khi đóng.
package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"loaxin/dsp"
	"loaxin/hat"
)

//go:embed index.html
var page []byte

func say(msg string) {
	t, _ := windows.UTF16PtrFromString(msg)
	c, _ := windows.UTF16PtrFromString("HinatechMusic")
	windows.MessageBox(0, t, c, windows.MB_OK|windows.MB_ICONINFORMATION|windows.MB_SETFOREGROUND)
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

/* ---- máy chủ nội bộ cho giao diện: chỉ nghe trên 127.0.0.1, đường dẫn có mã bí mật ---- */

type server struct {
	eng   *engine
	yt    *youtube
	ten   *tenBai
	bt    blue
	ghi   *ghiAm
	mic   *micMay
	file  string
	mu    sync.Mutex
	saved json.RawMessage
	views int       // số cửa sổ đang nối
	seen  bool      // đã từng nối
	bye   bool      // cửa sổ báo đang đóng
	idle  time.Time // lúc cửa sổ cuối cùng ngắt
}

func (s *server) index(rw http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	saved := s.saved
	s.mu.Unlock()
	cfg, _ := json.Marshal(map[string]any{"s": saved})
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	rw.Write(bytes.Replace(page, []byte("<head>"), []byte("<head><script>window.NATIVE="+string(cfg)+"</script>"), 1))
}

func (s *server) set(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		S json.RawMessage
		P map[string]any
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil || json.Unmarshal(b, &in) != nil || in.P == nil {
		http.Error(rw, "sai dữ liệu", 400)
		return
	}
	p := dsp.Params{}
	p.Mode, _ = in.P["mode"].(string)
	p.Bypass, _ = in.P["bypass"].(bool)
	for i, n := range dsp.Names {
		v, _ := in.P[n].(float64)
		p.V[i] = max(-24, min(24, v))
	}
	p.Cut, _ = in.P["cut"].(float64)
	p.V[dsp.Vol], p.V[dsp.Pre] = max(0, min(1, p.V[dsp.Vol])), max(0, min(1, p.V[dsp.Pre]))
	// phòng mix karaoke: thiếu hay hỏng thì coi như không bật
	var x struct{ P struct{ Hat hat.Params } }
	if json.Unmarshal(b, &x) != nil {
		x.P.Hat = hat.Params{}
	}
	h := &x.P.Hat
	h.Tong, h.Ca, h.Chua = max(-6, min(6, h.Tong)), max(0, min(1, h.Ca)), max(0, min(12, h.Chua))
	for _, v := range []*float64{&h.Tram, &h.Nen, &h.Sang} {
		*v = max(-24, min(12, *v))
	}
	s.eng.set(p, *h)
	s.mu.Lock()
	s.saved = in.S
	s.mu.Unlock()
}

func (s *server) save() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saved != nil {
		if err := os.WriteFile(s.file, s.saved, 0o644); err != nil {
			log.Print("không lưu được thiết lập: ", err)
		}
	}
}

func (s *server) events(rw http.ResponseWriter, r *http.Request) {
	rw.Header().Set("Content-Type", "text/event-stream")
	rw.Header().Set("Cache-Control", "no-store")
	s.mu.Lock()
	s.views, s.seen, s.bye = s.views+1, true, false
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.views--
		s.idle = time.Now()
		s.mu.Unlock()
	}()
	for {
		st, m, auto, mix, bands, vao := s.eng.snapshot()
		b, _ := json.Marshal(map[string]any{"st": st, "m": map[string]any{"l": m.L, "r": m.R, "g": m.G, "n": m.N, "a": auto}, "hat": mix, "b": bands, "v": vao, "dev": s.eng.device(), "vol": s.eng.volume(), "yt": s.yt.state(), "bai": s.ten.state(), "bt": s.bt.state(), "ghi": s.ghi.state(), "mic": s.mic.state()})
		if _, err := fmt.Fprintf(rw, "data: %s\n\n", b); err != nil || http.NewResponseController(rw).Flush() != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(50 * time.Millisecond):
		}
	}
}

/* ---- tắt máy, đăng xuất: phải trả âm lượng trước khi Windows dừng ứng dụng ---- */

func watchShutdown(end func()) {
	w32 := func(n string) *windows.LazyProc { return windows.NewLazySystemDLL("user32.dll").NewProc(n) }
	def := w32("DefWindowProcW")
	cls := windows.StringToUTF16Ptr("LoaXinCho")
	wc := &struct {
		size, style                     uint32
		proc                            uintptr
		a, b                            int32
		inst, icon, cursor, brush, menu uintptr
		name                            *uint16
		small                           uintptr
	}{name: cls, proc: syscall.NewCallback(func(h, m, wp, lp uintptr) uintptr {
		if m == 0x11 { // WM_QUERYENDSESSION
			return 1
		}
		if m == 0x16 && wp != 0 { // WM_ENDSESSION
			end()
			return 0
		}
		r, _, _ := def.Call(h, m, wp, lp)
		return r
	})}
	wc.size = uint32(unsafe.Sizeof(*wc))
	w32("RegisterClassExW").Call(uintptr(unsafe.Pointer(wc)))
	w32("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	msg := new([8]uintptr)
	for {
		if r, _, _ := w32("GetMessageW").Call(uintptr(unsafe.Pointer(msg)), 0, 0, 0); int32(r) <= 0 {
			return
		}
		w32("DispatchMessageW").Call(uintptr(unsafe.Pointer(msg)))
	}
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--tone":
			tone()
			return
		case "--may":
			machine()
			return
		case "--ten":
			tenMain()
			return
		case "--yt":
			khungMain(append(os.Args, "1")[2])
			return
		}
	}
	runtime.LockOSThread() // mutex thuộc về luồng tạo ra nó
	mtx, err := windows.CreateMutex(nil, true, windows.StringToUTF16Ptr("LoaXin-dang-chay"))
	if err == windows.ERROR_ALREADY_EXISTS { // bản trước có thể đang đóng dở
		if r, _ := windows.WaitForSingleObject(mtx, 5000); r != windows.WAIT_OBJECT_0 && r != windows.WAIT_ABANDONED {
			say("HinatechMusic đang chạy rồi (bản cũ có tên là Loa Xịn). Bạn tìm cửa sổ của nó ở thanh tác vụ nhé.\n\nNếu vừa tải bản mới: hãy đóng cửa sổ đang mở, đợi vài giây rồi mở lại file mới.")
			return
		}
	}
	parent()
	windows.ReleaseMutex(mtx)
}

// machine là tiến trình con: bộ xử lý và giao diện.
func machine() {
	base, err := os.UserCacheDir() // %LocalAppData%
	if err != nil {
		say("Không tìm thấy thư mục dữ liệu của người dùng.\n" + err.Error())
		return
	}
	dir := filepath.Join(base, "LoaXin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		say("Không tạo được thư mục " + dir + "\n" + err.Error())
		return
	}
	if f, err := os.Create(filepath.Join(dir, "log.txt")); err == nil {
		defer f.Close()
		log.SetOutput(f)
	}
	log.Printf("HinatechMusic 3.6, Windows bản %d", windows.RtlGetVersion().BuildNumber)

	eng := newEngine()
	tube := &youtube{out: os.Stdout}
	srv := &server{eng: eng, yt: tube, ten: &tenBai{}, ghi: newGhi(dir, eng), mic: &micMay{e: eng}, file: filepath.Join(dir, "settings.json")}
	if b, err := os.ReadFile(srv.file); err == nil && json.Valid(b) {
		srv.saved = b
	}
	ln, err := net.Listen("tcp", "127.0.0.1:47613") // cổng cố định để trình duyệt nhớ quyền dùng mic; đang bận thì lấy cổng khác
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		say("Không mở được giao diện.\n" + err.Error())
		return
	}
	key := make([]byte, 16)
	rand.Read(key)
	root := "/" + hex.EncodeToString(key) + "/"
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+root+"{$}", srv.index)
	mux.HandleFunc("POST "+root+"set", srv.set)
	mux.HandleFunc("GET "+root+"events", srv.events)
	mux.HandleFunc("POST "+root+"bye", func(http.ResponseWriter, *http.Request) { srv.mu.Lock(); srv.bye = true; srv.mu.Unlock() })
	mux.HandleFunc("POST "+root+"youtube", tube.handle)
	mux.HandleFunc("POST "+root+"nhac", srv.ten.nhac)
	mux.HandleFunc("POST "+root+"caidat", moCaiDat)
	mux.HandleFunc("POST "+root+"ghi", srv.ghi.handle)
	mux.HandleFunc("GET "+root+"ghi.wav", srv.ghi.nghe)
	mux.HandleFunc("POST "+root+"mic", srv.mic.handle)
	go http.Serve(ln, mux)
	go tube.watch()
	go srv.ten.canh()
	go srv.bt.canh(srv.ten.docSong)
	link := "http://" + ln.Addr().String() + root

	go eng.run()
	finish := func() {
		srv.ghi.ngung()
		srv.mic.lenh.Lock()
		srv.mic.ngung()
		srv.mic.lenh.Unlock()
		eng.stop()
		srv.save()
		srv.ghi.dong()
	} // đang thu dở thì vẫn lưu xong bản thu rồi mới thoát
	go func() { runtime.LockOSThread(); watchShutdown(finish) }()
	lost := make(chan struct{})
	go func() { tube.nghe(os.Stdin); close(lost) }() // tiến trình mẹ mất thì không còn ai canh: dừng cho an toàn

	gone := make(chan struct{})
	opened := false
	if b := browser(); b != "" {
		// hồ sơ riêng để trình duyệt là tiến trình con của mình: tiếng của giao diện không bị xử lý hai lần
		c := exec.Command(b, append(thuArgs, "--app="+link, "--user-data-dir="+filepath.Join(dir, "ui"), "--window-size=1160,900",
			"--no-first-run", "--no-default-browser-check", "--disable-background-mode")...)
		if err := c.Start(); err == nil {
			opened = true
			go func() { c.Wait(); close(gone) }()
		} else {
			log.Print("không mở được ", b, ": ", err)
		}
	}
	if !opened {
		verb, target := windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(link)
		if err := windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL); err != nil {
			say("Không mở được trình duyệt. Hãy cài Microsoft Edge hoặc Chrome.\n" + err.Error())
			finish()
			return
		}
	}
	start, saved, shown := time.Now(), time.Now(), false
	for range time.Tick(300 * time.Millisecond) {
		closed := false
		select {
		case <-gone:
			closed = true
		default:
		}
		srv.mu.Lock()
		quit := srv.views == 0 && (srv.seen && (srv.bye || closed) && time.Since(srv.idle) > 2*time.Second || !srv.seen && time.Since(start) > 90*time.Second)
		seen := srv.seen
		srv.mu.Unlock()
		if seen && !shown { // giao diện vừa hiện: đưa lên trước các cửa sổ khác
			for _, h := range windowsOf(uint32(os.Getpid())) {
				raise(h)
				shown = true
			}
		}
		select {
		case <-lost:
			quit = true
		default:
		}
		if quit {
			break
		}
		if time.Since(saved) > 5*time.Second {
			srv.save()
			saved = time.Now()
		}
	}
	log.Print("đóng")
	shut(tube.windows())
	io.WriteString(tube.out, "dong\n")
	finish()
}
