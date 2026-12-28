package vapp

import "github.com/vivaui/viva/gfx"

// Every icon is a compiled vector path, so it stays crisp at any size and
// takes the theme's tint.
var (
	icoChevron = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{gfx.MoveTo(9, 6), gfx.LineTo(15, 12), gfx.LineTo(9, 18)}}

	icoFolder = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3, 7),
			gfx.LineTo(3, 18),
			gfx.QuadTo(3, 20, 5, 20),
			gfx.LineTo(19, 20),
			gfx.QuadTo(21, 20, 21, 18),
			gfx.LineTo(21, 9),
			gfx.QuadTo(21, 7, 19, 7),
			gfx.LineTo(11, 7),
			gfx.LineTo(9, 4),
			gfx.LineTo(5, 4),
			gfx.QuadTo(3, 4, 3, 7),
		}}

	icoNote = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(14, 3),
			gfx.LineTo(6, 3),
			gfx.QuadTo(4, 3, 4, 5),
			gfx.LineTo(4, 19),
			gfx.QuadTo(4, 21, 6, 21),
			gfx.LineTo(18, 21),
			gfx.QuadTo(20, 21, 20, 19),
			gfx.LineTo(20, 9),
			gfx.LineTo(14, 3),
			gfx.MoveTo(14, 3),
			gfx.LineTo(14, 9),
			gfx.LineTo(20, 9),
		}}

	icoLink = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(10, 13),
			gfx.CubicTo(11, 14.3, 12.6, 15, 14, 15),
			gfx.CubicTo(15.4, 15, 17, 14.3, 18, 13),
			gfx.LineTo(20, 11),
			gfx.CubicTo(21.3, 9.7, 21.3, 7.3, 20, 6),
			gfx.CubicTo(18.7, 4.7, 16.3, 4.7, 15, 6),
			gfx.LineTo(13.6, 7.4),
			gfx.MoveTo(14, 11),
			gfx.CubicTo(13, 9.7, 11.4, 9, 10, 9),
			gfx.CubicTo(8.6, 9, 7, 9.7, 6, 11),
			gfx.LineTo(4, 13),
			gfx.CubicTo(2.7, 14.3, 2.7, 16.7, 4, 18),
			gfx.CubicTo(5.3, 19.3, 7.7, 19.3, 9, 18),
			gfx.LineTo(10.4, 16.6),
		}}

	icoDoc = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(6, 3),
			gfx.LineTo(14, 3),
			gfx.LineTo(20, 9),
			gfx.LineTo(20, 19),
			gfx.QuadTo(20, 21, 18, 21),
			gfx.LineTo(6, 21),
			gfx.QuadTo(4, 21, 4, 19),
			gfx.LineTo(4, 5),
			gfx.QuadTo(4, 3, 6, 3),
			gfx.MoveTo(8, 12),
			gfx.LineTo(16, 12),
			gfx.MoveTo(8, 16),
			gfx.LineTo(14, 16),
		}}

	icoImage = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 5),
			gfx.LineTo(20, 5),
			gfx.LineTo(20, 19),
			gfx.LineTo(4, 19),
			gfx.ClosePath(),
			gfx.MoveTo(4, 16),
			gfx.LineTo(9, 11),
			gfx.LineTo(13, 15),
			gfx.LineTo(16, 12),
			gfx.LineTo(20, 16),
		}}

	icoSearch = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(11, 4),
			gfx.CubicTo(14.9, 4, 18, 7.1, 18, 11),
			gfx.CubicTo(18, 14.9, 14.9, 18, 11, 18),
			gfx.CubicTo(7.1, 18, 4, 14.9, 4, 11),
			gfx.CubicTo(4, 7.1, 7.1, 4, 11, 4),
			gfx.MoveTo(16, 16),
			gfx.LineTo(20, 20),
		}}

	icoLock = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(6, 11), gfx.LineTo(18, 11),
			gfx.LineTo(18, 20), gfx.LineTo(6, 20), gfx.ClosePath(),
			gfx.MoveTo(8.5, 11),
			gfx.LineTo(8.5, 8),
			gfx.CubicTo(8.5, 5.5, 10.1, 3.8, 12, 3.8),
			gfx.CubicTo(13.9, 3.8, 15.5, 5.5, 15.5, 8),
			gfx.LineTo(15.5, 11),
		}}

	icoInfo = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 4),
			gfx.CubicTo(16.4, 4, 20, 7.6, 20, 12),
			gfx.CubicTo(20, 16.4, 16.4, 20, 12, 20),
			gfx.CubicTo(7.6, 20, 4, 16.4, 4, 12),
			gfx.CubicTo(4, 7.6, 7.6, 4, 12, 4),
			gfx.MoveTo(12, 10.5), gfx.LineTo(12, 16),
			gfx.MoveTo(12, 7.6), gfx.LineTo(12, 7.7),
		}}

	// sliders, not a sun: the settings button must not read as the theme one
	icoGear = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 7), gfx.LineTo(20, 7),
			gfx.MoveTo(4, 12), gfx.LineTo(20, 12),
			gfx.MoveTo(4, 17), gfx.LineTo(20, 17),
			gfx.MoveTo(9, 4), gfx.LineTo(9, 10),
			gfx.MoveTo(15, 9), gfx.LineTo(15, 15),
			gfx.MoveTo(9, 14), gfx.LineTo(9, 20),
		}}

	icoPlus = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 5), gfx.LineTo(12, 19),
			gfx.MoveTo(5, 12), gfx.LineTo(19, 12),
		}}

	icoBook = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 5),
			gfx.QuadTo(4, 3, 6, 3),
			gfx.LineTo(11, 3),
			gfx.LineTo(11, 20),
			gfx.LineTo(6, 20),
			gfx.QuadTo(4, 20, 4, 18),
			gfx.ClosePath(),
			gfx.MoveTo(20, 5),
			gfx.QuadTo(20, 3, 18, 3),
			gfx.LineTo(13, 3),
			gfx.LineTo(13, 20),
			gfx.LineTo(18, 20),
			gfx.QuadTo(20, 20, 20, 18),
		}}

	icoChevronDown = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{gfx.MoveTo(6, 9), gfx.LineTo(12, 15), gfx.LineTo(18, 9)}}

	icoExternal = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(14, 4), gfx.LineTo(20, 4), gfx.LineTo(20, 10),
			gfx.MoveTo(20, 4), gfx.LineTo(11, 13),
			gfx.MoveTo(18, 14), gfx.LineTo(18, 19), gfx.LineTo(5, 19), gfx.LineTo(5, 6), gfx.LineTo(10, 6),
		}}
)

