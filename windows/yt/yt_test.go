package yt

import (
	"strings"
	"testing"
)

func TestURL(t *testing.T) {
	for in, want := range map[string]string{
		"":                  Home,
		"  Diễm xưa & bạn ": Home + "results?search_query=Di%E1%BB%85m+x%C6%B0a+%26+b%E1%BA%A1n",
		"https://www.youtube.com/watch?v=aqz-KE-bpKQ&t=5": Home + "watch?t=5&v=aqz-KE-bpKQ",
		"youtube.com/playlist?list=PL1":                   Home + "playlist?list=PL1",
		"https://youtu.be/aqz-KE-bpKQ?si=abc":             Home + "watch?v=aqz-KE-bpKQ",
		"https://m.youtube.com/@kenh":                     Home + "@kenh",
		"https://music.youtube.com/watch?v=x":             "https://music.youtube.com/watch?v=x",
	} {
		if got := URL(in); got != want {
			t.Errorf("%q -> %s, cần %s", in, got, want)
		} else if URL(got) != got {
			t.Errorf("mở lại %s bị đổi thành %s", got, URL(got))
		}
	}
	for _, in := range []string{"https://evil.example/youtube.com", "https://youtube.com.evil.example/", "https://youtube.com@evil.example/", "javascript:alert(1)", "file:///C:/x", "--no-sandbox", `x" --load-extension=y`, "https://www.youtube.com//evil.example", "a\nb"} {
		if got := URL(in); !strings.HasPrefix(got, Home) || strings.ContainsAny(got, " \"\n") || strings.HasPrefix(got, Home+"/") {
			t.Errorf("%q -> %s", in, got)
		}
	}
}

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{"Diễm Xưa - Khánh Ly - YouTube": "Diễm Xưa - Khánh Ly", "(12) Bài A - YouTube": "Bài A", "(Live) Bài B - YouTube": "(Live) Bài B", "YouTube": "", "Bài C - YouTube Music": "Bài C", "www.youtube.com": ""} {
		if got := Title(in); got != want {
			t.Errorf("%q -> %q, cần %q", in, got, want)
		}
	}
}

func TestTrong(t *testing.T) {
	for in, want := range map[string]bool{"https://www.youtube.com/watch?v=x": true, "https://m.youtube.com/": true, "https://youtu.be/x": true, "https://accounts.google.com/signin": true,
		"http://www.youtube.com/": false, "https://evilyoutube.com/": false, "https://youtube.com.evil.example/": false, "https://youtube.com@evil.example/": false, "https://www.youtube.com:8080/": false,
		"https://www.google.com/": false, "file:///C:/x": false, "javascript:alert(1)": false, "about:blank": false, "": false} {
		if Trong(in) != want {
			t.Errorf("%q -> %v", in, !want)
		}
	}
}
