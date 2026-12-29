//go:build windows && thu

// Chỉ dùng để thử trong Wine (go build -tags thu): Wine không bắt được tiếng theo tiến trình nên lấy micro thay thế.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	w "loaxin/wasapi"
)

func init() {
	openCapture = func(_ uint32, _ bool, rate int) (*w.Stream, error) { return w.OpenMic(rate) }
	if len(os.Args) > 1 && os.Args[1] == "--thu-ha" {
		thuHa()
	}
	khungBrowser, khungArgs = os.Getenv("THU_WV2"), os.Getenv("THU_ARGS")
	thuArgs = strings.Fields(os.Getenv("THU_UI"))
	thuKhung = func(lan string) {
		if h := os.Getenv("THU_HONG"); strings.Contains(h, lan) {
			if strings.Contains(h, "treo") {
				time.Sleep(time.Hour)
			}
			os.Exit(5)
		}
	}
	selfTest = func(*w.Obj) (float64, error) { return duck, nil }
}

// thuHa hạ rồi trả hệ số kênh của một luồng đang phát, bằng đúng các lời gọi dùng cho ứng dụng khác.
func thuHa() {
	w.Init()
	en, _ := w.Enumerator()
	dev, _ := w.DefaultDevice(en)
	out, err := w.OpenRender(dev)
	s := w.OwnSession(out)
	fmt.Println(err, "ban đầu", s.Gains())
	out.Start()
	for i, step := 0, 0; i < 450; i++ {
		out.Wait(100 * time.Millisecond)
		pad, _ := out.Padding()
		out.Write(out.Buf-pad, func(x []float32) {
			for k := range x {
				x[k] = .5
			}
		})
		if t := i / 150; t != step {
			step = t
			fmt.Println("đặt", s.SetGains([]float32{1, duck, 1}[t]), s.Gains(), "ở mức hạ:", s.Near(duck))
		}
	}
	os.Exit(0)
}