var icoCloseAll = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		// two crosses: "close the others"
		gfx.MoveTo(4, 8), gfx.LineTo(11, 15),
		gfx.MoveTo(11, 8), gfx.LineTo(4, 15),
		gfx.MoveTo(14, 8), gfx.LineTo(21, 15),
		gfx.MoveTo(21, 8), gfx.LineTo(14, 15),
	}}

var icoMoon = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(20, 14),
		gfx.CubicTo(18.9, 14.5, 17.7, 14.8, 16.4, 14.8),
		gfx.CubicTo(11.9, 14.8, 8.2, 11.1, 8.2, 6.6),
		gfx.CubicTo(8.2, 5.3, 8.5, 4.1, 9, 3),
		gfx.CubicTo(5.3, 4.2, 2.6, 7.7, 2.6, 11.8),
		gfx.CubicTo(2.6, 16.9, 6.7, 21, 11.8, 21),
		gfx.CubicTo(15.9, 21, 19.4, 18.3, 20.6, 14.6),
		gfx.ClosePath(),
	}}

var icoSun = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(12, 7),
		gfx.CubicTo(14.8, 7, 17, 9.2, 17, 12),
		gfx.CubicTo(17, 14.8, 14.8, 17, 12, 17),
		gfx.CubicTo(9.2, 17, 7, 14.8, 7, 12),
		gfx.CubicTo(7, 9.2, 9.2, 7, 12, 7),
		gfx.ClosePath(),
		gfx.MoveTo(12, 3), gfx.LineTo(12, 5),
		gfx.MoveTo(12, 19), gfx.LineTo(12, 21),
		gfx.MoveTo(3, 12), gfx.LineTo(5, 12),
		gfx.MoveTo(19, 12), gfx.LineTo(21, 12),
		gfx.MoveTo(5.6, 5.6), gfx.LineTo(7, 7),
		gfx.MoveTo(17, 17), gfx.LineTo(18.4, 18.4),
		gfx.MoveTo(18.4, 5.6), gfx.LineTo(17, 7),
		gfx.MoveTo(7, 17), gfx.LineTo(5.6, 18.4),
	}}

