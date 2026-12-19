package todoku

import "testing"

func TestFirstWindowSize(t *testing.T) {
	cases := []struct{ ww, wh, w, h int }{
		{1440, 875, 1353, 805},  // MacBook Air 13インチ（メニューバーを除く）
		{1920, 1040, 1804, 956}, // Windows のフルHD（タスクバーを除く）
		{1280, 680, 1203, 680},  // 小さめのノートPC：縦は画面いっぱいまで
		{0, 0, FirstLaunchFallbackWidth, FirstLaunchFallbackHeight},
	}
	for _, c := range cases {
		if w, h := FirstWindowSize(c.ww, c.wh); w != c.w || h != c.h {
			t.Errorf("%dx%d: got %dx%d want %dx%d", c.ww, c.wh, w, h, c.w, c.h)
		}
	}
}

func TestIsUnsavedWindowState(t *testing.T) {
	if !IsUnsavedWindowState(false, 10, 10, 1500, 900) {
		t.Error("not restored should be first launch")
	}
	if !IsUnsavedWindowState(true, 0, 0, 1024, 768) {
		t.Error("upstream defaults should be first launch")
	}
	if IsUnsavedWindowState(true, 0, 1080, 1921, 1019) {
		t.Error("saved size must be kept")
	}
}
