package vapp

import (
	"strings"

	"github.com/vivaui/viva/ui"

	"tbase/internal/store"
	"tbase/internal/winutil"
)

// nodeMenu declares the right-click menu of one catalog row.
func (a *App) nodeMenu(menu *ui.MenuItems, node *store.Node) {
	if a.sel != node.Rel {
		a.selectNode(node.Rel)
	}

	menu.Sub("新建", func(sub *ui.MenuItems) {
		if sub.Item("笔记").Clicked() {
			a.openNew(0)
		}
		if sub.Item("目录").Clicked() {
			a.openNew(1)
		}
		if sub.Item("链接").Clicked() {
			a.openNew(2)
		}
		if sub.Item("文档…").Clicked() {
			a.openNew(3)
		}
	})
	if menu.Item("重命名…").Clicked() {
		a.openRename()
	}
	if menu.Item("图标…").Clicked() {
		a.iconOpen = true
	}

	switch node.Kind {
	case store.KindLink:
		if menu.Item("打开链接").Clicked() {
			a.openCurrentLink(node)
		}
	case store.KindDoc:
		if menu.Item("用系统程序打开").Clicked() {
			a.openDoc(node)
		}
	}

	if menu.Item("在资源管理器中显示").Clicked() {
		abs := a.ws.Root
		if node.Rel != "" {
			abs = a.ws.Root + "\\" + strings.ReplaceAll(node.Rel, "/", "\\")
		}
		go func() { _ = winutil.RevealInExplorer(abs) }()
	}
	if menu.Item("删除").Destructive().Clicked() {
		a.deleteCurrent()
	}
}

func (a *App) openCurrentLink(node *store.Node) {
	l, err := a.ws.ReadLink(node.Rel)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.openExternal(l.Target)
}

func (a *App) openDoc(node *store.Node) {
	d, err := a.ws.ReadDoc(node.Rel)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.openExternal(a.ws.DocPath(d))
}

// moveSibling swaps the node with its neighbour, which is how a catalog is
// ordered: the order lives in tbase.json beside the icons.
func (a *App) moveSibling(delta int) {
	rel := a.sel
	if rel == "" {
		return
	}
	parent := store.ParentRel(rel)
	var kids []*store.Node
	if parent == "" {
		if a.ws.Tree == nil {
			return
		}
		kids = a.ws.Tree.Children
	} else if pn := a.ws.Find(parent); pn != nil {
		kids = pn.Children
	}
	if len(kids) == 0 {
		return
	}
	names := make([]string, 0, len(kids))
	idx := -1
	for i, k := range kids {
		names = append(names, baseOf(k.Rel))
		if k.Rel == rel {
			idx = i
		}
	}
	if idx < 0 {
		return
	}
	j := idx + delta
	if j < 0 || j >= len(names) {
		return
	}
	names[idx], names[j] = names[j], names[idx]
	if err := a.ws.SetOrder(parent, names); err != nil {
		a.status = err.Error()
		return
	}
	if err := a.ws.Reload(); err != nil {
		a.status = err.Error()
	}
}

func parentOf(rel string) string {
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		return rel[:i]
	}
	return ""
}

func baseOf(rel string) string {
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		return rel[i+1:]
	}
	return rel
}

// openMove starts the "move to folder" dialog.
func (a *App) openMove(rel string) {
	a.moveRel = rel
	a.moveOpen = true
}

// moveDialog lets a node be reparented without drag and drop.
func (a *App) moveDialog() {
	if !a.moveOpen {
		return
	}
	type entry struct {
		rel   string
		label string
	}
	var entries []entry
	var collect func(n *store.Node, depth int)
	collect = func(n *store.Node, depth int) {
		for _, c := range n.Children {
			if c.Kind != store.KindFolder {
				continue
			}
			if c.Rel == a.moveRel || strings.HasPrefix(c.Rel, a.moveRel+"/") {
				continue
			}
			entries = append(entries, entry{rel: c.Rel, label: strings.Repeat("    ", depth) + c.Name})
			collect(c, depth+1)
		}
	}
	if a.ws.Tree != nil {
		collect(a.ws.Tree, 0)
	}

	ui.Modal(&a.moveOpen, "移动到", ui.ModalSpec{Width: 480, Height: 460}, func() {
		ui.Column().FillWidth().FillHeight().Gap(4).Children(func() {
			ui.Text("选择目标目录").FontSize(12).Color(colMuted)
			ui.Scroll().Fill().Children(func() {
				ui.Column().FillWidth().Gap(2).Children(func() {
					root := ui.Row().FillWidth().Pad(8).Radius(6).Hit(ui.ID(), "根目录")
					root.Children(func() { ui.Text("（知识库根目录）").FontSize(13) })
					if root.Clicked() {
						a.doMove("")
					}
					for _, e := range entries {
						item := e
						row := ui.Row().FillWidth().Pad(8).Radius(6).Hit(ui.ID(), item.label)
						row.Children(func() {
							ui.Icon(icoFolder).Width(15).Height(15).Color(colDocFolder)
							ui.Text(item.label).FontSize(13)
						})
						if row.Clicked() {
							a.doMove(item.rel)
						}
					}
				})
			})
		})
	}, func() {
		if ui.Button("取消").Clicked() {
			a.moveOpen = false
		}
	})
}

func (a *App) doMove(parentRel string) {
	rel, err := a.ws.Move(a.moveRel, parentRel)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.expanded[parentRel] = true
	a.sel = rel
	a.moveOpen = false
}
