// Package yt đổi chữ người dùng gõ thành địa chỉ YouTube an toàn để mở.
package yt

import (
	"net/url"
	"strings"
)

const Home = "https://www.youtube.com/"

// URL nhận tên bài hoặc đường dẫn YouTube. Kết quả luôn là một trang của YouTube, không bao giờ là trang khác.
func URL(q string) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return Home
	}
	link := q
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	if u, err := url.Parse(link); err == nil && (u.Scheme == "https" || u.Scheme == "http") && !strings.ContainsAny(q, " \t\r\n\"") {
		path := &url.URL{Path: u.Path, RawQuery: u.Query().Encode()}
		switch strings.ToLower(u.Host) {
		case "youtube.com", "www.youtube.com", "m.youtube.com":
			return Home + strings.TrimLeft(path.String(), "/")
		case "music.youtube.com":
			return "https://music.youtube.com/" + strings.TrimLeft(path.String(), "/")
		case "youtu.be", "www.youtu.be":
			v := u.Query()
			v.Del("si")
			v.Set("v", strings.Trim(u.Path, "/"))
			return Home + "watch?" + v.Encode()
		}
	}
	return Home + "results?" + url.Values{"search_query": {q}}.Encode()
}

// Title lấy tên bài từ tiêu đề cửa sổ, rỗng nếu chưa mở bài nào.
func Title(w string) string {
	w = strings.TrimSpace(w)
	if strings.HasPrefix(w, "(") { // số thông báo: "(3) Tên bài - YouTube"
		if n, rest, ok := strings.Cut(w[1:], ") "); ok && strings.Trim(n, "0123456789+") == "" {
			w = rest
		}
	}
	for _, end := range []string{" - YouTube Music", " - YouTube"} {
		if t, ok := strings.CutSuffix(w, end); ok {
			return t
		}
	}
	return ""
}

// Trong cho biết một địa chỉ có được mở trong khung YouTube không: YouTube, và trang Google nơi đăng nhập hay chấp thuận cookie.
func Trong(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.Port() != "" || u.User != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "youtu.be" || h == "youtube.com" || strings.HasSuffix(h, ".youtube.com") || h == "accounts.google.com" || h == "consent.google.com" || h == "myaccount.google.com" || h == "accounts.google.com.vn"
}
