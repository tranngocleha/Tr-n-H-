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
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

/*
Tên bài đang phát ở ứng dụng khác (Chrome, Edge, Spotify, Zing MP3...), để giao diện tự chọn thể loại.

Lấy từ bảng điều khiển nhạc của Windows (GlobalSystemMediaTransportControls, có từ Windows 10 bản 1809): ứng dụng nào hiện
tên bài khi bấm phím âm lượng thì đọc được ở đây. Không lưu, không gửi ra ngoài. Chỉ ra lệnh dừng, phát, chuyển bài khi người dùng
bấm nút hoặc tới giờ hẹn tắt.

Việc đọc nằm trong tiến trình riêng "--ten": nó có sập thì bộ xử lý tiếng vẫn chạy. Mỗi lần có thay đổi nó in ra một dòng JSON.
*/

type bai struct {
	Ten  string `json:"ten"`
	Ca   string `json:"ca,omitempty"`  // ca sĩ, hoặc tên kênh
	Dia  string `json:"dia,omitempty"` // album
	App  string `json:"app,omitempty"`
	Dung bool   `json:"dung,omitempty"` // đang tạm dừng
}

var (
	combase   = windows.NewLazySystemDLL("combase.dll")
	taoChuoi  = combase.NewProc("WindowsCreateString")
	docChuoi  = combase.NewProc("WindowsGetStringRawBuffer")
	xoaChuoi  = combase.NewProc("WindowsDeleteString")
	iidQuanLy = windows.GUID{Data1: 0x2050C4EE, Data2: 0x11A0, Data3: 0x57DE, Data4: [8]byte{0xAE, 0xD7, 0xC9, 0x7C, 0x70, 0x33, 0x82, 0x45}}
	iidAsync  = windows.GUID{Data1: 0x36, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
)

func (o *com) tha() {
	if o != nil {
		o.call(2)
	}
}

// lay gọi một hàm trả về đối tượng. &p phải viết thẳng trong lời gọi call thì Go mới giữ nó đứng yên.
func (o *com) lay(i int, a ...uintptr) (p *com, err error) {
	if len(a) == 0 {
		err = o.call(i, uintptr(unsafe.Pointer(&p)))
	} else {
		err = o.call(i, a[0], uintptr(unsafe.Pointer(&p)))
	}
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("lệnh %d không trả về gì", i)
	}
	return p, nil
}

// lenh gọi một hàm "Try...Async" (dừng, phát, chuyển bài) và chờ biết ứng dụng kia có nhận không.
func (o *com) lenh(i int) (bool, error) {
	viec, err := o.lay(i)
	if err != nil {
		return false, err
	}
	defer viec.tha()
	if err := viec.xong(); err != nil {
		return false, err
	}
	var duoc byte
	err = viec.call(8, uintptr(unsafe.Pointer(&duoc)))
	return duoc != 0, err
}

func (o *com) so(i int) (v int32, err error) {
	err = o.call(i, uintptr(unsafe.Pointer(&v)))
	return
}

// chuoi đọc một thuộc tính kiểu HSTRING.
func (o *com) chuoi(i int) string {
	var h uintptr
	if o.call(i, uintptr(unsafe.Pointer(&h))) != nil || h == 0 {
		return ""
	}
	defer xoaChuoi.Call(h)
	var n uint32
	p, _, _ := docChuoi.Call(h, uintptr(unsafe.Pointer(&n)))
	if p == 0 || n == 0 {
		return ""
	}
	n = min(n, 400)
	return strings.TrimSpace(windows.UTF16ToString(unsafe.Slice(*(**uint16)(unsafe.Pointer(&p)), n)))
}

// cho chờ một việc bất đồng bộ của Windows xong rồi lấy kết quả.
func (o *com) cho() (*com, error) {
	defer o.tha()
	if err := o.xong(); err != nil {
		return nil, err
	}
	return o.lay(8) // GetResults
}

func (o *com) xong() error {
	tt, err := o.lay(0, uintptr(unsafe.Pointer(&iidAsync)))
	if err != nil {
		return err
	}
	defer tt.tha()
	for han := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		s, err := tt.so(7) // Status: 0 đang chạy, 1 xong, 2 hủy, 3 lỗi
		if err != nil || s == 1 {
			return err
		}
		if s != 0 {
			return fmt.Errorf("không làm được (trạng thái %d)", s)
		}
		if time.Now().After(han) {
			return fmt.Errorf("chờ quá lâu")
		}
	}
}

