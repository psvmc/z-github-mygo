// Package styles 集中定义原生 UI 的样式与主题，风格为小清新客户端应用，
// 颜色基于 Palette 与 LightDark，自动跟随系统浅色/深色模式。
package styles

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	Root = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal), s.Align(s.Stretch))

	Sidebar = s.Of(s.Width(232), s.Height(s.Fill), s.Padding(18), s.Gap(8),
		s.Background(s.LightDark(s.Hex("#f2f5f4"), s.Hex("#151b19"))),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))

	SidebarBrand = s.Of(s.Direction(s.Vertical), s.Gap(5), s.Padding(10, 10, 22, 10))
	NavCaption   = s.Of(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))

	Main = s.Of(s.Grow(1), s.Height(s.Fill), s.Direction(s.Vertical), s.Align(s.Stretch),
		s.Background(s.Palette.Background))

	TopBar = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12),
		s.Padding(14, 28), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface))

	Page = s.Of(s.Width(s.Fill), s.MaxWidth(1120), s.Direction(s.Vertical), s.Gap(24), s.Padding(30, 36))

	Card = s.Of(s.Direction(s.Vertical), s.Gap(14), s.Padding(22), s.Radius(16),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 3, Blur: 12, Color: s.RGBA(20, 40, 34, 0.055)}))

	SoftCard = s.Of(Card, s.Background(s.LightDark(s.Hex("#f1faf6"), s.Hex("#1a2a27"))),
		s.BorderColor(s.LightDark(s.Hex("#d3ece2"), s.Hex("#2a443d"))))

	Row = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Wrap(true))

	StatGrid = s.Of(s.Columns(s.Tracks(s.Fr(1), s.Fr(1), s.Fr(1), s.Fr(1))), s.Gap(14))

	StatCard = s.Of(s.Direction(s.Vertical), s.Gap(6), s.Padding(18), s.Radius(14),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))

	NavItem = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start),
		s.Padding(10, 12), s.Radius(10), s.TextColor(s.Palette.TextMuted))
	NavItemSelected = s.Of(s.Background(s.LightDark(s.Hex("#e1eee9"), s.Hex("#23352f"))),
		s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold))

	SectionTitle = s.Of(s.FontSize(25), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
	Heading      = s.Of(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	Subtitle     = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	Body         = s.Of(s.FontSize(13), s.TextColor(s.Palette.Text))
	Muted        = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	Code         = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	StatValue    = s.Of(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))

	Field = s.Of(s.Padding(8, 10), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface))

	Chip = s.Of(s.Padding(4, 10), s.Radius(999), s.FontSize(12), s.FontWeight(s.Medium),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))

	ChipOK   = s.Of(Chip, s.Background(s.LightDark(s.Hex("#e3f7ee"), s.Hex("#1a3a30"))), s.TextColor(s.Palette.Success))
	ChipSlow = s.Of(Chip, s.Background(s.LightDark(s.Hex("#fff5e0"), s.Hex("#3a2f1a"))), s.TextColor(s.Palette.Warning))
	ChipFail = s.Of(Chip, s.Background(s.LightDark(s.Hex("#fdeaea"), s.Hex("#3d2323"))), s.TextColor(s.Palette.Danger))
	ChipInfo = s.Of(Chip, s.Background(s.LightDark(s.Hex("#e8f3fb"), s.Hex("#1c3140"))), s.TextColor(s.Palette.Accent))

	RowDivider = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
)

// LightTheme 返回跟随系统的浅色主题，使用清新的薄荷绿强调色。
func LightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = s.Hex("#f6f8f7")
	t.Surface = s.Hex("#ffffff")
	t.SurfaceHover = s.Hex("#f0f7f4")
	t.SurfacePressed = s.Hex("#e5f1ec")
	t.Border = s.Hex("#e3e9e6")
	t.Text = s.Hex("#182522")
	t.TextMuted = s.Hex("#71807b")
	t.Accent = s.Hex("#18866d")
	t.AccentHover = s.Hex("#14765f")
	t.AccentPressed = s.Hex("#0f624f")
	t.AccentText = s.Hex("#ffffff")
	t.Success = s.Hex("#1d8b68")
	t.Warning = s.Hex("#b7791f")
	t.Danger = s.Hex("#c94f4f")
	t.Radius = 10
	return t
}

// DarkTheme 返回跟随系统的深色主题，保持同样的小清新色调。
func DarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#111715")
	t.Surface = s.Hex("#19211f")
	t.SurfaceHover = s.Hex("#222c29")
	t.SurfacePressed = s.Hex("#2b3733")
	t.Border = s.Hex("#2b3733")
	t.Text = s.Hex("#edf3f0")
	t.TextMuted = s.Hex("#9aa8a2")
	t.Accent = s.Hex("#4ec5a5")
	t.AccentHover = s.Hex("#5ed3b3")
	t.AccentPressed = s.Hex("#3fae90")
	t.AccentText = s.Hex("#10211c")
	t.Success = s.Hex("#4ec5a5")
	t.Warning = s.Hex("#e0a94b")
	t.Danger = s.Hex("#e47979")
	t.Radius = 10
	return t
}
