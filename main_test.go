package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"github-connect-helper/ui/pages"
)

func TestVersionMatchesConfig(t *testing.T) {
	data, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Version != Version {
		t.Fatalf("version.go=%s, mygo.json=%s", Version, cfg.Version)
	}
	if Title != AppName+" v"+Version {
		t.Fatalf("unexpected title %q", Title)
	}
}

func TestDashboardView(t *testing.T) {
	st := pages.NewState(nil)
	tt := ui.NewTester(func() { pages.Dashboard(st) }, 980, 680)
	if !tt.HasText("连接检测") {
		t.Errorf("missing dashboard title, texts %q", tt.Texts())
	}
	if !tt.HasText("GitHub API") || !tt.HasText("github.com") {
		t.Errorf("missing endpoint rows, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestAppView(t *testing.T) {
	st := pages.NewState(nil)
	tt := ui.NewTester(func() { appView(st, nil) }, 980, 680)
	for _, want := range []string{Title, "连接检测", "Hosts 管理", "检测记录", "关于应用"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
	if s := tt.StaticEffects(); len(s) > 0 {
		t.Errorf("static effects at %v", s)
	}
}

// 检测完成的提示信息应显示在右侧内容区底部，并与左右两侧留出间距。
func TestNoticeAtBottomWithMargins(t *testing.T) {
	st := pages.NewState(nil)
	msg := "检测完成：正常 7 项，较慢 1 项，异常 1 项"
	st.Message.Set(msg)
	st.Tone.Set("ok")
	tt := ui.NewTester(func() { appView(st, nil) }, 980, 680)
	info, ok := tt.AccessByRole(ui.RoleStatus, msg)
	if !ok {
		t.Fatalf("notice %q not found", msg)
	}
	b := info.Bounds
	const (
		windowW    = 980
		windowH    = 680
		sideMargin = 20
	)
	if b.X < 196+sideMargin-1 {
		t.Errorf("notice left %.1f closer than %d DIP to content edge", b.X, sideMargin)
	}
	if b.X+b.W > windowW-sideMargin+1 {
		t.Errorf("notice right %.1f closer than %d DIP to window edge", b.X+b.W, sideMargin)
	}
	if b.Y+b.H < windowH-60 {
		t.Errorf("notice bottom %.1f is not near the bottom of %d", b.Y+b.H, windowH)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}
