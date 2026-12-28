package vapp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
	mdview "github.com/vivaui/viva/ui/markdown"

	"tbase/internal/doc"
	"tbase/internal/store"
	"tbase/internal/winutil"
)

// appVersion is shown in the settings' about section; keep it in step with
// viva.toml when a release is cut.
const appVersion = "0.17.0"

// appTitle is the window title: the resize helper finds the window by it.
const appTitle = "tbase — 本地知识库"

// Shell colours. applyPalette rewrites them when the theme changes, so the rest
// of the interface keeps reading the same names.
var (
	colSidebar, colLine, colText, colMuted, colSelect ui.Color
	colAccent, colBar, colCanvas, colDanger           ui.Color
	colDocFolder, colDocNote, colDocLink, colDocFile  ui.Color
	colChip, colChipMine                              ui.Color
	colDayMark                                        ui.Color
	colCard                                           ui.Color

	themeLight = ui.LightTheme()
	themeDark  = ui.DarkTheme()
	curTheme   = themeLight
	curDark    bool
)

// applyPalette switches every colour of the shell.
func applyPalette(dark bool) {
	curDark = dark
	if dark {
		curTheme = themeDark
		colSidebar = ui.RGB(0x1B, 0x1C, 0x1F)
		colLine = ui.RGB(0x2E, 0x30, 0x35)
		colText = ui.RGB(0xE6, 0xE6, 0xE8)
		colMuted = ui.RGB(0x97, 0x99, 0x9F)
		colSelect = ui.RGB(0x2A, 0x3A, 0x52)
		colAccent = ui.RGB(0x6F, 0xA8, 0xFF)
		colBar = ui.RGB(0x20, 0x21, 0x25)
		colCanvas = ui.RGB(0x17, 0x18, 0x1B)
		colDanger = ui.RGB(0xF0, 0x6E, 0x5E)
		colDocFolder = ui.RGB(0xE0, 0xB0, 0x53)
		colDocNote = ui.RGB(0x76, 0xA9, 0xF0)
		colDocLink = ui.RGB(0x5C, 0xC2, 0x96)
		colDocFile = ui.RGB(0xA9, 0x8C, 0xE8)
		colChip = ui.RGB(0x2A, 0x2C, 0x31)
		colChipMine = ui.RGB(0x2A, 0x3A, 0x52)
		colDayMark = ui.RGB(0x24, 0x30, 0x45)
		colCard = ui.RGB(0x20, 0x21, 0x25)
		return
	}
	curTheme = themeLight
	colSidebar = ui.RGB(0xF6, 0xF6, 0xF7)
	colLine = ui.RGB(0xE3, 0xE3, 0xE6)
	colText = ui.RGB(0x22, 0x22, 0x24)
	colMuted = ui.RGB(0x86, 0x86, 0x8C)
	colSelect = ui.RGB(0xE4, 0xEE, 0xFC)
	colAccent = ui.RGB(0x2F, 0x6F, 0xD0)
	colBar = ui.RGB(0xFA, 0xFA, 0xFB)
	colCanvas = ui.RGB(0xFF, 0xFF, 0xFF)
	colDanger = ui.RGB(0xC0, 0x39, 0x2B)
	colDocFolder = ui.RGB(0xD3, 0x9A, 0x2B)
	colDocNote = ui.RGB(0x4A, 0x8C, 0xD6)
	colDocLink = ui.RGB(0x35, 0x9E, 0x77)
	colDocFile = ui.RGB(0x8A, 0x6C, 0xC8)
	colChip = ui.RGB(0xEF, 0xF1, 0xF4)
	colChipMine = ui.RGB(0xE4, 0xEE, 0xFC)
	colDayMark = ui.RGB(0xE7, 0xEF, 0xFB)
	colCard = ui.RGB(0xFC, 0xFC, 0xFD)
}

// block is one editable unit of a note.
type block struct {
	text  string
	state mdview.State
}

// App is the whole window: workspace chooser, catalog and document.
type App struct {
	ws  *store.Workspace
	cfg *store.Config

	// startup form
	startPath string
	startPwd  string
	startErr  string
	creating  bool
	newName   string
	newDir    string
	newPwd    string
	newPwd2   string
	encrypt   bool

	// catalog
	sel      string
	expanded map[string]bool

	// note editing
	noteRel string
	title   string
	source  string
	blocks  []*block
	editIdx int
	editBuf string
	seenBuf string
	dirtyAt time.Time

	// dialogs
	newOpen        bool
	newKind        int // 0 note, 1 folder, 2 link, 3 document
	newTitle       string
	newTarget      string
	copyIn         bool
	iconOpen       bool
	tagOpen        bool
	tagVal         string
	searchTag      string
	moveOpen       bool
	moveRel        string
	navOpen        bool
	sideMode       int
	filterTags     []string
	filterDay      time.Time
	filterHits     []store.Hit
	calYear        int
	calMonth       time.Month
	dark           bool
	outlineOpen    bool
	scroll         *ui.ScrollState
	drag           ui.DragState
	dragIDs        map[gfx.Name]string
	tabs           []string
	tabAct         int
	lastClickRel   string
	lastClickAt    time.Time
	renamingRel    string
	lastOpenTarget string
	lastOpenAt     time.Time
	openCount      int
	titleIcon      *gfx.Bitmap
	iconPick       int
	searchOpen     bool
	searchQ        string
	hits           []store.Hit
	renameOpen     bool
	renameVal      string
	newErr         string

	confirmDelete  bool
	pendingDelete  string
	settingsOpen   bool
	settingsTab    int
	iconGroup      string
	wikiChoices    []wikiChoice
	wikiIdx        int
	wikiQuery      string
	wikiQueryStart int
	setOldPwd      string
	setNewPwd      string
	setNewPwd2     string
	settingsErr    string
	grown          bool
	outlineRel     string
	outlineMod     time.Time
	outlineItems   []doc.Entry
	outlineErr     error

	status string

	navSplit ui.SplitterState
}

