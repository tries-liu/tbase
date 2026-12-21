package vapp

import (
	"strings"

	"github.com/vivaui/viva/gfx"

	"tbase/internal/store"
)

// rowRels maps catalog row identities to paths. Rows are named by their index
// in the flattened catalog, rebuilt on every paint, so a drop always sees the
// rows the user saw.
func (a *App) relOf(id gfx.ID) string {
	if a.dragIDs == nil {
		return ""
	}
	return a.dragIDs[id.Name()]
}

// canDrop refuses a drop on itself or inside its own subtree.
func (a *App) canDrop(source, target gfx.ID) bool {
	src, dst := a.relOf(source), a.relOf(target)
	if src == "" || dst == "" || src == dst {
		return false
	}
	if strings.HasPrefix(dst, src+"/") {
		return false
	}
	return true
}

// doDrop moves the dragged node: onto a folder it joins that folder, onto a
// note or document it takes that row's place in the same folder.
func (a *App) doDrop(source, target gfx.ID) {
	src, dst := a.relOf(source), a.relOf(target)
	if src == "" || dst == "" {
		return
	}
	dstNode := a.ws.Find(dst)
	if dstNode == nil {
		return
	}
	if dstNode.Kind == store.KindFolder {
		a.dropInto(src, dst)
		return
	}
	a.dropBefore(src, dst)
}

func (a *App) dropInto(src, folderRel string) {
	rel, err := a.ws.Move(src, folderRel)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.expanded[folderRel] = true
	a.rekeyTab(src, rel)
	a.sel = rel
	a.status = "已移动到 " + folderRel
	if err := a.ws.Reload(); err != nil {
		a.status = err.Error()
	}
	a.selectNode(rel)
}

// dropBefore puts src just before dst. Inside one folder that is only a
// reorder; across folders the node moves first.
func (a *App) dropBefore(src, dst string) {
	parent := ""
	if i := strings.LastIndex(dst, "/"); i >= 0 {
		parent = dst[:i]
	}
	rel := src
	if parentOf(src) != parent {
		moved, err := a.ws.Move(src, parent)
		if err != nil {
			a.status = err.Error()
			return
		}
		rel = moved
	}
	a.reorderBefore(rel, dst)
	a.rekeyTab(src, rel)
	a.sel = rel
	a.status = "已排序"
	if err := a.ws.Reload(); err != nil {
		a.status = err.Error()
	}
	a.selectNode(rel)
}

// reorderBefore rewrites the folder order so rel sits immediately before dst.
func (a *App) reorderBefore(rel, dst string) {
	parent := ""
	if i := strings.LastIndex(dst, "/"); i >= 0 {
		parent = dst[:i]
	}
	var kids []string
	if pn := a.ws.Find(parent); pn != nil {
		for _, c := range pn.Children {
			kids = append(kids, baseOf(c.Rel))
		}
	}
	name := baseOf(rel)
	dstName := baseOf(dst)
	out := make([]string, 0, len(kids))
	for _, k := range kids {
		if k == name {
			continue
		}
		if k == dstName {
			out = append(out, name)
		}
		out = append(out, k)
	}
	if len(out) == 0 {
		return
	}
	if err := a.ws.SetOrder(parent, out); err != nil {
		a.status = err.Error()
	}
}
