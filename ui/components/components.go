// Package components 存放可复用的原生 UI 公共组件，统一商业产品级视觉。
package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/ui/styles"
)

// tonePalette 返回状态色调的（浅底、前景、描边、实心圆点）颜色。
type tonePalette struct {
	bg, fg, border, dot s.Color
}

func toneOf(tone string) tonePalette {
	switch tone {
	case "ok":
		return tonePalette{
			bg: s.LightDark(s.Hex("#ECFDF3"), s.Hex("#0F2A22")), fg: s.LightDark(s.Hex("#067647"), s.Hex("#4ADE80")),
			border: s.LightDark(s.Hex("#ABEFC6"), s.Hex("#1E5B46")), dot: s.Hex("#12B76A"),
		}
	case "slow":
		return tonePalette{
			bg: s.LightDark(s.Hex("#FFFAEB"), s.Hex("#2A2212")), fg: s.LightDark(s.Hex("#B54708"), s.Hex("#FBBF24")),
			border: s.LightDark(s.Hex("#FEDF89"), s.Hex("#5C4718")), dot: s.Hex("#F79009"),
		}
	case "fail":
		return tonePalette{
			bg: s.LightDark(s.Hex("#FEF3F2"), s.Hex("#2E1A1B")), fg: s.LightDark(s.Hex("#B42318"), s.Hex("#F87171")),
			border: s.LightDark(s.Hex("#FECDCA"), s.Hex("#5F272A")), dot: s.Hex("#F04438"),
		}
	case "blue":
		return tonePalette{
			bg: s.LightDark(s.Hex("#EFF8FF"), s.Hex("#122230")), fg: s.LightDark(s.Hex("#175CD3"), s.Hex("#60A5FA")),
			border: s.LightDark(s.Hex("#B2DDFF"), s.Hex("#1E3A5F")), dot: s.Hex("#2E90FA"),
		}
	case "accent":
		return tonePalette{
			bg: s.LightDark(s.Hex("#ECFDF5"), s.Hex("#0F2A22")), fg: s.LightDark(s.Hex("#047857"), s.Hex("#34D399")),
			border: s.LightDark(s.Hex("#A7F3D0"), s.Hex("#1E5B46")), dot: s.Hex("#10B981"),
		}
	default:
		return tonePalette{
			bg: s.LightDark(s.Hex("#F2F4F7"), s.Hex("#1B2430")), fg: s.LightDark(s.Hex("#344054"), s.Hex("#C3CEDA")),
			border: s.LightDark(s.Hex("#E4E7EC"), s.Hex("#2A3543")), dot: s.Hex("#667085"),
		}
	}
}

// ---------- 容器 ----------

// Card 是标准内容卡片。
func Card(fn func()) ui.Element {
	return ui.Column().Style(styles.Card).Children(fn)
}

// CardTight 是紧凑卡片。
func CardTight(fn func()) ui.Element {
	return ui.Column().Style(styles.CardTight).Children(fn)
}

// HeroCard 是主操作提示卡片（淡翡翠绿背景）。
func HeroCard(fn func()) ui.Element {
	return ui.Column().Style(styles.HeroCard).Children(fn)
}

// ListCard 是承载分隔行列表的卡片。
func ListCard(fn func()) ui.Element {
	return ui.Column().Style(styles.ListCard).Children(fn)
}

// SoftCard 保留旧名称，等价于 HeroCard。
func SoftCard(fn func()) ui.Element {
	return HeroCard(fn)
}

// CardHeader 显示卡片标题、可选副标题与右侧操作区。
func CardHeader(title, subtitle string, trailing func()) ui.Element {
	return ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
			ui.Text(title).Style(styles.CardTitle).Role(ui.RoleHeading).Level(2)
			if subtitle != "" {
				ui.Text(subtitle).Style(styles.Subtitle)
			}
		})
		if trailing != nil {
			ui.Row().Style(styles.Row, s.Gap(8)).Children(trailing)
		}
	})
}

// SectionHeader 显示页面标题、说明与右侧操作区。
func SectionHeader(title, subtitle string, actions func()) ui.Element {
	return ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(20)).Children(func() {
		ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
			ui.Text(title).Style(styles.PageTitle).Role(ui.RoleHeading).Level(1)
			ui.Text(subtitle).Style(styles.PageSubtitle)
		})
		if actions != nil {
			ui.Row().Style(styles.Row, s.Justify(s.End), s.Gap(8)).Children(actions)
		}
	})
}

// Divider 是水平分隔线。
func Divider() ui.Element {
	return ui.Box().Style(styles.Divider)
}

// ---------- 文本与标签 ----------

// Heading 是无障碍标题。
func Heading(text string, level int) ui.Element {
	look := styles.Heading
	if level == 1 {
		look = styles.PageTitle
	}
	return ui.Text(text).Style(look).Role(ui.RoleHeading).Level(level)
}

// GroupTag 是浅色小标签（如“核心服务”）。
func GroupTag(text string) ui.Element {
	return ui.Text(text).Style(styles.Chip, s.NoWrap(true))
}

// StatusPill 显示带状态圆点的胶囊标签。
func StatusPill(text, tone string) ui.Element {
	p := toneOf(tone)
	pill := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(3, 9), s.Radius(999),
		s.BorderWidth(1), s.Background(p.bg), s.BorderColor(p.border), s.TextColor(p.fg))
	return ui.Row().Style(pill).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(999), s.Background(p.dot))
		ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.NoWrap(true))
	})
}

// IconTile 是带浅色底的圆角图标块。
func IconTile(icon *ui.SVG, tone string) ui.Element {
	p := toneOf(tone)
	return ui.Row().Style(styles.IconTile, s.Background(p.bg), s.TextColor(p.fg)).Children(func() {
		ui.Icon(icon).Style(s.Width(17), s.Height(17))
	})
}

