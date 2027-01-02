//go:build windows

package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"reflect"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"loaxin/loa"
	w "loaxin/wasapi"
)

/* ---- Bluetooth: máy có bật chưa, đã nối loa hay mic nào, nhạc có ra đó không. Chỉ đọc, không tự nối hay ngắt thiết bị nào ---- */

type blueTT struct {
	Song int         `json:"song"`
	Ds   []loa.MayBT `json:"ds"`
}

type blue struct {
	mu sync.Mutex
	tt *blueTT
}

func (b *blue) state() *blueTT {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tt
}

func (b *blue) canh(song func() int) {
	w.Init()
	en, err := w.Enumerator()
	if err != nil {
		log.Print("Bluetooth: ", err)
		return
	}
	for cu := (blueTT{Song: -1}); ; time.Sleep(time.Second) {
		m := blueTT{song(), w.Blue(en)}
		if len(m.Ds) > 0 {
			m.Song = loa.SongBat
		}
		if reflect.DeepEqual(m, cu) {
			continue
		}
		cu = m
		log.Printf("Bluetooth: %+v", m)
		b.mu.Lock()
		b.tt = &m
		b.mu.Unlock()
	}
}

// moCaiDat mở đúng trang cài đặt của Windows; chỉ nhận hai tên có sẵn.
func moCaiDat(rw http.ResponseWriter, r *http.Request) {
	v, _ := io.ReadAll(io.LimitReader(r.Body, 16))
	u := map[string]string{"bluetooth": "ms-settings:bluetooth", "tieng": "ms-settings:sound"}[string(v)]
	if u == "" {
		http.Error(rw, "trang lạ", 400)
		return
	}
	if err := windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(u), nil, nil, windows.SW_SHOWNORMAL); err != nil {
		log.Print("mở cài đặt: ", err)
		http.Error(rw, err.Error(), 500)
	}
}

var iidRadio = windows.GUID{Data1: 0x5FB6A12E, Data2: 0x67CB, Data3: 0x46AE, Data4: [8]byte{0xAA, 0xE9, 0x65, 0x91, 0x9F, 0x86, 0xEF, 0xF4}}

// docSong hỏi Windows bộ Bluetooth đang bật hay tắt (Windows.Devices.Radios). Chạy trong tiến trình đọc tên bài.
func docSong(nha *com) (int, error) {
	viec, err := nha.lay(6) // GetRadiosAsync
	if err != nil {
		return loa.SongKhongRo, err
	}
	ds, err := viec.cho()
	if err != nil {
		return loa.SongKhongRo, err
	}
	defer ds.tha()
	n, err := ds.so(7)
	if err != nil {
		return loa.SongKhongRo, err
	}
	song := loa.SongKhongCo
	for i := range min(n, 16) {
		p, err := ds.lay(6, uintptr(i))
		if err != nil {
			return loa.SongKhongRo, err
		}
		loai, e1 := p.so(11) // Kind: 3 là Bluetooth
		tt, e2 := p.so(9)    // State: 1 bật, 2 tắt, 3 bị khóa
		p.tha()
		if e1 != nil || e2 != nil {
			return loa.SongKhongRo, fmt.Errorf("%v %v", e1, e2)
		}
		if loai == 3 {
			switch tt {
			case 1:
				return loa.SongBat, nil
			case 2, 3:
				song = loa.SongTat
			default:
				song = loa.SongKhongRo
			}
		}
	}
	return song, nil
}

// nhaMay lấy lớp WinRT theo tên.
func nhaMay(lop string, iid *windows.GUID) (*com, error) {
	ten, _ := windows.UTF16FromString(lop)
	var h uintptr
	taoChuoi.Call(uintptr(unsafe.Pointer(&ten[0])), uintptr(len(ten)-1), uintptr(unsafe.Pointer(&h)))
	defer xoaChuoi.Call(h)
	var nha *com
	if r, _, _ := combase.NewProc("RoGetActivationFactory").Call(h, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&nha))); int32(r) < 0 || nha == nil {
		return nil, fmt.Errorf("mã 0x%08X", uint32(r))
	}
	return nha, nil
}