var icoCheck = gfx.Icon{ViewBox: 24, Stroke: 2.5, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(5, 13), gfx.LineTo(10, 18), gfx.LineTo(19, 7),
	}}

var icoSave = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(5, 4), gfx.LineTo(17, 4), gfx.LineTo(20, 7), gfx.LineTo(20, 19),
		gfx.LineTo(5, 19), gfx.ClosePath(),
		gfx.MoveTo(8, 19), gfx.LineTo(8, 13), gfx.LineTo(16, 13), gfx.LineTo(16, 19),
		gfx.MoveTo(8, 4), gfx.LineTo(8, 9), gfx.LineTo(14, 9),
	}}

var icoEdit = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(4, 20), gfx.LineTo(5, 15), gfx.LineTo(16, 4),
		gfx.CubicTo(17.4, 2.6, 19.4, 2.6, 20.8, 4),
		gfx.CubicTo(22.2, 5.4, 22.2, 7.4, 20.8, 8.8),
		gfx.LineTo(9.8, 19.8), gfx.LineTo(4, 20), gfx.ClosePath(),
	}}

var icoTrash = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(4, 7), gfx.LineTo(20, 7),
		gfx.MoveTo(9, 7), gfx.LineTo(9, 4), gfx.LineTo(15, 4), gfx.LineTo(15, 7),
		gfx.MoveTo(6, 7), gfx.LineTo(7, 20), gfx.LineTo(17, 20), gfx.LineTo(18, 7),
		gfx.MoveTo(10, 11), gfx.LineTo(10, 16),
		gfx.MoveTo(14, 11), gfx.LineTo(14, 16),
	}}

var icoArrowUp = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(12, 19), gfx.LineTo(12, 6),
		gfx.MoveTo(6, 12), gfx.LineTo(12, 6), gfx.LineTo(18, 12),
	}}

var icoArrowDown = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(12, 5), gfx.LineTo(12, 18),
		gfx.MoveTo(6, 12), gfx.LineTo(12, 18), gfx.LineTo(18, 12),
	}}

var icoClose = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(7, 7), gfx.LineTo(17, 17),
		gfx.MoveTo(17, 7), gfx.LineTo(7, 17),
	}}

var icoOutline = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(4, 6), gfx.LineTo(20, 6),
		gfx.MoveTo(8, 12), gfx.LineTo(20, 12),
		gfx.MoveTo(8, 18), gfx.LineTo(20, 18),
		gfx.MoveTo(4, 12), gfx.LineTo(4.1, 12),
		gfx.MoveTo(4, 18), gfx.LineTo(4.1, 18),
	}}

var icoStar = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(12, 3), gfx.LineTo(14.8, 9), gfx.LineTo(21, 9.8),
		gfx.LineTo(16.4, 14), gfx.LineTo(17.6, 20.5), gfx.LineTo(12, 17.4),
		gfx.LineTo(6.4, 20.5), gfx.LineTo(7.6, 14), gfx.LineTo(3, 9.8), gfx.LineTo(9.2, 9),
		gfx.ClosePath(),
	}}

var icoFlag = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(5, 21), gfx.LineTo(5, 4),
		gfx.MoveTo(5, 4), gfx.LineTo(18, 4), gfx.LineTo(15, 9), gfx.LineTo(18, 14), gfx.LineTo(5, 14),
	}}

var icoTag = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(4, 5), gfx.LineTo(4, 12), gfx.LineTo(12, 20), gfx.LineTo(20, 12),
		gfx.LineTo(12, 4), gfx.LineTo(4, 5), gfx.ClosePath(),
		gfx.MoveTo(8.5, 8.5), gfx.LineTo(8.6, 8.5),
	}}