// Run opens the application window.
func Run(cfg *store.Config) error {
	a := &App{cfg: cfg, expanded: map[string]bool{}, editIdx: -1, copyIn: true, navOpen: true}
	a.navSplit.Pos = 272

	// Command line / automation: TBASE_WORKSPACE and TBASE_PASSWORD open a
	// workspace without the chooser (still verified against the same scrypt
	// verifier as the form).
	if dir := strings.TrimSpace(os.Getenv("TBASE_WORKSPACE")); dir != "" {
		if ws, err := store.Open(dir); err == nil {
			if err := ws.Unlock(os.Getenv("TBASE_PASSWORD")); err == nil {
				a.attach(ws)
				// TBASE_OPEN names a node to show at start, for screenshots.
				if rel := strings.TrimSpace(os.Getenv("TBASE_OPEN")); rel != "" {
					a.selectNode(rel)
				}
			} else {
				a.startPath = dir
				a.startErr = err.Error()
			}
		} else {
			a.startPath = dir
		}
	}

	if a.ws == nil && strings.TrimSpace(a.startPath) == "" {
		a.startPath = a.cfg.Last
		if a.startPath == "" && len(a.cfg.Recent) > 0 {
			a.startPath = a.cfg.Recent[0]
		}
	}

	a.titleIcon = loadAppIcon()
	dark := winutil.SystemDark()
	applyPalette(dark)
	a.dark = dark
	return desktop.Run(app.Config{
		Title: "tbase — 本地知识库",
		// the start page only needs a small window; attach() grows it
		Width:     560,
		Height:    494,
		MinWidth:  520,
		MinHeight: 420,
		// The page draws its own strip on top, so the app icon sits at the very
		// top of the window and the buttons keep their place on the right.
		WindowMode: app.WindowCustomTitlebar,
		// taskbar and Alt+Tab follow the same picture as the title bar
		Icon: windowIcon(),
		// Never lose a block that was still being edited.
		OnCloseRequest: func(allow func()) {
			a.commitEdit()
			allow()
		},
	}, ui.PageConfig{Theme: &curTheme, View: a.page})
}

