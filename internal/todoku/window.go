package todoku

// todoku v0.2.5：最初に起動したときの窓の大きさ（伊藤さん 2026-12-19、テスト中の友人の意見から）。
// 本家は 1024×768 で開くため、3列（媒体・記事の一覧・本文）が窮屈だった。
// 最初の1回だけ、画面の使える広さ（メニューバーやタスクバーを除いた広さ）に合わせて、なるべく大きく開く。
// 2回目以降は、利用者が変えた大きさ・位置をそのまま使う（本家の仕組み）。

// 本家の既定値。窓の大きさがこのままなら、まだ一度も保存されていない（初めての起動）とみなす。
const (
	upstreamDefaultWidth  = 1024
	upstreamDefaultHeight = 768
)

// FirstLaunchFallbackWidth / Height は、画面の広さが分からないときに使う大きさ。
const (
	FirstLaunchFallbackWidth  = 1440
	FirstLaunchFallbackHeight = 900
)

// IsUnsavedWindowState は、保存されている窓の状態が本家の既定値のまま（初めての起動）かどうか。
func IsUnsavedWindowState(restored bool, x, y, width, height int) bool {
	if !restored {
		return true
	}
	return x == 0 && y == 0 && width == upstreamDefaultWidth && height == upstreamDefaultHeight
}

// FirstWindowSize は、画面の使える広さから、最初の窓の大きさを決める。
// 端に少しだけ余白を残す（横94%・縦92%）。小さすぎる画面では、画面いっぱいまでにとどめる。
func FirstWindowSize(workWidth, workHeight int) (int, int) {
	if workWidth <= 0 || workHeight <= 0 {
		return FirstLaunchFallbackWidth, FirstLaunchFallbackHeight
	}
	w := workWidth * 94 / 100
	h := workHeight * 92 / 100
	if w < 1024 {
		w = min(1024, workWidth)
	}
	if h < 700 {
		h = min(700, workHeight)
	}
	return w, h
}