var icoBulb = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(12, 3),
		gfx.CubicTo(15.3, 3, 18, 5.7, 18, 9),
		gfx.CubicTo(18, 11, 17, 12.4, 16, 13.6),
		gfx.LineTo(16, 16), gfx.LineTo(8, 16), gfx.LineTo(8, 13.6),
		gfx.CubicTo(7, 12.4, 6, 11, 6, 9),
		gfx.CubicTo(6, 5.7, 8.7, 3, 12, 3),
		gfx.ClosePath(),
		gfx.MoveTo(9, 19), gfx.LineTo(15, 19),
	}}

var icoCalendar = gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(5, 6), gfx.LineTo(19, 6), gfx.QuadTo(21, 6, 21, 8),
		gfx.LineTo(21, 19), gfx.QuadTo(21, 21, 19, 21), gfx.LineTo(5, 21),
		gfx.QuadTo(3, 21, 3, 19), gfx.LineTo(3, 8), gfx.QuadTo(3, 6, 5, 6),
		gfx.MoveTo(3, 11), gfx.LineTo(21, 11),
		gfx.MoveTo(8, 3), gfx.LineTo(8, 7), gfx.MoveTo(16, 3), gfx.LineTo(16, 7),
	}}

// iconItem is one pickable picture. Group is the chip it is listed under.
type iconItem struct {
	Key   string
	Label string
	Group string
	Icon  gfx.Icon
}

// iconLibrary is what the icon picker offers.
var iconLibrary = []iconItem{
	// 文件与内容
	{"folder", "目录", "文件", icoFolder},
	{"note", "笔记", "文件", icoNote},
	{"doc", "文档", "文件", icoDoc},
	{"link", "链接", "文件", icoLink},
	{"image", "图片", "文件", icoImage},
	{"book", "图书", "文件", icoBook},
	{"bookmark", "书签", "文件", icoBookmark},
	{"tag", "标签", "文件", icoTag},
	{"mail", "邮件", "文件", icoMail},
	{"grid", "表格", "文件", icoGrid},
	{"database", "数据", "文件", icoDatabase},
	// 符号
	{"star", "星标", "符号", icoStar},
	{"flag", "旗帜", "符号", icoFlag},
	{"heart", "喜欢", "符号", icoHeart},
	{"bulb", "灵感", "符号", icoBulb},
	{"bolt", "想法", "符号", icoBolt},
	{"target", "目标", "符号", icoTarget},
	{"shield", "安全", "符号", icoShield},
	{"lock", "锁定", "符号", icoLock},
	{"check", "完成", "符号", icoCheckCircle},
	{"cross", "取消", "符号", icoCrossCircle},
	{"eye", "关注", "符号", icoEye},
	// 生活与工作
	{"calendar", "日历", "生活", icoCalendar},
	{"clock", "时间", "生活", icoClock},
	{"pin", "地点", "生活", icoPin},
	{"home", "家庭", "生活", icoHome},
	{"gift", "礼物", "生活", icoGift},
	{"leaf", "生活", "生活", icoLeaf},
	{"cloud", "云", "生活", icoCloud},
	{"globe", "网络", "生活", icoGlobe},
	// 技术与杂项
	{"user", "人物", "杂项", icoUser},
	{"pen", "写作", "杂项", icoPen},
	{"scissors", "剪贴", "杂项", icoScissors},
	{"music", "音乐", "杂项", icoMusic},
	{"video", "视频", "杂项", icoVideo},
	{"code", "代码", "杂项", icoCode},
	{"terminal", "终端", "杂项", icoTerminal},
	{"download", "下载", "杂项", icoDownload},
	{"upload", "上传", "杂项", icoUpload},
	{"list", "清单", "杂项", icoList},
}

func iconByKey(key string) (gfx.Icon, bool) {
	for _, it := range iconLibrary {
		if it.Key == key {
			return it.Icon, true
		}
	}
	return gfx.Icon{}, false
}