func (a *App) page() {
	if a.ws == nil {
		ui.Column().Fill().Background(colCard).Children(func() { a.startPage() })
		return
	}
	a.shortcuts()
	// the start page opens small; the first workspace view asks for the
	// full window once the window itself exists
	if !a.grown {
		a.grown = true
		go func() {
			for i := 0; i < 100; i++ {
				if err := winutil.ResizeAppWindow(appTitle, 1240, 800); err == nil {
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
		}()
	}
	ui.Column().Fill().Background(colCanvas).Children(func() { a.mainPage() })
	a.dialogs()
}

// ---------- startup ----------

func (a *App) startPage() {
	leading, trailing := ui.TitlebarInsets()
	ui.Column().Fill().Children(func() {
		// one box: icon and the window's own buttons in the top row
		ui.Row().FillWidth().Height(44).PadLeft(leading + 16).PadRight(trailing + 8).
			Items(ui.Center).Gap(8).MovesWindow().Children(func() {
			if a.titleIcon != nil {
				ui.Image(*a.titleIcon).Width(20).Height(20)
			} else {
				ui.Icon(icoBook).Width(20).Height(20).Color(colAccent)
			}
			ui.Spacer().FillWidth()
		})
		ui.Column().FillWidth().FillHeight().PadSides(22, 4, 22, 16).Gap(12).Children(func() {
			ui.Text("本地 Markdown 知识库 · 纯原生渲染 · 不依赖浏览器").FontSize(12).Color(colMuted)
			if a.creating {
				a.createForm()
			} else {
				a.openForm()
			}
		})
	})
}

func (a *App) openForm() {
	submitted := false
	ui.Text("存储目录").FontSize(12).Color(colMuted)
	ui.Row().FillWidth().Gap(8).Children(func() {
		field := ui.TextField(&a.startPath, "存储目录", `D:\notes\我的知识库`).FillWidth()
		submitted = submitted || field.Submitted()
		if ui.Button("浏览…").Clicked() {
			if p := winutil.PickFolder("选择知识库目录"); p != "" {
				a.startPath = p
			}
		}
	})
	ui.Text("密码").FontSize(12).Color(colMuted)
	pw := ui.TextField(&a.startPwd, "密码", "知识库密码").FillWidth().Secure()
	submitted = submitted || pw.Submitted()
	if submitted {
		a.openWorkspace()
	}
	if a.startErr != "" {
		ui.Text(a.startErr).FontSize(12).Color(colDanger)
	}
	ui.Row().FillWidth().Gap(8).Children(func() {
		if ui.Button("打开").Clicked() {
			a.openWorkspace()
		}
		if ui.Button("新建知识库").Clicked() {
			a.creating = true
			a.startErr = ""
		}
	})
	recent := a.cfg.Recent
	if len(recent) > 5 {
		recent = recent[:5]
	}
	if len(recent) > 0 {
		ui.Divider()
		ui.Text("最近打开").FontSize(12).Color(colMuted)
		for _, r := range recent {
			path := r
			if ui.Text(r).FontSize(12).Color(colAccent).Hit(ui.ID(), r).Clicked() {
				a.startPath = path
			}
		}
	}
}

func (a *App) createForm() {
	created := false
	ui.Text("名称").FontSize(12).Color(colMuted)
	nameField := ui.TextField(&a.newName, "名称", "给知识库起个名字").FillWidth()
	created = created || nameField.Submitted()
	ui.Text("存储目录（需为空目录）").FontSize(12).Color(colMuted)
	ui.Row().FillWidth().Gap(8).Children(func() {
		dirField := ui.TextField(&a.newDir, "存储目录", `D:\notes\我的知识库`).FillWidth()
		created = created || dirField.Submitted()
		if ui.Button("浏览…").Clicked() {
			if p := winutil.PickFolder("选择存储目录"); p != "" {
				a.newDir = p
				if strings.TrimSpace(a.newName) == "" {
					a.newName = filepath.Base(p)
				}
			}
		}
	})
	ui.Text("密码").FontSize(12).Color(colMuted)
	pw1 := ui.TextField(&a.newPwd, "密码", "用于解锁知识库").FillWidth().Secure()
	pw2 := ui.TextField(&a.newPwd2, "确认密码", "再输入一次").FillWidth().Secure()
	created = created || pw1.Submitted() || pw2.Submitted()
	ui.Checkbox(&a.encrypt, "加密存储（笔记与链接以密文落盘，忘记密码不可恢复）")
	if a.startErr != "" {
		ui.Text(a.startErr).FontSize(12).Color(colDanger)
	}
	if created {
		a.createWorkspace()
	}
	ui.Row().FillWidth().Gap(8).Children(func() {
		if ui.Button("创建").Clicked() {
			a.createWorkspace()
		}
		if ui.Button("返回").Clicked() {
			a.creating = false
			a.startErr = ""
		}
	})
}

func (a *App) openWorkspace() {
	path := strings.TrimSpace(a.startPath)
	pwd := a.startPwd
	if path == "" {
		a.startErr = "请填写知识库目录"
		return
	}
	ws, err := store.Open(path)
	if err != nil {
		a.startErr = "这里不是 tbase 知识库，可以点「新建知识库」在此创建"
		return
	}
	if err := ws.Unlock(pwd); err != nil {
		a.startErr = err.Error()
		return
	}
	a.attach(ws)
}

func (a *App) createWorkspace() {
	if a.newPwd == "" || a.newPwd != a.newPwd2 {
		a.startErr = "两次输入的密码不一致"
		return
	}
	name := strings.TrimSpace(a.newName)
	if name == "" {
		a.startErr = "请填写知识库名称"
		return
	}
	if strings.TrimSpace(a.newDir) == "" {
		a.startErr = "请选择存储目录"
		return
	}
	ws, err := store.Create(strings.TrimSpace(a.newDir), name, a.newPwd, a.encrypt)
	if err != nil {
		a.startErr = err.Error()
		return
	}
	a.attach(ws)
}

func (a *App) attach(ws *store.Workspace) {
	a.ws = ws
	a.cfg.Remember(ws.Root)
	a.startErr = ""
	a.expanded[""] = true
	a.selectFirst()
}

// shortcuts wires the keyboard: Ctrl+S saves, Esc drops the block being
// edited, Ctrl+Enter commits it, Ctrl+F searches.
func (a *App) shortcuts() {
	if !a.selIsNote() {
		if ui.Shortcut(ui.Primary, "f") {
			a.openSearch()
		}
		return
	}
	if a.editIdx >= 0 {
		if ui.Shortcut(0, "escape") {
			a.cancelEdit()
		}
		if ui.Shortcut(ui.Primary, "enter") {
			a.commitEdit()
		}
	}
	if ui.Shortcut(ui.Primary, "s") {
		a.commitEdit()
		a.persist()
	}
	if ui.Shortcut(ui.Primary, "f") {
		a.openSearch()
	}
}

func (a *App) cancelEdit() {
	a.editIdx = -1
	a.editBuf = ""
	a.seenBuf = ""
}

// tagChips draws the automatic and user tags of a node; a chip filters search.
// tagChips draws the node's tags. editable adds the × on user tags and the
// ＋标签 button; documents and links show a read-only row.
func (a *App) tagChips(rel string, editable bool) {
	tags := a.ws.TagsOf(rel)
	if len(tags) == 0 {
		return
	}
	ui.Row().Gap(6).PadLeft(24).Items(ui.Center).Children(func() {
		for _, t := range tags {
			tag := t
			bg := colChip
			if !tag.Auto {
				bg = colChipMine
			}
			chip := ui.Row().Items(ui.Center).Height(22).Gap(4).PadSides(3, 9, 3, 9).Radius(11).
				Background(bg).HitWith(ui.ID(), tag.Label, gfx.HitOptions{Cursor: gfx.PointerCursorHand})
			chip.Children(func() {
				ui.Text(tag.Label).FontSize(11).Color(colMuted)
				if tag.Auto || !editable {
					return
				}
				// a user tag carries its own × inside the pill
				del := ui.Row().Width(14).Height(14).Items(ui.Center).Justify(ui.Center).
					Radius(7).Hit(ui.ID(), "移除标签 "+tag.Label)
				del.Children(func() {
					ui.Icon(icoClose).Width(8).Height(8).Color(colMuted)
				})
				if del.Clicked() {
					a.removeTag(rel, tag.Label)
				}
			})
			if chip.Clicked() && tag.Auto {
				a.openSearchTag(tag.Label)
			}
		}
		add := ui.Row().Items(ui.Center).Height(22).PadSides(3, 9, 3, 9).Radius(11).
			Border(1, colLine).Hit(ui.ID(), "添加标签")
		add.Children(func() {
			ui.Icon(icoPlus).Width(9).Height(9).Color(colMuted)
			ui.Text("标签").FontSize(11).Color(colMuted)
		})
		if add.Clicked() {
			a.openTagEditor()
		}
	})
}

func (a *App) openTagEditor() {
	if a.sel == "" {
		return
	}
	a.tagVal = strings.Join(a.ws.UserTags(a.sel), ", ")
	a.tagOpen = true
}

func (a *App) openSearchTag(tag string) {
	a.searchTag = tag
	a.searchQ = ""
	a.searchOpen = true
	a.hits = a.ws.SearchTagged("", tag, 300)
}

// ---------- main shell ----------

func (a *App) mainPage() {
	ui.Column().Fill().Children(func() {
		a.titleBar()
		a.actionBar()
		ui.Column().FillHeight().WidthPercent(100).Height(1).Background(colLine)
		ui.Row().Fill().Children(func() {
			a.leftRail()
			if a.navOpen {
				a.navPanel()
				ui.Splitter(&a.navSplit)
			}
			a.content()
			if a.outlineOpen {
				ui.Column().FillHeight().Width(1).Background(colLine)
				a.outlinePanel()
			}
			a.rightRail()
		})
		ui.Column().FillWidth().Height(1).Background(colLine)
		a.statusBar()
	})
}

func (a *App) titleBar() {
	leading, trailing := ui.TitlebarInsets()
	ui.Row().FillWidth().Height(44).PadLeft(leading + 12).PadRight(trailing + 10).
		Items(ui.Center).Gap(8).Background(colBar).MovesWindow().Children(func() {
		if a.titleIcon != nil {
			ui.Image(*a.titleIcon).Width(18).Height(18)
		} else {
			ui.Icon(icoBook).Width(18).Height(18).Color(colAccent)
		}
		ui.Text("tbase").FontSize(14).Bold().Color(colText)
		if a.ws != nil {
			ui.Text(a.ws.Meta.Name).FontSize(11).Color(colMuted)
		}
		ui.Spacer().FillWidth()
		// the window buttons live at the far right of this strip too
	})
}

// actionBar holds the global actions, under the title strip.
func (a *App) actionBar() {
	ui.Row().FillWidth().Height(42).PadX(12).Items(ui.Center).Gap(8).Background(colBar).
		Children(func() {
			ui.Spacer().FillWidth()
			a.iconButton(icoGear, "知识库设置", func() {
				a.settingsOpen = true
				a.settingsTab = 0
				a.setOldPwd, a.setNewPwd, a.setNewPwd2 = "", "", ""
				a.settingsErr = ""
			})
			a.iconButton(icoSearch, "搜索", func() { a.openSearch() })
			a.iconButton(icoTheme(a.dark), "切换主题", func() {
				a.dark = !a.dark
				applyPalette(a.dark)
			})
		})
}

func (a *App) treeRows(n *store.Node, depth int) {
	for _, c := range n.Children {
		node := c
		// rows carry keys so a click follows its node when the tree changes
		ui.Key(node.Rel)
		isFolder := node.Kind == store.KindFolder
		expanded := a.expanded[node.Rel]

		id := ui.ID()
		if a.dragIDs != nil {
			a.dragIDs[id.Name()] = node.Rel
		}

		row := ui.Row().FillWidth().Height(28).Radius(6).Gap(5).Items(ui.Center).
			PadLeft(float32(6+depth*14)).PadRight(6).
			Hit(id, node.Name)
		if a.sel == node.Rel {
			row = row.Background(colSelect)
		}
		if a.drag.Dragging() && a.drag.Target() == id {
			row = row.Border(1, colAccent)
		}
		row.Children(func() {
			if isFolder {
				chev := icoChevron
				if expanded {
					chev = icoChevronDown
				}
				ui.Icon(chev).Width(12).Height(12)
			} else {
				ui.Container().Width(12).Height(12)
			}
			nodeIcon := ui.Row().Width(17).Height(17).Items(ui.Center).Justify(ui.Center).
				Hit(ui.ID(), "图标")
			nodeIcon.Children(func() {
				ui.Icon(iconFor(node)).Width(15).Height(15).Color(iconColor(node))
			})
			if nodeIcon.Clicked() {
				a.sel = node.Rel
				a.iconOpen = true
			}
			if a.renamingRel == node.Rel {
				field := ui.TextField(&a.renameVal, "名称", "").FillWidth().MinWidth(110)
				a.rowAction(icoCheck, "确定重命名", func() { a.commitInlineRename(node.Rel) })
				// Enter commits, like the ✓ button
				if field.Submitted() {
					a.commitInlineRename(node.Rel)
				}
				return
			}
			a.clipText(node.Name, 13, false, colText)
			// The row stays clean until it is selected; then the two actions
			// appear at its right edge.
			if a.sel == node.Rel {
				if isFolder {
					a.rowAction(icoPlus, "新建", func() {
						a.sel = node.Rel
						a.openNew(0)
					})
				}
				a.rowAction(icoTrash, "删除", func() {
					a.sel = node.Rel
					a.deleteCurrent()
				})
			}
		})
		row.DragSource(&a.drag).DropTarget(&a.drag, a.canDrop, a.doDrop)

		ui.ContextMenu(row, func(menu *ui.MenuItems) { a.nodeMenu(menu, node) })
		if row.Clicked() {
			// Viva's own double-click never arrives on a drag source, so the
			// second press on the same row within half a second renames.
			if a.lastClickRel == node.Rel && time.Since(a.lastClickAt) < 500*time.Millisecond {
				a.lastClickRel = ""
				a.sel = node.Rel
				a.renameVal = node.Name
				a.renamingRel = node.Rel
			} else {
				a.lastClickRel = node.Rel
				a.lastClickAt = time.Now()
				if a.renamingRel != "" && a.renamingRel != node.Rel {
					a.renamingRel = ""
				}
				a.sel = node.Rel
				if isFolder {
					a.expanded[node.Rel] = !expanded
				} else {
					a.selectNode(node.Rel)
				}
			}
		}
		if isFolder && expanded {
			a.treeRows(node, depth+1)
		}
	}
}

func (a *App) statusBar() {
	ui.Row().FillWidth().Height(26).PadX(12).Items(ui.Center).Gap(12).Background(colBar).Children(func() {
		folders, notes, links, docs := a.ws.Counts()
		ui.Text(fmt.Sprintf("%d 个目录 · %d 篇笔记 · %d 个链接 · %d 个文档", folders, notes, links, docs)).
			FontSize(11).Color(colMuted)
		ui.Spacer().FillWidth()
		if s := a.filterSummary(); s != "" {
			ui.Text(s).FontSize(11).Color(colAccent)
		}
		if a.status != "" {
			ui.Text(a.status).FontSize(11).Color(colMuted)
		}
		ui.Text(a.ws.Root).FontSize(11).Color(colMuted)
	})
}

// ---------- content ----------

func (a *App) content() {
	if a.filterActive() {
		ui.Column().Fill().Background(colCanvas).Children(func() {
			if len(a.tabs) > 0 {
				a.tabBar()
			}
			a.filterView()
		})
		return
	}
	content := ui.Column().Fill().Background(colCanvas).Hit(ui.ID(), "内容区")
	if content.Clicked() {
		a.renamingRel = ""
		// clicking the blank space around the blocks finishes the edit
		a.commitEdit()
	}
	content.Children(func() {
		if len(a.tabs) > 0 {
			a.tabBar()
		}
		node := a.ws.Find(a.sel)
		if node == nil {
			ui.Column().Fill().Items(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text("选择左侧的笔记开始阅读").FontSize(13).Color(colMuted)
			})
			return
		}
		switch node.Kind {
		case store.KindNote:
			a.noteView(node)
		case store.KindLink:
			a.linkView(node)
		case store.KindDoc:
			a.docView(node)
		default:
			a.folderView(node)
		}
	})
}

func (a *App) noteView(node *store.Node) {
	a.noteBody(node)
}

func (a *App) noteBody(node *store.Node) {
	ui.Column().Fill().Children(func() {
		a.docHeader(node, true)
		sb := ui.Scroll()
		a.scroll = sb.ScrollState()
		sb.Fill().Children(func() {
			ui.Row().FillWidth().Justify(ui.Center).Children(func() {
				ui.Column().FillWidth().MaxWidthPercent(88).PadSides(24, 24, 24, 24).Gap(4).Children(func() {
					if len(a.blocks) == 0 {
						start := ui.Row().FillWidth().Height(34).PadX(10).Radius(6).
							HitWith(ui.ID(), "开始写", gfx.HitOptions{Cursor: gfx.PointerCursorHand})
						start.Children(func() {
							ui.Text("点这里开始写…").FontSize(14).Color(colMuted)
						})
						if start.Clicked() {
							a.blocks = []*block{{}}
							a.beginEdit(0)
						}
					}
					for i := range a.blocks {
						a.blockView(i)
					}
					a.linkSection(node)
					ui.Spacer().Height(120)
				})
			})
		})
	})
}

func (a *App) blockView(i int) {
	if i == a.editIdx {
		// One line is edited in a field, which can take Enter, Tab and
		// Backspace; lists, code and tables keep the text area and its keys.
		if !strings.Contains(a.editBuf, "\n") && !strings.Contains(a.blocks[i].text, "\n") {
			field := ui.TextField(&a.editBuf, "编辑块", "空段落").FillWidth().AutoFocus()
			field = field.OnKey(func(e gfx.KeyEvent) gfx.EventResult {
				return a.editKey(i, e)
			})
			if field.Submitted() {
				a.newBlockAfter(i)
			}
		} else {
			ui.TextArea(&a.editBuf, "编辑块", "空段落").FillWidth().AutoGrow(24).AutoFocus()
		}
		if a.editBuf != a.seenBuf {
			a.seenBuf = a.editBuf
		}
		// live rendered preview, right under the source and with no extra card
		preview := &a.blocks[i].state
		preview.Source = a.wikiToChips(a.editBuf)
		preview.Style = mdview.Style{Size: 15, LineHeight: 26}
		ui.Column().FillWidth().Children(func() {
			mdview.View("实时预览", preview).FillWidth().Height(previewHeight(a.editBuf))
		})
		a.linkPicker(a.title)
		return
	}
	b := a.blocks[i]
	if hasWikiLink(b.text) {
		a.linkBlockView(i)
		return
	}
	md := &b.state
	md.Source = a.wikiToChips(b.text)
	md.Style = mdview.Style{Size: 15, LineHeight: 26}
	view := mdview.View("笔记段落", md).FillWidth().Height(previewHeight(b.text))
	if view.Clicked() {
		a.renamingRel = ""
		a.beginEdit(i)
	}
}

// linkBlockView renders a block that carries [[links]] as text runs and pills,
// the same look the 链接到 row uses, because the markdown renderer cannot draw
// a chip and its links crash the process when clicked.
func (a *App) linkBlockView(i int) {
	b := a.blocks[i]
	counts := a.ws.TitleCounts()
	ui.Flow().FillWidth().Gap(4).Items(ui.Center).Children(func() {
		for _, seg := range splitWikiSegments(b.text) {
			piece := seg
			if !piece.Link {
				for _, line := range strings.Split(piece.Text, "\n") {
					if strings.TrimSpace(line) == "" {
						continue
					}
					ui.Text(line).FontSize(15).LineHeight(26).Color(colText)
				}
				continue
			}
			rel := a.ws.ResolveLink(a.noteRel, piece.Text)
			label := piece.Label
			if rel != "" && counts[strings.ToLower(relBaseName(rel))] > 1 {
				if dir := store.ParentRel(rel); dir != "" {
					label += " · " + dir
				}
			}
			if rel == "" {
				chip := ui.Row().Items(ui.Center).Height(22).PadSides(3, 9, 3, 9).Radius(11).
					Border(1, colDanger).
					HitWith(ui.ID(), "缺失 "+label, gfx.HitOptions{Cursor: gfx.PointerCursorHand})
				chip.Children(func() { ui.Text("✗ " + label).FontSize(12).Color(colDanger) })
				if chip.Clicked() {
					a.openSearchTag(piece.Label)
				}
				continue
			}
			chip := ui.Row().Items(ui.Center).Height(22).PadSides(3, 9, 3, 9).Radius(11).
				Background(colSelect).HitWith(ui.ID(), label, gfx.HitOptions{Cursor: gfx.PointerCursorHand})
			chip.Children(func() { ui.Text(label).FontSize(12).Color(colAccent) })
			if chip.Clicked() {
				a.sel = rel
				a.selectNode(rel)
			}
		}
		// still needs a way into the source: a small edit affordance
		edit := ui.Row().Width(20).Height(20).Items(ui.Center).Justify(ui.Center).
			HitWith(ui.ID(), "编辑此段", gfx.HitOptions{Cursor: gfx.PointerCursorHand}).Tooltip("编辑此段")
		edit.Children(func() { ui.Icon(icoEdit).Width(12).Height(12).Color(colMuted) })
		if edit.Clicked() {
			a.beginEdit(i)
		}
	})
}

// relBaseName is the file name of a relative path, extension included.
func relBaseName(rel string) string {
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		return rel[i+1:]
	}
	return rel
}

