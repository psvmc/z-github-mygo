package components

import "github.com/egoist/mygo/ui"

// 内置 SVG 图标（Lucide 风格线性图标），使用 currentColor 跟随文本颜色。

func icon(svg string) *ui.SVG {
	return ui.MustParseSVG([]byte(svg))
}

func stroke(paths string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`
}

var (
	// LogoBadge 是侧边栏品牌标识：翡翠绿渐变圆角方块 + 白色拓扑连接图标。
	LogoBadge = icon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40">
<defs><linearGradient id="lg" x1="0" y1="0" x2="1" y2="1">
<stop offset="0" stop-color="#34D399"/><stop offset="1" stop-color="#0D9488"/>
</linearGradient></defs>
<rect width="40" height="40" rx="11" fill="url(#lg)"/>
<g fill="none" stroke="#FFFFFF" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round">
<circle cx="13.5" cy="13" r="2.6"/><circle cx="26.5" cy="13" r="2.6"/>
<circle cx="20" cy="27" r="2.6"/>
<path d="M16 13h8M14.8 15.3l4 9.4M25.2 15.3l-4 9.4"/>
</g></svg>`)

	Activity     = icon(stroke(`<path d="M22 12h-4l-3 9L9 3l-3 9H2"/>`))
	Server       = icon(stroke(`<rect x="2" y="3" width="20" height="7" rx="2"/><rect x="2" y="14" width="20" height="7" rx="2"/><path d="M6 6.5h.01M6 17.5h.01"/>`))
	History      = icon(stroke(`<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l3 2"/>`))
	Info         = icon(stroke(`<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><path d="M12 8h.01"/>`))
	Refresh      = icon(stroke(`<path d="M21 12a9 9 0 0 1-15.5 6.2L3 16"/><path d="M3 21v-5h5"/><path d="M3 12a9 9 0 0 1 15.5-6.2L21 8"/><path d="M21 3v5h-5"/>`))
	Sparkles     = icon(stroke(`<path d="M12 3l1.8 4.7L18.5 9.5l-4.7 1.8L12 16l-1.8-4.7L5.5 9.5l4.7-1.8z"/><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8z"/>`))
	Check        = icon(stroke(`<path d="M20 6L9 17l-5-5"/>`))
	CheckCircle  = icon(stroke(`<circle cx="12" cy="12" r="9"/><path d="M8.5 12.5l2.5 2.5 4.5-5"/>`))
	Alert        = icon(stroke(`<path d="M10.3 3.6L2.2 17.5A2 2 0 0 0 4 20.5h16a2 2 0 0 0 1.8-3L13.7 3.6a2 2 0 0 0-3.4 0z"/><path d="M12 9v4"/><path d="M12 17h.01"/>`))
	Clock        = icon(stroke(`<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`))
	Globe        = icon(stroke(`<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>`))
	Copy         = icon(stroke(`<rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>`))
	Save         = icon(stroke(`<path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><path d="M17 21v-8H7v8M7 3v5h8"/>`))
	Trash        = icon(stroke(`<path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/><path d="M10 11v6M14 11v6"/>`))
	Edit         = icon(stroke(`<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>`))
	Plus         = icon(stroke(`<path d="M12 5v14M5 12h14"/>`))
	ChevronRight = icon(stroke(`<path d="M9 6l6 6-6 6"/>`))
	ArrowLeft    = icon(stroke(`<path d="M19 12H5M12 19l-7-7 7-7"/>`))
	Download     = icon(stroke(`<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="M7 10l5 5 5-5M12 15V3"/>`))
	RotateCcw    = icon(stroke(`<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/>`))
	Radar        = icon(stroke(`<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="5"/><circle cx="12" cy="12" r="1"/>`))
	Database     = icon(stroke(`<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5"/><path d="M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/>`))
	Cpu          = icon(stroke(`<rect x="6" y="6" width="12" height="12" rx="2"/><path d="M9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4"/>`))
	Palette      = icon(stroke(`<path d="M12 3a9 9 0 0 0 0 18c1.5 0 2.5-1 2.5-2.2 0-1.1-.8-1.8-.8-2.8 0-.9.7-1.5 1.8-1.5H17a4 4 0 0 0 4-4c0-4.2-4-7.5-9-7.5z"/><circle cx="7.5" cy="11" r="1"/><circle cx="10.5" cy="7.5" r="1"/><circle cx="15" cy="8" r="1"/>`))
	Shield       = icon(stroke(`<path d="M12 22s8-3.5 8-10V5l-8-3-8 3v7c0 6.5 8 10 8 10z"/><path d="M9 12l2 2 4-4"/>`))
	Layers       = icon(stroke(`<path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 12l10 5 10-5"/><path d="M2 17l10 5 10-5"/>`))
	Zap          = icon(stroke(`<path d="M13 2L3 14h8l-1 8 11-13h-8z"/>`))

	WinMin   = icon(stroke(`<path d="M5 12h14"/>`))
	WinMax   = icon(stroke(`<rect x="4" y="4" width="16" height="16" rx="2"/>`))
	WinClose = icon(stroke(`<path d="M6 6l12 12M18 6L6 18"/>`))
)
