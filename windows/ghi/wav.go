// Package ghi lưu bản thu âm và ghép giọng hát (thu bằng mic của máy) vào nhạc.
package ghi

import (
	"encoding/binary"
	"io"
	"math"
	"math/rand/v2"
	"os"
)

// Wav ghi dần ra file WAV 16-bit hai kênh. Đầu file được cập nhật đều, nên máy có tắt giữa chừng thì phần đã thu vẫn mở được.
type Wav struct {
	f        *os.File
	rate     int
	n, daGhi int64 // số khung đã ghi, số khung đã báo ở đầu file
	b        []byte
}

func TaoWav(path string, rate int) (*Wav, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	w := &Wav{f: f, rate: rate}
	return w, w.dau()
}

func (w *Wav) dau() error {
	h, size := make([]byte, 44), uint32(min(w.n*4, math.MaxUint32-36))
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], size+36)
	copy(h[8:], "WAVEfmt ")
	for i, v := range []uint32{16, 2<<16 | 1, uint32(w.rate), uint32(w.rate * 4), 16<<16 | 4} {
		binary.LittleEndian.PutUint32(h[16+4*i:], v)
	}
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], size)
	_, err := w.f.WriteAt(h, 0)
	w.daGhi = w.n
	return err
}

// Ghi thêm các khung trái/phải xen kẽ.
func (w *Wav) Ghi(x []float32) error {
	w.b = w.b[:0]
	for _, v := range x { // tiếng ồn rải cực nhỏ để chỗ rất khẽ không bị rè khi làm tròn về 16-bit
		y := math.Round(float64(v)*32767 + rand.Float64() - rand.Float64())
		w.b = binary.LittleEndian.AppendUint16(w.b, uint16(int16(max(-32768, min(32767, y)))))
	}
	if _, err := w.f.WriteAt(w.b, 44+w.n*4); err != nil {
		return err
	}
	if w.n += int64(len(x) / 2); w.n-w.daGhi > int64(2*w.rate) {
		return w.dau()
	}
	return nil
}

// N là số khung đã ghi.
func (w *Wav) N() int64 { return w.n }

func (w *Wav) Dong() error {
	err := w.dau()
	if e := w.f.Close(); err == nil {
		err = e
	}
	return err
}

// Tho là file tạm số thực 32-bit, 1 hoặc 2 kênh.
type Tho struct {
	f     *os.File
	ch    int
	N     int64 // số khung
	b     []byte
	dem   []float32 // khúc đang giữ sẵn để đọc
	tu, k int64
}

const khuc = 1 << 16

func TaoTho(path string, ch int) (*Tho, error) {
	f, err := os.Create(path)
	return &Tho{f: f, ch: ch, tu: -1}, err
}

func (t *Tho) Ghi(x []float32) error {
	t.b = t.b[:0]
	for _, v := range x {
		t.b = binary.LittleEndian.AppendUint32(t.b, math.Float32bits(v))
	}
	_, err := t.f.WriteAt(t.b, t.N*int64(4*t.ch))
	t.N += int64(len(x) / t.ch)
	t.tu = -1
	return err
}

// at đọc kênh c của khung i; ngoài file là im lặng.
func (t *Tho) at(i int64, c int) float64 {
	if i < 0 || i >= t.N {
		return 0
	}
	if t.tu < 0 || i < t.tu || i >= t.tu+t.k {
		t.tu = max(0, i-khuc/4)
		t.k = min(khuc, t.N-t.tu)
		b := make([]byte, int(t.k)*4*t.ch)
		if _, err := t.f.ReadAt(b, t.tu*int64(4*t.ch)); err != nil && err != io.EOF {
			clear(b)
		}
		t.dem = t.dem[:0]
		for j := 0; j < len(b); j += 4 {
			t.dem = append(t.dem, math.Float32frombits(binary.LittleEndian.Uint32(b[j:])))
		}
	}
	return float64(t.dem[int(i-t.tu)*t.ch+c])
}

// giua là trung bình các kênh ở khung i.
func (t *Tho) giua(i int64) float64 {
	if t.ch == 1 {
		return t.at(i, 0)
	}
	return (t.at(i, 0) + t.at(i, 1)) / 2
}

func (t *Tho) Dong() error { return t.f.Close() }
