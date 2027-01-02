//go:build windows

package wasapi

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"loaxin/loa"
)

/* ---- thiết bị Bluetooth đang nối ---- */

var (
	bthDLL  = windows.NewLazySystemDLL("BluetoothApis.dll")
	bthDau  = bthDLL.NewProc("BluetoothFindFirstDevice")
	bthTiep = bthDLL.NewProc("BluetoothFindNextDevice")
	bthXong = bthDLL.NewProc("BluetoothFindDeviceClose")
)

type bthTim struct { // BLUETOOTH_DEVICE_SEARCH_PARAMS
	size                                  uint32
	daGhep, daNho, la, dangNoi, hoi, them int32 // them: cTimeoutMultiplier (1 byte) và phần đệm
	radio                                 windows.Handle
}
type bthMay struct { // BLUETOOTH_DEVICE_INFO
	size             uint32
	addr             uint64
	lop              uint32
	noi, nho, xacMin int32
	_                [2]windows.Systemtime
	ten              [248]uint16
}

// Windows kiểm đúng kích thước hai khối này, sai một byte là từ chối
var _, _ = [40]byte([unsafe.Sizeof(bthTim{})]byte{}), [560]byte([unsafe.Sizeof(bthMay{})]byte{})

// bthDangNoi trả về tên các thiết bị âm thanh mà bộ Bluetooth báo đang nối. Chỉ đọc danh sách có sẵn, không dò tìm quanh phòng.
func bthDangNoi() (ten []string) {
	if bthDau.Find() != nil || bthTiep.Find() != nil || bthXong.Find() != nil {
		return
	}
	tim, m := &bthTim{dangNoi: 1}, &bthMay{}
	tim.size, m.size = uint32(unsafe.Sizeof(*tim)), uint32(unsafe.Sizeof(*m))
	h, _, _ := bthDau.Call(uintptr(unsafe.Pointer(tim)), uintptr(unsafe.Pointer(m)))
	if h == 0 {
		return
	}
	defer bthXong.Call(h)
	for range 32 {
		if t := windows.UTF16ToString(m.ten[:]); m.noi != 0 && m.lop>>8&31 == 4 && t != "" { // nhóm 4: loa, tai nghe, mic
			ten = append(ten, loa.TenGon(t))
		}
		if r, _, _ := bthTiep.Call(h, uintptr(unsafe.Pointer(m))); r == 0 {
			break
		}
	}
	return
}

// Blue liệt kê loa, tai nghe, mic Bluetooth đang nối và cho biết nhạc có đang ra đó không.
func Blue(en *Obj) []loa.MayBT {
	var ds []loa.Cong
	chinh := ""
	if d, err := DefaultDevice(en); err == nil && d != nil {
		chinh = DeviceID(d)
		d.Release()
	}
	for huong := range uintptr(2) {
		var col *Obj
		if en.call(3, huong, 1, uintptr(unsafe.Pointer(&col))) != nil || col == nil { // 1: chỉ ngõ đang nối
			continue
		}
		var n uint32
		col.call(3, uintptr(unsafe.Pointer(&n)))
		for i := range min(n, 32) {
			var d, st *Obj
			if col.call(4, uintptr(i), uintptr(unsafe.Pointer(&d))) != nil || d == nil {
				continue
			}
			c := loa.Cong{Info: loa.Info{ID: DeviceID(d)}, Thu: huong == 1}
			c.Phat = huong == 0 && c.ID != "" && c.ID == chinh
			if d.call(4, 0, uintptr(unsafe.Pointer(&st))) == nil && st != nil {
				c.Name, _, _ = prop(st, keyName)
				c.Bus, _, _ = prop(st, keyBus)
				st.Release()
			}
			d.Release()
			ds = append(ds, c)
		}
		col.Release()
	}
	return loa.Blue(ds, bthDangNoi())
}
