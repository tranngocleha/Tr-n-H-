//go:build windows

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

/*
Tên bài đang phát ở ứng dụng khác (Chrome, Edge, Spotify, Zing MP3...), để giao diện tự chọn thể loại.

Lấy từ bảng điều khiển nhạc của Windows (GlobalSystemMediaTransportControls, có từ Windows 10 bản 1809): ứng dụng nào hiện
tên bài khi bấm phím âm lượng thì đọc được ở đây. Chỉ đọc, không điều khiển, không lưu, không gửi ra ngoài.

Việc đọc nằm trong tiến trình riêng "--ten": nó có sập thì bộ xử lý tiếng vẫn chạy. Mỗi lần có thay đổi nó in ra một dòng JSON.
*/

type bai struct {
	Ten string `json:"ten"`
	Ca  string `json:"ca,omitempty"`  // ca sĩ, hoặc tên kênh
	Dia string `json:"dia,omitempty"` // album
	App string `json:"app,omitempty"`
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
	tt, err := o.lay(0, uintptr(unsafe.Pointer(&iidAsync)))
	if err != nil {
		return nil, err
	}
	defer tt.tha()
	for han := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		s, err := tt.so(7) // Status: 0 đang chạy, 1 xong, 2 hủy, 3 lỗi
		if err != nil {
			return nil, err
		}
		if s == 1 {
			return o.lay(8) // GetResults
		}
		if s != 0 {
			return nil, fmt.Errorf("không đọc được (trạng thái %d)", s)
		}
		if time.Now().After(han) {
			return nil, fmt.Errorf("chờ quá lâu")
		}
	}
}

func dangPhat(phien *com) bool {
	tt, err := phien.lay(9) // GetPlaybackInfo
	if err != nil {
		return false
	}
	defer tt.tha()
	s, err := tt.so(7) // PlaybackStatus
	return err == nil && s == 4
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

// baiDangPhat ưu tiên ứng dụng Windows đang coi là chính, sau đó tới ứng dụng đầu tiên đang phát.
func baiDangPhat(ql *com) (bai, error) {
	if p, err := ql.lay(6); err == nil { // GetCurrentSession
		var b bai
		if dangPhat(p) {
			b = docBai(p)
		}
		p.tha()
		if b.Ten != "" {
			return b, nil
		}
	}
	ds, err := ql.lay(7) // GetSessions
	if err != nil {
		return bai{}, err
	}
	defer ds.tha()
	n, err := ds.so(7)
	if err != nil {
		return bai{}, err
	}
	for i := range min(n, 32) {
		p, err := ds.lay(6, uintptr(i))
		if err != nil {
			continue
		}
		var b bai
		if dangPhat(p) {
			b = docBai(p)
		}
		p.tha()
		if b.Ten != "" {
			return b, nil
		}
	}
	return bai{}, nil
}

func tenMain() {
	go func() { io.Copy(io.Discard, os.Stdin); os.Exit(0) }() // bộ máy mất thì dừng theo
	runtime.LockOSThread()
	loi := func(viec string, err any) {
		fmt.Println("hong", viec, err)
		os.Exit(3)
	}
	if err := combase.NewProc("RoInitialize").Find(); err != nil {
		loi("Windows quá cũ", err)
	}
	combase.NewProc("RoInitialize").Call(1) // nhiều luồng
	ten, _ := windows.UTF16FromString("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager")
	var h uintptr
	taoChuoi.Call(uintptr(unsafe.Pointer(&ten[0])), uintptr(len(ten)-1), uintptr(unsafe.Pointer(&h)))
	var nha *com
	if r, _, _ := combase.NewProc("RoGetActivationFactory").Call(h, uintptr(unsafe.Pointer(&iidQuanLy)), uintptr(unsafe.Pointer(&nha))); int32(r) < 0 || nha == nil {
		loi("Windows không có bảng điều khiển nhạc", fmt.Sprintf("mã 0x%08X", uint32(r)))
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
	cu := bai{}
	for hong := 0; ; time.Sleep(time.Second) {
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
		for sc := bufio.NewScanner(out); sc.Scan(); {
			if j, ok := strings.CutPrefix(sc.Text(), "bai "); ok {
				var b bai
				if json.Unmarshal([]byte(j), &b) == nil && b.Ten != "" {
					t.dat(&b)
				} else {
					t.dat(nil)
				}
			} else {
				log.Print("tên bài: ", sc.Text())
			}
		}
		err := c.Wait()
		in.Close()
		t.dat(nil)
		log.Print("tên bài: dừng, ", err)
		if c.ProcessState.ExitCode() == 3 && time.Since(bat) < 3*time.Second { // máy không có chức năng này
			return
		}
		time.Sleep(time.Duration(lan) * 3 * time.Second)
	}
}