func dangPhat(phien *com) bool { return tinhTrang(phien) == 4 }

// tinhTrang: 4 đang phát, 5 tạm dừng, -1 không biết.
func tinhTrang(phien *com) int32 {
	tt, err := phien.lay(9) // GetPlaybackInfo
	if err != nil {
		return -1
	}
	defer tt.tha()
	s, err := tt.so(7) // PlaybackStatus
	if err != nil {
		return -1
	}
	return s
}

func docBai(phien *com) (b bai) {
	viec, err := phien.lay(7) // TryGetMediaPropertiesAsync
	if err != nil {
		return
	}
	p, err := viec.cho()
	if err != nil {
		return
	}
	defer p.tha()
	b = bai{Ten: p.chuoi(6), Ca: p.chuoi(9), Dia: p.chuoi(10)}
	if b.Ca == "" {
		b.Ca = p.chuoi(8) // ca sĩ của album
	}
	if b.Ten != "" {
		b.App = phien.chuoi(6)
	}
	return
}

// duyet lần lượt đưa từng phiên cho f: phiên Windows coi là chính trước, rồi tới các phiên khác. f trả true thì dừng.
func duyet(ql *com, f func(p *com) bool) error {
	if p, err := ql.lay(6); err == nil { // GetCurrentSession
		thoi := f(p)
		p.tha()
		if thoi {
			return nil
		}
	}
	ds, err := ql.lay(7) // GetSessions
	if err != nil {
		return err
	}
	defer ds.tha()
	n, err := ds.so(7)
	if err != nil {
		return err
	}
	for i := range min(n, 32) {
		p, err := ds.lay(6, uintptr(i))
		if err != nil {
			continue
		}
		thoi := f(p)
		p.tha()
		if thoi {
			return nil
		}
	}
	return nil
}

// baiDangPhat: không có gì đang phát thì trả về bài đang tạm dừng, để còn nút phát tiếp.
func baiDangPhat(ql *com) (b bai, err error) {
	err = duyet(ql, func(p *com) bool {
		s := tinhTrang(p)
		if s != 4 && (s != 5 || b.Ten != "") {
			return false
		}
		if x := docBai(p); x.Ten != "" {
			x.Dung = s == 5
			b = x
		}
		return s == 4 && b.Ten != "" && !b.Dung
	})
	return
}

// raLenh làm đúng việc người dùng bấm, với ứng dụng đang phát (hoặc vừa tạm dừng).
func raLenh(ql *com, viec string) {
	so, het := map[string]int{"phat": 10, "dung": 11, "het": 11, "tiep": 16, "lui": 17}[viec], viec == "het"
	if so == 0 {
		return
	}
	lam := func(p *com) {
		duoc, err := p.lenh(so)
		fmt.Println("lenh", viec, p.chuoi(6), duoc, err)
	}
	co := false
	duyet(ql, func(p *com) bool {
		if dangPhat(p) {
			co = true
			lam(p)
		}
		return co && !het // hết giờ hẹn thì dừng mọi ứng dụng đang phát
	})
	if co || het || viec == "dung" {
		return
	}
	duyet(ql, func(p *com) bool {
		if tinhTrang(p) != 5 {
			return false
		}
		lam(p)
		return true
	})
}