func previewHeight(src string) float32 {
	lines := strings.Count(src, "\n") + 1
	h := float32(lines)*26 + 12
	if h < 34 {
		h = 34
	}
	return h
}

func (a *App) linkView(node *store.Node) {
	l, err := a.ws.ReadLink(node.Rel)
	if err != nil {
		ui.Text("读取链接失败: " + err.Error()).Color(colDanger)
		return
	}
	ui.Column().Fill().Children(func() {
		a.docHeader(node, false)
		ui.Column().FillWidth().PadSides(24, 18, 24, 24).Children(func() {
			// the address itself is the action: underlined, opens the system handler
			a.linkLine(l.Target, l.Target)
		})
	})
}

// linkLine draws an underlined address that opens it when clicked.
func (a *App) linkLine(label, target string) {
	row := ui.Row().Items(ui.Center).Gap(6).
		HitWith(ui.ID(), "打开 "+target, gfx.HitOptions{Cursor: gfx.PointerCursorHand})
	row.Children(func() {
		ui.Text(label).FontSize(13).Link()
	})
	if row.Clicked() {
		a.openExternal(target)
	}
}

func (a *App) docView(node *store.Node) {
	d, err := a.ws.ReadDoc(node.Rel)
	if err != nil {
		ui.Text("读取文档失败: " + err.Error()).Color(colDanger)
		return
	}
	abs := a.ws.DocPath(d)
	copied := d.Kind == "copied"
	ui.Column().Fill().Children(func() {
		a.docHeader(node, false)
		ui.Column().FillWidth().PadSides(24, 14, 24, 24).Gap(10).Children(func() {
			if copied && isImageName(d.Name) {
				if bmp, ok := loadImageFile(abs); ok {
					maxW := float32(760)
					w, h := float32(bmp.Width), float32(bmp.Height)
					if w > maxW {
						h = h * maxW / w
						w = maxW
					}
					ui.Row().FillWidth().Justify(ui.Center).Children(func() {
						ui.Image(bmp).Width(w).Height(h).Radius(4)
					})
					return
				}
			}
			// The document itself is read in its own program; tbase keeps
			// the address and a table of contents.
			a.linkLine(abs, abs)
			switch {
			case isPDF(d.Name):
				ui.Text("PDF 由系统阅读器打开；正文文字已抽取，参与全文检索。").
					FontSize(12).Color(colMuted)
				return
			case d.Kind == "external":
				ui.Text("外部文件：改动用原程序保存，tbase 只记录路径与目录。").
					FontSize(12).Color(colMuted)
			}
			a.docOutline(abs, d.Name)
		})
	})
}