// StatCard 是仪表盘统计卡片。
func StatCard(icon *ui.SVG, label string, value *ui.Memo[int], footnote, tone string) ui.Element {
	return ui.Column().Style(styles.StatCard).Children(func() {
		ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
			ui.Text(label).Style(styles.StatLabel)
			IconTile(icon, tone)
		})
		ui.Textf("%d", value).Style(styles.StatValue)
		ui.Text(footnote).Style(styles.Caption)
	})
}

// InfoPair 是左右分布的信息条目。
func InfoPair(label, value string) ui.Element {
	return ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text(label).Style(styles.Caption)
		ui.Text(value).Style(styles.Body, s.FontWeight(s.Medium))
	})
}

// EmptyState 是列表为空时的占位提示。
func EmptyState(icon *ui.SVG, title, desc string) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(26, 16)).Children(func() {
		ui.Row().Style(s.Width(40), s.Height(40), s.Radius(12), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.LightDark(s.Hex("#F2F4F7"), s.Hex("#1B2430"))),
			s.TextColor(s.Palette.TextMuted)).Children(func() {
			ui.Icon(icon).Style(s.Width(18), s.Height(18))
		})
		ui.Text(title).Style(styles.Body, s.FontWeight(s.Medium))
		ui.Text(desc).Style(styles.Muted, s.TextAlign(s.Center))
	})
}

// ---------- 按钮 ----------

// PrimaryButton 是强调主按钮。
func PrimaryButton[V ui.StringValue](label V, onClick func()) ui.Element {
	return ui.PrimaryButton(label).Style(styles.BtnPrimary).OnClick(onClick)
}

// PrimaryIconButton 是带前置图标的主按钮。
func PrimaryIconButton(icon *ui.SVG, label string, onClick func()) ui.Element {
	return ui.PrimaryButton("").Label(label).Style(styles.BtnPrimary).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.Width(15), s.Height(15))
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.NoWrap(true))
	})
}

// SecondaryButton 是次按钮（白底描边）。
func SecondaryButton[V ui.StringValue](label V, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnSecondary).OnClick(onClick)
}

// SecondaryIconButton 是带前置图标的次按钮。
func SecondaryIconButton(icon *ui.SVG, label string, onClick func()) ui.Element {
	return ui.Button("").Label(label).Style(styles.BtnSecondary).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.Width(14), s.Height(14))
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
	})
}

// GhostButton 是低强调的文字按钮。
func GhostButton[V ui.StringValue](label V, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnGhost).OnClick(onClick)
}

// SmallButton 是小号次按钮。
func SmallButton(label string, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnSecondary, styles.BtnSmall).OnClick(onClick)
}

// DangerButton 是危险操作文字按钮。
func DangerButton(label string, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnDanger).OnClick(onClick)
}

// IconButton 是仅显示图标的按钮（带无障碍名称与提示）。
func IconButton(icon *ui.SVG, label, tip string, onClick func()) ui.Element {
	el := ui.Button("").Label(label).Tooltip(tip).Style(styles.BtnIcon).OnClick(onClick)
	return el.Children(func() {
		ui.Icon(icon).Style(s.Width(15), s.Height(15))
	})
}

// PillButton 是胶囊形的候选 IP 按钮。
func PillButton(label, tip string, onClick func()) ui.Element {
	return ui.Button(label).Style(styles.BtnChip).Tooltip(tip).OnClick(onClick)
}

// ---------- 消息条 ----------

// MessageBar 显示全局中文提示条，文本为空时自动隐藏。
func MessageBar(text *ui.Signal[string], tone *ui.Signal[string]) ui.Element {
	return ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return text.Get() != "" }, func() {
			bar := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
				s.Width(s.Fill), s.Margin(0, 0, 14, 0), s.Padding(9, 14), s.Radius(12), s.BorderWidth(1),
				s.Shadow(styles.ShadowLift),
				s.Background(s.LightDark(s.Hex("#ECFDF3"), s.Hex("#10241F"))),
				s.BorderColor(s.LightDark(s.Hex("#ABEFC6"), s.Hex("#1F4A3F"))),
				s.TextColor(s.LightDark(s.Hex("#067647"), s.Hex("#4ADE80"))))
			ui.Row().Style(bar,
				s.When(func() bool { return tone.Get() == "error" },
					s.Background(s.LightDark(s.Hex("#FEF3F2"), s.Hex("#2E1A1B"))),
					s.BorderColor(s.LightDark(s.Hex("#FECDCA"), s.Hex("#5F272A"))),
					s.TextColor(s.LightDark(s.Hex("#B42318"), s.Hex("#F87171")))),
				s.When(func() bool { return tone.Get() == "info" },
					s.Background(s.LightDark(s.Hex("#F8FAFC"), s.Hex("#141C25"))),
					s.BorderColor(s.Palette.Border),
					s.TextColor(s.Palette.Text))).
				Role(ui.RoleStatus).Children(func() {
				ui.Show(func() bool { return tone.Get() == "error" }, func() {
					ui.Icon(Alert).Style(s.Width(16), s.Height(16))
				})
				ui.Show(func() bool { return tone.Get() == "info" }, func() {
					ui.Icon(Info).Style(s.Width(16), s.Height(16))
				})
				ui.Show(func() bool { return tone.Get() != "error" && tone.Get() != "info" }, func() {
					ui.Icon(CheckCircle).Style(s.Width(16), s.Height(16))
				})
				ui.Text(text).Style(styles.Body, s.FontWeight(s.Medium), s.Grow(1))
			})
		})
	})
}