func tenMain() {
	viecMoi := make(chan string, 8)
	go func() {
		for sc := bufio.NewScanner(os.Stdin); sc.Scan(); {
			select {
			case viecMoi <- sc.Text():
			default: // đang bận mà bấm dồn dập: bỏ bớt
			}
		}
		os.Exit(0) // bộ máy mất thì dừng theo
	}()
	runtime.LockOSThread()
	loi := func(viec string, err any) {
		fmt.Println("hong", viec, err)
		os.Exit(3)
	}
	if err := combase.NewProc("RoInitialize").Find(); err != nil {
		loi("Windows quá cũ", err)
	}
	combase.NewProc("RoInitialize").Call(1)                       // nhiều luồng
	dai, err := nhaMay("Windows.Devices.Radios.Radio", &iidRadio) // Bluetooth bật hay tắt
	if err != nil {
		fmt.Println("không hỏi được Bluetooth", err)
	}
	song := -1
	hoiSong := func() {
		if dai == nil {
			return
		}
		s, err := docSong(dai)
		if err != nil {
			fmt.Println("không hỏi được Bluetooth", err)
			dai = nil
		}
		if s != song {
			song = s
			fmt.Println("song", s)
		}
	}
	hoiSong()
	nha, err := nhaMay("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager", &iidQuanLy)
	if err != nil {
		loi("Windows không có bảng điều khiển nhạc", err)
	}
	viec, err := nha.lay(6) // RequestAsync
	if err != nil {
		loi("mở bảng điều khiển nhạc", err)
	}
	ql, err := viec.cho()
	if err != nil {
		loi("mở bảng điều khiển nhạc", err)
	}
	fmt.Println("san")
	cu, nghi := bai{}, time.Duration(0)
	for hong, lan := 0, 1; ; lan++ {
		if lan%3 == 0 {
			hoiSong()
		}
		select {
		case v := <-viecMoi:
			raLenh(ql, v)
			time.Sleep(200 * time.Millisecond) // chờ ứng dụng kia đổi trạng thái
		case <-time.After(nghi):
		}
		nghi = time.Second
		b, err := baiDangPhat(ql)
		if err != nil {
			if hong++; hong > 5 {
				loi("đọc tên bài", err)
			}
			continue
		}
		hong = 0
		if b != cu {
			cu = b
			j, _ := json.Marshal(b)
			fmt.Printf("bai %s\n", j)
		}
	}
}

/* ---- phía bộ máy ---- */

type tenBai struct {
	mu sync.Mutex
	b  *bai
	in io.Writer

	song int // bộ Bluetooth: xem loa.SongBat
}

func (t *tenBai) datSong(s int) { t.mu.Lock(); t.song = s; t.mu.Unlock() }
func (t *tenBai) docSong() int  { t.mu.Lock(); defer t.mu.Unlock(); return t.song }

// nhac nhận lệnh từ ba nút điều khiển và đồng hồ hẹn giờ.
func (t *tenBai) nhac(rw http.ResponseWriter, r *http.Request) {
	v, _ := io.ReadAll(io.LimitReader(r.Body, 16))
	t.mu.Lock()
	defer t.mu.Unlock()
	switch string(v) {
	case "lui", "phat", "dung", "tiep", "het":
		if t.in != nil {
			fmt.Fprintf(t.in, "%s\n", v)
			return
		}
		http.Error(rw, "máy này không có bảng điều khiển nhạc", 503)
	default:
		http.Error(rw, "lệnh lạ", 400)
	}
}

func (t *tenBai) dat(b *bai) { t.mu.Lock(); t.b = b; t.mu.Unlock() }
func (t *tenBai) state() *bai {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.b
}

// canh chạy tiến trình đọc tên; hỏng thì thử lại vài lần rồi thôi, phần còn lại của ứng dụng không cần tới nó.
func (t *tenBai) canh() {
	for lan := 1; lan <= 5; lan++ {
		bat := time.Now()
		c := self("--ten")
		in, err1 := c.StdinPipe()
		out, err2 := c.StdoutPipe()
		if err1 != nil || err2 != nil || c.Start() != nil {
			log.Print("tên bài: không chạy được")
			return
		}
		t.mu.Lock()
		t.in = in
		t.mu.Unlock()
		for sc := bufio.NewScanner(out); sc.Scan(); {
			if j, ok := strings.CutPrefix(sc.Text(), "bai "); ok {
				var b bai
				if json.Unmarshal([]byte(j), &b) == nil && b.Ten != "" {
					t.dat(&b)
				} else {
					t.dat(nil)
				}
			} else if s, ok := strings.CutPrefix(sc.Text(), "song "); ok {
				n, _ := strconv.Atoi(s)
				t.datSong(n)
			} else {
				log.Print("tên bài: ", sc.Text())
			}
		}
		t.mu.Lock()
		t.in = nil
		t.mu.Unlock()
		err := c.Wait()
		in.Close()
		t.dat(nil)
		t.datSong(0)
		log.Print("tên bài: dừng, ", err)
		if c.ProcessState.ExitCode() == 3 && time.Since(bat) < 3*time.Second { // máy không có chức năng này
			return
		}
		time.Sleep(time.Duration(lan) * 3 * time.Second)
	}
}
