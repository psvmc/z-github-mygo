// Package styles 集中定义原生 UI 的设计系统与主题。
// 视觉语言：清爽的浅色侧边栏（深色主题自动适配）+ 跟随系统的浅色/深色内容区，
// 统一的间距、圆角、阴影与状态色，所有颜色基于 s.LightDark 自动适配主题。
package styles

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// ---------- 布局 ----------
	Root = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal), s.Align(s.Stretch))

	Sidebar = s.Of(s.Width(228), s.Height(s.Fill), s.Direction(s.Vertical), s.Padding(14, 12), s.Gap(4),
		s.Background(s.LightDark(s.Hex("#FFFFFF"), s.Hex("#151D26"))),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))

	SidebarBrand  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(4, 6, 18, 6))
	BrandTitle    = s.Of(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
	BrandSubtitle = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	BrandBadge    = s.Of(s.Padding(2, 7), s.Radius(999), s.FontSize(10), s.FontWeight(s.Medium),
		s.Background(s.LightDark(s.Hex("#F2F4F7"), s.Hex("#283543"))),
		s.TextColor(s.LightDark(s.Hex("#475467"), s.Hex("#A8B8C8"))))

	NavCaption = s.Of(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.LetterSpacing(0.9))
	NavBase    = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Gap(10),
		s.Padding(9, 10), s.Radius(9), s.BorderWidth(0), s.Background(s.Transparent),
		s.TextColor(s.LightDark(s.Hex("#475467"), s.Hex("#A7B4C4"))), s.FontSize(13), s.FontWeight(s.Medium),
		s.Hover(s.Background(s.LightDark(s.Hex("#F2F4F7"), s.Hex("#232E3A"))),
			s.TextColor(s.LightDark(s.Hex("#0F172A"), s.Hex("#EDF2F7")))),
		s.Pressed(s.Background(s.LightDark(s.Hex("#E9ECF1"), s.Hex("#2A3644")))))
	NavSelected = s.Of(
		s.Background(s.LightDark(s.Hex("#ECFDF5"), s.Hex("#1E3A32"))),
		s.TextColor(s.LightDark(s.Hex("#047857"), s.Hex("#6EE7B7"))),
		s.FontWeight(s.Semibold))
	NavText      = s.Of(s.FontSize(13), s.FontWeight(s.Medium))
	NavIndicator = s.Of(s.Width(3), s.Height(15), s.Radius(2))

	SidebarSpacer = s.Of(s.Grow(1))
	SidebarFooter = s.Of(s.Direction(s.Vertical), s.Gap(7), s.Padding(10, 12), s.Radius(10),
		s.Background(s.LightDark(s.Hex("#F8FAFC"), s.Hex("#1C2732"))),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	StatusDot   = s.Of(s.Width(7), s.Height(7), s.Radius(999), s.Background(s.Hex("#22C55E")))
	FooterText  = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
	FooterMuted = s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted))

	Main   = s.Of(s.Grow(1), s.Height(s.Fill), s.Direction(s.Vertical), s.Align(s.Stretch), s.Background(s.Palette.Background))
	TopBar = s.Of(s.Width(s.Fill), s.Height(54), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12),
		s.Padding(0, 20), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	TopBarTitle    = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	TopBarSubtitle = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	WindowControls = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2))
	WindowControl  = s.Of(s.Width(32), s.Height(28), s.Padding(0), s.Radius(7), s.BorderWidth(0), s.Background(s.Transparent),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	WindowClose = s.Of(WindowControl,
		s.Hover(s.Background(s.Hex("#E5484D")), s.TextColor(s.Hex("#FFFFFF"))),
		s.Pressed(s.Background(s.Hex("#C93C40")), s.TextColor(s.Hex("#FFFFFF"))))

	Page = s.Of(s.Width(s.Fill), s.MaxWidth(1040), s.Direction(s.Vertical), s.Gap(20), s.Padding(24, 32, 28, 32))

	// ---------- 容器 ----------
	// ShadowCard 是卡片默认的轻阴影，ShadowLift 是浮层/提示条阴影。
	ShadowCard = s.BoxShadow{Y: 1, Blur: 3, Spread: 0, Color: s.RGBA(16, 24, 40, 0.05)}
	ShadowLift = s.BoxShadow{Y: 6, Blur: 18, Spread: -4, Color: s.RGBA(16, 24, 40, 0.12)}

	Card = s.Of(s.Direction(s.Vertical), s.Gap(14), s.Padding(18), s.Radius(14),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(ShadowCard))
	CardTight = s.Of(Card, s.Gap(10), s.Padding(14))
	ListCard  = s.Of(s.Direction(s.Vertical), s.Gap(0), s.Padding(4, 8), s.Radius(14),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(ShadowCard))
	HeroCard = s.Of(s.Direction(s.Vertical), s.Gap(12), s.Padding(18), s.Radius(14),
		s.Background(s.LightDark(s.Hex("#F0FDF9"), s.Hex("#10241F"))),
		s.BorderWidth(1), s.BorderColor(s.LightDark(s.Hex("#C7F0E3"), s.Hex("#1F4A3F"))))
	SummaryCard = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(12, 16), s.Radius(12),
		s.Background(s.LightDark(s.Hex("#F8FAFC"), s.Hex("#141C25"))),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	StatCard = s.Of(s.Direction(s.Vertical), s.Gap(10), s.Padding(16, 18), s.Radius(14),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(ShadowCard))
	CodeBlock = s.Of(s.Direction(s.Vertical), s.Gap(0), s.Padding(12, 14), s.Radius(10),
		s.Background(s.LightDark(s.Hex("#0F172A"), s.Hex("#0B111A"))),
		s.BorderWidth(1), s.BorderColor(s.LightDark(s.Hex("#1E293B"), s.Hex("#1B2430"))))
	CodeText = s.Of(s.FontSize(12), s.TextColor(s.Hex("#CBD5E1")), s.LineHeight(1.65))

	Row        = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Wrap(true))
	RowNoWrap  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10))
	Stack      = s.Of(s.Direction(s.Vertical), s.Gap(12))
	Divider    = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
	RowDivider = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))

	StatGrid = s.Of(s.Columns(s.Repeat(4, s.Fr(1))), s.Gap(14))
	TwoCol   = s.Of(s.Columns(s.Tracks(s.Fr(1.18), s.Fr(1))), s.Gap(20), s.Align(s.Start))
	ThreeCol = s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(10))
	InfoGrid = s.Of(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(14))

	// ---------- 文字 ----------
	PageTitle    = s.Of(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.LetterSpacing(-0.2))
	PageSubtitle = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.55))
	CardTitle    = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	Heading      = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	Subtitle     = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	Body         = s.Of(s.FontSize(13), s.TextColor(s.Palette.Text), s.LineHeight(1.5))
	Muted        = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	Caption      = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	StatValue    = s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.LetterSpacing(-0.5))
	StatLabel    = s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))

	// ---------- 图标与标签 ----------
	IconTile = s.Of(s.Width(34), s.Height(34), s.Radius(10), s.Align(s.Center), s.Justify(s.Center))
	Chip     = s.Of(s.Padding(2, 7), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium),
		s.Background(s.LightDark(s.Hex("#F2F4F7"), s.Hex("#1B2430"))),
		s.TextColor(s.LightDark(s.Hex("#475467"), s.Hex("#A7B4C2"))))

	// ---------- 按钮 ----------
	BtnPrimary = s.Of(s.Padding(9, 15), s.Radius(9), s.FontSize(13), s.FontWeight(s.Semibold), s.BorderWidth(0),
		s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(16, 24, 40, 0.14)}))
	BtnSecondary = s.Of(s.Padding(9, 13), s.Radius(9), s.FontSize(13), s.FontWeight(s.Medium),
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	BtnGhost = s.Of(s.Padding(8, 11), s.Radius(8), s.FontSize(12), s.FontWeight(s.Medium), s.BorderWidth(0),
		s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	BtnDanger = s.Of(s.Padding(8, 11), s.Radius(8), s.FontSize(12), s.FontWeight(s.Medium), s.BorderWidth(0),
		s.Background(s.Transparent), s.TextColor(s.Palette.Danger),
		s.Hover(s.Background(s.LightDark(s.Hex("#FEF3F2"), s.Hex("#3A1D1D")))),
		s.Pressed(s.Background(s.LightDark(s.Hex("#FDE3E1"), s.Hex("#4A2222")))))
	BtnSmall = s.Of(s.Padding(6, 10), s.Radius(7), s.FontSize(12), s.FontWeight(s.Medium))
	BtnIcon  = s.Of(s.Width(30), s.Height(28), s.Padding(0), s.Radius(7), s.BorderWidth(0), s.Background(s.Transparent),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	BtnChip = s.Of(s.Padding(5, 10), s.Radius(8), s.FontSize(12), s.FontWeight(s.Medium), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)))
)