func isPDF(name string) bool { return strings.EqualFold(filepath.Ext(name), ".pdf") }

// isImageName reports whether a payload is a picture tbase can show itself.
func isImageName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".bmp":
		return true
	}
	return false
}

// ---------- actions ----------

const iconPrefix = "vi:"

func iconFor(n *store.Node) gfx.Icon {
	if strings.HasPrefix(n.Icon, iconPrefix) {
		if ic, ok := iconByKey(strings.TrimPrefix(n.Icon, iconPrefix)); ok {
			return ic
		}
	}
	switch n.Kind {
	case store.KindFolder:
		return icoFolder
	case store.KindLink:
		return icoLink
	case store.KindDoc:
		switch n.DocKind {
		case "png", "jpg", "jpeg", "gif", "webp", "bmp":
			return icoImage
		}
		return icoDoc
	default:
		return icoNote
	}
}

func iconColor(n *store.Node) ui.Color {
	switch n.Kind {
	case store.KindFolder:
		return colDocFolder
	case store.KindLink:
		return colDocLink
	case store.KindDoc:
		return colDocFile
	default:
		return colDocNote
	}
}

func (a *App) selectFirst() {
	var found *store.Node
	var walk func(n *store.Node)
	walk = func(n *store.Node) {
		for _, c := range n.Children {
			if found != nil {
				return
			}
			if c.Kind == store.KindNote {
				found = c
				return
			}
			walk(c)
		}
	}
	if a.ws.Tree != nil {
		walk(a.ws.Tree)
	}
	if found != nil {
		a.selectNode(found.Rel)
	}
}

