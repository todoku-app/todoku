package main

// todoku: Macの画面上のメニュー（todoku・ファイル・編集…）を日本語にする。
// Wails の既定のメニューは英語で固定なので、同じ中身を作り直して名前だけ日本語に置き換える。
// 「ヘルプ」は Wails のサイトを開くだけなので外す。

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var todokuMenuLabels = map[string]string{
	"File": "ファイル", "Edit": "編集", "View": "表示", "Window": "ウインドウ",
	"Services": "サービス", "Hide Others": "ほかを隠す", "Show All": "すべてを表示",
	"Close": "ウインドウを閉じる",
	"Undo":  "取り消す", "Redo": "やり直す", "Cut": "カット", "Copy": "コピー", "Paste": "ペースト",
	"Paste and Match Style": "ペーストしてスタイルを合わせる", "Delete": "削除", "Select All": "すべてを選択",
	"Speech": "音声読み上げ", "Start Speaking": "読み上げを開始", "Stop Speaking": "読み上げを停止",
	"Reload": "再読み込み", "Force Reload": "強制的に再読み込み", "Actual Size": "実際のサイズ",
	"Zoom In": "拡大", "Zoom Out": "縮小", "Toggle Full Screen": "フルスクリーンにする",
	"Minimize": "しまう", "Zoom": "拡大／縮小", "Bring All to Front": "すべてを手前に移動",
	"Open Developer Tools": "開発者ツールを開く",
}

// todokuMenuLabel は英語の名前を日本語にする。知らない名前はそのまま。
func todokuMenuLabel(appName, label string) string {
	switch label {
	case "About " + appName:
		return appName + "について"
	case "Hide " + appName:
		return appName + "を隠す"
	case "Quit " + appName:
		return appName + "を終了"
	}
	if ja, ok := todokuMenuLabels[label]; ok {
		return ja
	}
	return label
}

func localizeMenu(appName string, m *application.Menu) {
	for i := 0; ; i++ {
		item := m.ItemAt(i)
		if item == nil {
			return
		}
		if l := item.Label(); strings.TrimSpace(l) != "" {
			item.SetLabel(todokuMenuLabel(appName, l))
		}
		if sub := item.GetSubmenu(); sub != nil {
			localizeMenu(appName, sub)
		}
	}
}

// todokuJapaneseMenu は Mac のメニューを日本語で作る（application.New のあとに呼ぶ）。
func todokuJapaneseMenu(appName string) *application.Menu {
	menu := application.NewMenu()
	menu.AddRole(application.AppMenu)
	menu.AddRole(application.FileMenu)
	menu.AddRole(application.EditMenu)
	menu.AddRole(application.ViewMenu)
	menu.AddRole(application.WindowMenu)
	localizeMenu(appName, menu)
	return menu
}