// LightTheme 返回精致的浅色主题：冷灰背景、纯白卡片、翡翠绿强调色。
func LightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = s.Hex("#F4F5F7")
	t.Surface = s.Hex("#FFFFFF")
	t.SurfaceHover = s.Hex("#F6F7F9")
	t.SurfacePressed = s.Hex("#EEF0F3")
	t.Border = s.Hex("#E4E7EC")
	t.BorderStrong = s.Hex("#C9CED6")
	t.Text = s.Hex("#0F172A")
	t.TextMuted = s.Hex("#667085")
	t.Accent = s.Hex("#0E9F77")
	t.AccentHover = s.Hex("#0C8865")
	t.AccentPressed = s.Hex("#0A7255")
	t.AccentText = s.Hex("#FFFFFF")
	t.Success = s.Hex("#0E9F6E")
	t.Warning = s.Hex("#D97706")
	t.Danger = s.Hex("#DC2626")
	t.Selection = s.RGBA(14, 159, 119, 0.18)
	t.Scrollbar = s.Hex("#CBD2DC")
	t.ScrollbarWidth = 8
	t.Radius = 9
	return t
}

// DarkTheme 返回精致的深色主题：墨黑背景、深灰卡片、高亮薄荷绿强调色。
func DarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#0B0F14")
	t.Surface = s.Hex("#121820")
	t.SurfaceHover = s.Hex("#1A222D")
	t.SurfacePressed = s.Hex("#222C39")
	t.Border = s.Hex("#232D3A")
	t.BorderStrong = s.Hex("#364357")
	t.Text = s.Hex("#E8EEF5")
	t.TextMuted = s.Hex("#8B98A9")
	t.Accent = s.Hex("#2DD4A7")
	t.AccentHover = s.Hex("#45E0B7")
	t.AccentPressed = s.Hex("#1FBB91")
	t.AccentText = s.Hex("#06231A")
	t.Success = s.Hex("#34D399")
	t.Warning = s.Hex("#FBBF24")
	t.Danger = s.Hex("#F87171")
	t.Selection = s.RGBA(45, 212, 167, 0.22)
	t.Scrollbar = s.Hex("#34414F")
	t.ScrollbarWidth = 8
	t.Radius = 9
	return t
}