func (a *App) selectNode(rel string) {
	if a.editIdx >= 0 {
		a.commitEdit()
	}
	node := a.ws.Find(rel)
	if node == nil {
		return
	}
	a.sel = rel
	switch node.Kind {
	case store.KindNote, store.KindLink, store.KindDoc:
		a.openTab(rel)
	}
	switch node.Kind {
	case store.KindNote:
		text, err := a.ws.ReadNote(rel)
		if err != nil {
			a.status = "读取失败: " + err.Error()
			return
		}
		a.noteRel = rel
		a.title = node.Name
		a.source = text
		a.blocks = splitBlocks(text)
		// (no pointer handler: Viva crashes on rendered link clicks)
		a.editIdx = -1
		a.status = ""
		// a fresh note has nothing to click on: open its first block
		if strings.TrimSpace(text) == "" {
			if len(a.blocks) == 0 {
				a.blocks = []*block{{}}
			}
			a.beginEdit(0)
		}
	}
}

func splitBlocks(src string) []*block {
	var out []*block
	var cur []string
	flush := func() {
		if len(cur) == 0 {
			return
		}
		out = append(out, &block{text: strings.Join(cur, "\n")})
		cur = nil
	}
	for _, line := range strings.Split(src, "\n") {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			flush()
			cur = append(cur, line)
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return out
}

func (a *App) beginEdit(i int) {
	if i < 0 || i >= len(a.blocks) {
		return
	}
	if a.editIdx >= 0 && a.editIdx != i {
		a.commitEdit()
	}
	a.editIdx = i
	a.editBuf = a.blocks[i].text
	a.seenBuf = a.editBuf
}

// newBlockAfter commits the block being edited and starts a fresh one below it.
func (a *App) newBlockAfter(i int) {
	a.commitEdit()
	a.blocks = append(a.blocks, nil)
	copy(a.blocks[i+2:], a.blocks[i+1:])
	a.blocks[i+1] = &block{}
	a.beginEdit(i + 1)
	a.persist()
}

// editKey gives the block editor Typora-like keys: Enter ends a one-line block
// and starts the next one, Backspace on an empty block removes it, and Tab
// indents. Multi-line blocks (lists, code, tables) keep Enter for new lines.
func (a *App) editKey(i int, e gfx.KeyEvent) gfx.EventResult {
	if e.Release {
		return gfx.EventResult{}
	}
	shift := e.Modifiers&gfx.ModifierShift != 0
	ctrlAlt := e.Modifiers&(gfx.ModifierControl|gfx.ModifierAlt) != 0
	if shift || ctrlAlt {
		return gfx.EventResult{}
	}
	if len(a.wikiChoices) > 0 {
		switch e.Key {
		case gfx.KeyTab, gfx.KeyEnter:
			if a.applyWikiChoice() {
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		case gfx.KeyDown:
			a.wikiIdx = (a.wikiIdx + 1) % len(a.wikiChoices)
			return gfx.EventResult{Handled: true, Repaint: true}
		case gfx.KeyUp:
			a.wikiIdx = (a.wikiIdx + len(a.wikiChoices) - 1) % len(a.wikiChoices)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	switch e.Key {
	case gfx.KeyBackspace:
		if a.editBuf != "" || len(a.blocks) <= 1 {
			return gfx.EventResult{}
		}
		copy(a.blocks[i:], a.blocks[i+1:])
		a.blocks = a.blocks[:len(a.blocks)-1]
		a.persist()
		j := i - 1
		if j < 0 {
			j = 0
		}
		a.beginEdit(j)
		return gfx.EventResult{Handled: true, Repaint: true}
	case gfx.KeyTab:
		lines := strings.Split(a.editBuf, "\n")
		for k, line := range lines {
			if shift {
				lines[k] = unindentLine(line)
			} else if strings.TrimSpace(line) != "" || len(lines) == 1 {
				lines[k] = "  " + line
			}
		}
		a.editBuf = strings.Join(lines, "\n")
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	return gfx.EventResult{}
}

func (a *App) commitEdit() {
	if a.editIdx < 0 || a.editIdx >= len(a.blocks) {
		a.editIdx = -1
		return
	}
	a.blocks[a.editIdx].text = a.editBuf
	a.editIdx = -1
	a.persist()
}

func (a *App) save() {
	if a.noteRel == "" {
		return
	}
	a.persist()
}

func (a *App) persist() {
	if a.noteRel == "" {
		return
	}
	var parts []string
	for _, b := range a.blocks {
		parts = append(parts, b.text)
	}
	text := strings.Join(parts, "\n\n")
	if text == a.source {
		return
	}
	if err := a.ws.WriteNote(a.noteRel, text); err != nil {
		a.status = "保存失败: " + err.Error()
		return
	}
	a.source = text
	a.status = "已保存 " + time.Now().Format("15:04:05")
}

func (a *App) openNew(kind int) {
	a.newKind = kind
	a.newOpen = true
	a.newTitle = ""
	a.newTarget = ""
	a.newErr = ""
}

func (a *App) deleteCurrent() {
	node := a.ws.Find(a.sel)
	if node == nil {
		return
	}
	a.pendingDelete = node.Rel
	a.confirmDelete = true
}

func (a *App) parentRel() string {
	node := a.ws.Find(a.sel)
	if node == nil {
		return ""
	}
	if node.Kind == store.KindFolder {
		return node.Rel
	}
	return store.ParentRel(node.Rel)
}

func (a *App) openRename() {
	node := a.ws.Find(a.sel)
	if node == nil {
		return
	}
	a.renameVal = node.Name
	a.renameOpen = true
}

func (a *App) openSearch() {
	a.searchOpen = true
	a.searchQ = ""
	a.hits = nil
}

func themeIcon(dark bool) string {
	if dark {
		return "☀"
	}
	return "☾"
}

// pdfCard is what a PDF node shows: the system's own reader opens it, while the
// extracted text keeps the document searchable.
func (a *App) pdfCard(abs string) {
	ui.Column().FillWidth().Pad(18).Gap(10).Radius(10).Background(colBar).
		Border(1, colLine).Children(func() {
		ui.Text("PDF 文档").FontSize(14).Bold().Color(colText)
		ui.Text("用系统自带的阅读器打开；正文文字会被抽取，参与全文检索。").
			FontSize(12).Color(colMuted)
		ui.Row().Gap(8).Children(func() {
			if ui.Button("用系统程序打开").Clicked() {
				if err := winutil.ShellOpen(abs); err != nil {
					a.status = "无法打开 PDF"
				}
			}
		})
	})
}

// rowAction is one of the small icon buttons at the end of a catalog row.
func (a *App) rowAction(icon gfx.Icon, name string, onClick func()) {
	btn := ui.Row().Width(22).Height(22).Items(ui.Center).Justify(ui.Center).
		HitWith(ui.ID(), name, gfx.HitOptions{Cursor: gfx.PointerCursorHand, Hint: name}).
		Tooltip(name)
	btn.Children(func() {
		ui.Icon(icon).Width(13).Height(13).Color(colMuted)
	})
	if btn.Clicked() {
		onClick()
	}
}

// commitInlineRename applies a rename typed straight into the catalog row.
func (a *App) commitInlineRename(rel string) {
	name := strings.TrimSpace(a.renameVal)
	a.renamingRel = ""
	if name == "" || name == baseOf(rel) {
		return
	}
	moved, err := a.ws.Rename(rel, name)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.rekeyTab(rel, moved)
	a.sel = moved
}

// removeTag drops one tag from a node, from the editor's tag row.
func (a *App) removeTag(rel, tag string) {
	left := []string{}
	for _, t := range a.ws.UserTags(rel) {
		if t != tag {
			left = append(left, t)
		}
	}
	if err := a.ws.SetTags(rel, strings.Join(left, ",")); err != nil {
		a.status = err.Error()
		return
	}
	a.status = "已移除标签 " + tag
}

// openTab shows a document, adding a tab for it the first time.
func (a *App) openTab(rel string) {
	for i, t := range a.tabs {
		if t == rel {
			a.tabAct = i
			a.sel = rel
			return
		}
	}
	a.tabs = append(a.tabs, rel)
	a.tabAct = len(a.tabs) - 1
	a.sel = rel
}

// closeTab drops one tab and picks its neighbour.
func (a *App) closeTab(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	a.tabs = append(a.tabs[:i], a.tabs[i+1:]...)
	if len(a.tabs) == 0 {
		a.tabAct = 0
		a.sel = ""
		a.noteRel = ""
		a.title = ""
		a.blocks = nil
		return
	}
	if a.tabAct >= len(a.tabs) {
		a.tabAct = len(a.tabs) - 1
	}
	if i < a.tabAct {
		a.tabAct--
	}
	a.selectNode(a.tabs[a.tabAct])
}

// forgetTab removes a tab for a node that no longer exists.
func (a *App) forgetTab(rel string) {
	for i, t := range a.tabs {
		if t == rel {
			a.closeTab(i)
			return
		}
	}
}

// tabBar is the row of open documents above the editor.
func (a *App) tabBar() {
	ui.Row().FillWidth().Height(34).PadX(6).Items(ui.Center).Gap(2).
		Background(colBar).Children(func() {
		if len(a.tabs) > 1 {
			a.tabStripAction(icoCloseAll, "关闭其他标签", func() { a.closeOtherTabs() })
			ui.Column().Width(1).Height(18).Background(colLine).MarginX(4)
		}
		for i, rel := range a.tabs {
			idx := i
			tabRel := rel
			node := a.ws.Find(tabRel)
			name := tabRel
			var icon gfx.Icon
			var ink ui.Color
			if node != nil {
				name = node.Name
				icon = iconFor(node)
				ink = iconColor(node)
			}
			active := a.sel == tabRel
			tab := ui.Row().Items(ui.Center).Height(28).Gap(5).PadSides(2, 4, 2, 9).Radius(6).
				Hit(ui.ID(), name)
			if active {
				tab = tab.Background(colCanvas).Border(1, colLine)
			}
			tab.Children(func() {
				ui.Icon(icon).Width(13).Height(13).Color(ink)
				labelInk := colMuted
				if active {
					labelInk = colText
				}
				ui.Text(name).FontSize(12).Color(labelInk).MaxWidth(150).Clip()
				close := ui.Row().Width(16).Height(16).Items(ui.Center).Justify(ui.Center).
					Hit(ui.ID(), "关闭 "+name)
				close.Children(func() {
					ui.Icon(icoClose).Width(9).Height(9).Color(colMuted)
				})
				if close.Clicked() {
					a.closeTab(idx)
				}
			})
			if tab.Clicked() {
				a.renamingRel = ""
				a.tabAct = idx
				a.selectNode(tabRel)
			}
		}
		spacer := ui.Row().FillWidth().Height(1).Hit(ui.ID(), "")
		_ = spacer
	})
}

// rekeyTab keeps an open tab on a node that was renamed or moved.
func (a *App) rekeyTab(oldRel, newRel string) {
	for i, t := range a.tabs {
		if t == oldRel {
			a.tabs[i] = newRel
		}
	}
	if a.sel == oldRel {
		a.sel = newRel
	}
	if a.noteRel == oldRel {
		a.noteRel = newRel
	}
}

// iconButton is a borderless icon-only action of the top bar.
func (a *App) iconButton(icon gfx.Icon, name string, onClick func()) {
	btn := ui.Row().Width(32).Height(30).Items(ui.Center).Justify(ui.Center).
		Radius(6).HitWith(ui.ID(), name, gfx.HitOptions{Cursor: gfx.PointerCursorHand, Hint: name}).
		Tooltip(name)
	btn.Children(func() {
		ui.Icon(icon).Width(17).Height(17).Color(colText)
	})
	if btn.Clicked() {
		onClick()
	}
}

// icoTheme is the light/dark switch drawn as an icon.
func icoTheme(dark bool) gfx.Icon {
	if dark {
		return icoSun
	}
	return icoMoon
}

// openExternal hands a path or URL to the system's handler. It runs on its own
// goroutine, and the same target is not opened twice in a row: an immediate-mode
// paint that repeats would otherwise launch the handler again.
func (a *App) openExternal(target string) {
	if target == "" {
		return
	}
	if target == a.lastOpenTarget && time.Since(a.lastOpenAt) < 1500*time.Millisecond {
		return
	}
	a.lastOpenTarget, a.lastOpenAt = target, time.Now()
	a.status = "正在打开…"
	go func(t string) {
		_ = winutil.ShellOpen(t)
	}(target)
}

// docHeader is the two lines every open document starts with: the icon and the
// title, then the type, dates and the editable tags.
func (a *App) docHeader(node *store.Node, editable bool) {
	ui.Row().FillWidth().PadSides(24, 14, 4, 24).Items(ui.Center).Gap(10).Children(func() {
		icon := ui.Row().Width(28).Height(28).Items(ui.Center).Justify(ui.Center).
			Radius(6).Hit(ui.ID(), "更换图标")
		icon.Children(func() {
			ui.Icon(iconFor(node)).Width(22).Height(22).Color(iconColor(node))
		})
		if icon.Clicked() {
			a.sel = node.Rel
			a.iconOpen = true
		}
		a.clipText(node.Name, 22, true, colText)
		if !editable {
			return
		}
		// one state at a time: write while editing, or start editing from view.
		// Committing already writes, so no separate save button sits beside it.
		if a.editIdx >= 0 {
			a.iconButton(icoLink, "插入链接", func() { a.insertLinkBrackets() })
			a.iconButton(icoCheck, "完成编辑", func() { a.commitEdit() })
		} else {
			a.iconButton(icoEdit, "编辑", func() { a.beginEdit(0) })
		}
	})
	a.tagChips(node.Rel, editable)
}

// folderView shows a directory node: what it holds and how to add to it.
func (a *App) folderView(node *store.Node) {
	folders, notes := 0, 0
	var walk func(n *store.Node)
	walk = func(n *store.Node) {
		for _, c := range n.Children {
			if c.Kind == store.KindFolder {
				folders++
			} else {
				notes++
			}
			walk(c)
		}
	}
	walk(node)

	ui.Column().Fill().Children(func() {
		ui.Row().FillWidth().PadSides(24, 16, 4, 24).Items(ui.Center).Gap(10).Children(func() {
			ui.Icon(icoFolder).Width(22).Height(22).Color(colDocFolder)
			a.clipText(node.Name, 22, true, colText)
			a.iconButton(icoPlus, "新建", func() {
				a.sel = node.Rel
				a.openNew(0)
			})
		})
		ui.Text(fmt.Sprintf("%d 个子目录 · %d 个条目", folders, notes)).
			FontSize(12).Color(colMuted).PadLeft(24)
		ui.Scroll().Fill().Children(func() {
			ui.Column().FillWidth().PadSides(24, 18, 24, 24).Gap(2).Children(func() {
				if len(node.Children) == 0 {
					ui.Text("这个目录还是空的，点右上角 ＋ 新建内容").FontSize(13).Color(colMuted)
					return
				}
				for _, c := range node.Children {
					child := c
					row := ui.Row().FillWidth().Height(34).PadX(10).Gap(8).Items(ui.Center).
						Radius(6).Hit(ui.ID(), child.Name)
					row.Children(func() {
						ui.Icon(iconFor(child)).Width(15).Height(15).Color(iconColor(child))
						a.clipText(child.Name, 13, false, colText)
					})
					if row.Clicked() {
						a.selectNode(child.Rel)
					}
				}
			})
		})
	})
}

// closeOtherTabs keeps only the tab being looked at.
func (a *App) closeOtherTabs() {
	if len(a.tabs) <= 1 {
		return
	}
	keep := a.sel
	if keep == "" {
		return
	}
	found := false
	for _, t := range a.tabs {
		if t == keep {
			found = true
		}
	}
	if !found {
		return
	}
	a.tabs = []string{keep}
	a.tabAct = 0
}

// tabStripAction is the leading button of the tab strip.
func (a *App) tabStripAction(icon gfx.Icon, name string, onClick func()) {
	btn := ui.Row().Width(40).Height(28).Items(ui.Center).Justify(ui.Center).
		Radius(6).HitWith(ui.ID(), name, gfx.HitOptions{Cursor: gfx.PointerCursorHand, Hint: name}).
		Tooltip(name)
	btn.Children(func() {
		ui.Icon(icon).Width(15).Height(15).Color(colMuted)
	})
	if btn.Clicked() {
		a.renamingRel = ""
		onClick()
	}
}

// clipText shows a single name line that takes the row's leftover width and
// clips instead of pushing the fixed-size icons out of alignment.
func (a *App) clipText(s string, size float32, bold bool, ink ui.Color) {
	box := ui.Row().FillWidth().Clip().Items(ui.Center)
	box.Children(func() {
		t := ui.Text(s).FontSize(size).Color(ink)
		if bold {
			t.Bold()
		}
	})
}

// unindentLine strips one level of two spaces, or a leading tab.
func unindentLine(line string) string {
	switch {
	case strings.HasPrefix(line, "\t"):
		return line[1:]
	case strings.HasPrefix(line, "  "):
		return line[2:]
	}
	return line
}
