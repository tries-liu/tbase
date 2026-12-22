package vapp

import (
	"fmt"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"tbase/internal/doc"
	"tbase/internal/store"
	"tbase/internal/winutil"
)

func (a *App) newDialogTitle() string {
	switch a.newKind {
	case 1:
		return "新建目录"
	case 2:
		return "新建链接"
	case 3:
		return "添加文档"
	}
	return "新建笔记"
}

func (a *App) dialogs() {
	a.newNodeDialog()
	a.searchDialog()
	a.renameDialog()
	a.deleteDialog()
	a.iconDialog()
	a.tagDialog()
	a.moveDialog()
}

// iconDialog lets a node carry one of the built-in vector icons.
func (a *App) iconDialog() {
	if !a.iconOpen {
		return
	}
	ui.Modal(&a.iconOpen, "选择图标", ui.ModalSpec{Width: 460}, func() {
		ui.Column().FillWidth().Gap(10).Children(func() {
			ui.Text("图标会显示在左侧目录树中").FontSize(12).Color(colMuted)
			for start := 0; start < len(iconLibrary); start += 6 {
				end := start + 6
				if end > len(iconLibrary) {
					end = len(iconLibrary)
				}
				ui.Row().Gap(8).Children(func() {
					for _, it := range iconLibrary[start:end] {
						item := it
						cell := ui.Column().Width(64).Height(58).Items(ui.Center).Justify(ui.Center).
							Gap(2).Radius(8).Border(1, colLine).Hit(ui.ID(), item.Label)
						cell.Children(func() {
							ui.Icon(item.Icon).Width(20).Height(20).Color(colAccent)
							ui.Text(item.Label).FontSize(10).Color(colMuted)
						})
						if cell.Clicked() {
							if err := a.ws.SetIcon(a.sel, iconPrefix+item.Key); err == nil {
								if err := a.ws.Reload(); err != nil {
									a.status = err.Error()
								}
							}
							a.iconOpen = false
						}
					}
				})
			}
		})
	}, func() {
		if ui.Button("恢复默认").Clicked() {
			_ = a.ws.SetIcon(a.sel, "")
			_ = a.ws.Reload()
			a.iconOpen = false
		}
		if ui.Button("关闭").Clicked() {
			a.iconOpen = false
		}
	})
}

func (a *App) newNodeDialog() {
	if !a.newOpen {
		return
	}
	ui.Modal(&a.newOpen, "新建", ui.ModalSpec{Width: 520}, func() {
		body := ui.Column().FillWidth().Gap(12)
		body.Children(func() {
			// the four kinds a node can be, each with the icon it will get
			ui.Row().FillWidth().Gap(8).Children(func() {
				for _, opt := range []struct {
					kind int
					text string
					icon gfx.Icon
				}{
					{0, "笔记", icoNote},
					{1, "目录", icoFolder},
					{2, "链接", icoLink},
					{3, "文件", icoDoc},
				} {
					choice := opt
					cell := ui.Column().Grow(1).Height(64).Items(ui.Center).Justify(ui.Center).
						Gap(4).Radius(8).Border(1, colLine).Hit(ui.ID(), choice.text)
					if a.newKind == choice.kind {
						cell = cell.Background(colSelect).Border(1, colAccent)
					}
					cell.Children(func() {
						ui.Icon(choice.icon).Width(20).Height(20).Color(iconKindColor(choice.kind))
						ink := colMuted
						if a.newKind == choice.kind {
							ink = colText
						}
						ui.Text(choice.text).FontSize(12).Color(ink)
					})
					if cell.Clicked() {
						a.newKind = choice.kind
					}
				}
			})

			ui.Text("名称").FontSize(12).Color(colMuted)
			nameField := ui.TextField(&a.newTitle, "名称", "留空则自动命名").FillWidth()
			submit := nameField.Submitted()

			if a.newKind == 2 || a.newKind == 3 {
				label := "网址"
				cue := "https://example.com"
				if a.newKind == 3 {
					label = "文件"
					cue = `D:\资料\报告.docx`
				}
				ui.Text(label).FontSize(12).Color(colMuted)
				ui.Row().FillWidth().Gap(8).Children(func() {
					targetField := ui.TextField(&a.newTarget, label, cue).FillWidth()
					submit = submit || targetField.Submitted()
					if ui.Button("浏览…").Clicked() {
						if p := winutil.PickFile("选择文件", "*.*"); p != "" {
							a.newTarget = p
						}
					}
				})
			}
			if a.newKind == 3 {
				ui.Checkbox(&a.copyIn, "复制文件到知识库（取消勾选则只记录路径）")
			}
			if a.newErr != "" {
				ui.Text(a.newErr).FontSize(12).Color(colDanger)
			}
			if submit {
				a.doCreate()
			}
		})
	}, func() {
		if ui.Button("取消").Clicked() {
			a.newOpen = false
		}
		if ui.Button("创建").Clicked() {
			a.doCreate()
		}
	})
}

func (a *App) doCreate() {
	parent := a.parentRel()
	var rel string
	var err error
	switch a.newKind {
	case 1:
		rel, err = a.ws.CreateFolder(parent, a.newTitle)
	case 2:
		target := strings.TrimSpace(a.newTarget)
		if target == "" {
			a.newErr = "请填写链接地址"
			return
		}
		l := store.Link{Target: target, Kind: "url"}
		if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
			if info, statErr := readStat(target); statErr == nil && info {
				l.Kind = "file"
			} else {
				l.Target = "https://" + target
			}
		}
		rel, err = a.ws.CreateLink(parent, a.newTitle, l)
	case 3:
		target := strings.TrimSpace(a.newTarget)
		if target == "" {
			a.newErr = "请选择要添加的文件"
			return
		}
		rel, err = a.ws.CreateDoc(parent, a.newTitle, target, a.copyIn)
	default:
		rel, err = a.ws.CreateNote(parent, a.newTitle)
	}
	if err != nil {
		a.newErr = err.Error()
		return
	}
	a.newOpen = false
	a.newTitle = ""
	a.newTarget = ""
	a.sel = rel
	a.selectNode(rel)
}

func (a *App) renameDialog() {
	if !a.renameOpen {
		return
	}
	ui.Modal(&a.renameOpen, "重命名", ui.ModalSpec{Width: 420}, func() {
		body := ui.Column().FillWidth().Gap(8)
		renamed := false
		body.Children(func() {
			field := ui.TextField(&a.renameVal, "新名称", "").FillWidth()
			renamed = field.Submitted()
		})
		if renamed {
			a.applyRename()
		}
	}, func() {
		if ui.Button("取消").Clicked() {
			a.renameOpen = false
		}
		if ui.Button("确定").Clicked() {
			a.applyRename()
		}
	})
}

func (a *App) deleteDialog() {
	if !a.confirmDelete {
		return
	}
	ui.Modal(&a.confirmDelete, "删除", ui.ModalSpec{Width: 420, Description: "删除后不可恢复。"}, func() {
		body := ui.Column().FillWidth().Gap(6)
		body.Children(func() {
			ui.Text("确定删除选中的节点及其全部子项吗？").FontSize(13)
		})
		if body.Shortcut(0, "enter") {
			a.confirmDeleteNow()
		}
	}, func() {
		if ui.Button("取消").Clicked() {
			a.confirmDelete = false
		}
		if ui.Button("删除").Clicked() {
			a.confirmDeleteNow()
		}
	})
}

func (a *App) runSearch() {
	a.hits = a.ws.SearchTagged(a.searchQ, a.searchTag, 300)
}

func (a *App) searchDialog() {
	if !a.searchOpen {
		return
	}
	ui.Modal(&a.searchOpen, "搜索与标签过滤", ui.ModalSpec{Width: 780, Height: 580}, func() {
		ui.Column().FillWidth().FillHeight().Gap(8).Children(func() {
			ui.Row().FillWidth().Gap(8).Children(func() {
				field := ui.TextField(&a.searchQ, "关键词", "标题、正文、链接或文档名").FillWidth()
				if ui.Button("搜索").Clicked() || field.Submitted() {
					a.runSearch()
				}
			})

			// Tag filter: 全部 plus every user tag, and the active one.
			ui.Flow().FillWidth().Gap(6).Children(func() {
				all := ui.Row().Items(ui.Center).Height(22).PadSides(3, 10, 3, 10).Radius(11).
					Hit(ui.ID(), "全部")
				if a.searchTag == "" {
					all = all.Background(colSelect)
				} else {
					all = all.Background(ui.RGB(0xEF, 0xF1, 0xF4))
				}
				all.Children(func() { ui.Text("全部").FontSize(11).Color(colMuted) })
				if all.Clicked() {
					a.searchTag = ""
					a.runSearch()
				}
				tags := a.ws.SortedUserTags()
				if a.searchTag != "" && !containsTag(tags, a.searchTag) {
					tags = append([]string{a.searchTag}, tags...)
				}
				for _, name := range tags {
					tag := name
					chip := ui.Row().Items(ui.Center).Height(22).PadSides(3, 10, 3, 10).Radius(11).
						Hit(ui.ID(), tag)
					if a.searchTag == tag {
						chip = chip.Background(colSelect)
					} else {
						chip = chip.Background(ui.RGB(0xEF, 0xF1, 0xF4))
					}
					chip.Children(func() { ui.Text(tag).FontSize(11).Color(colMuted) })
					if chip.Clicked() {
						if a.searchTag == tag {
							a.searchTag = ""
						} else {
							a.searchTag = tag
						}
						a.runSearch()
					}
				}
			})

			status := fmt.Sprintf("%d 条结果", len(a.hits))
			if a.searchTag != "" {
				status = fmt.Sprintf("标签「%s」· %s", a.searchTag, status)
			}
			ui.Text(status).FontSize(11).Color(colMuted)

			ui.Scroll().FillHeight().FillWidth().Children(func() {
				ui.Column().FillWidth().Gap(2).Children(func() {
					for _, h := range a.hits {
						hit := h
						row := ui.Row().FillWidth().Gap(8).Pad(6).Radius(6).Hit(ui.ID(), hit.Title)
						row.Children(func() {
							ui.Text(hit.Title).FontSize(12).Bold().Color(colText)
							ui.Text(hit.Text).FontSize(11).Color(colMuted)
						})
						if row.Clicked() {
							a.searchOpen = false
							a.sel = hit.Rel
							a.selectNode(hit.Rel)
						}
					}
				})
			})
		})
	}, func() {
		if ui.Button("关闭").Clicked() {
			a.searchOpen = false
		}
	})
}

func containsTag(list []string, tag string) bool {
	for _, t := range list {
		if t == tag {
			return true
		}
	}
	return false
}

// tagDialog edits the user tags of the selected node.
func (a *App) tagDialog() {
	if !a.tagOpen {
		return
	}
	auto := []string{}
	for _, t := range a.ws.TagsOf(a.sel) {
		if t.Auto {
			auto = append(auto, t.Label)
		}
	}
	ui.Modal(&a.tagOpen, "标签", ui.ModalSpec{Width: 460}, func() {
		body := ui.Column().FillWidth().Gap(8)
		tagSaved := false
		body.Children(func() {
			ui.Text("用逗号、空格或顿号分隔，例如：项目A 会议 重要").FontSize(12).Color(colMuted)
			tagField := ui.TextField(&a.tagVal, "标签", "输入标签").FillWidth()
			tagSaved = tagField.Submitted()
			if len(auto) > 0 {
				ui.Text("自动标签：" + strings.Join(auto, " · ")).FontSize(11).Color(colMuted)
			}
		})
		if tagSaved {
			a.saveTags()
		}
	}, func() {
		if ui.Button("取消").Clicked() {
			a.tagOpen = false
		}
		if ui.Button("保存").Clicked() {
			a.saveTags()
		}
	})
}

// docOutline lists a document's structure under the address: Word headings,
// deck slides, workbook sheets or PDF pages. Reading happens once per file
// version; the full text is left to the system viewer.
func (a *App) docOutline(abs, name string) {
	mod := fileModTime(abs)
	if a.outlineRel != abs || !a.outlineMod.Equal(mod) {
		a.outlineRel = abs
		a.outlineMod = mod
		a.outlineItems, a.outlineErr = doc.Outline(abs)
	}

	ui.Column().FillWidth().PadTop(6).Gap(4).Children(func() {
		ui.Text("目录").FontSize(12).Bold().Color(colMuted)
		switch {
		case a.outlineErr != nil:
			ui.Text("没有可显示的内置目录：" + a.outlineErr.Error()).FontSize(12).Color(colMuted)
		case len(a.outlineItems) == 0:
			ui.Text("这份文件没有标题层级。单击上方地址用原程序打开。").FontSize(12).Color(colMuted)
		}
		for i, e := range a.outlineItems {
			entry := e
			if i >= 80 {
				ui.Text(fmt.Sprintf("…（还有 %d 条）", len(a.outlineItems)-80)).FontSize(12).Color(colMuted)
				break
			}
			indent := float32(0)
			if entry.Level > 1 {
				indent = float32(entry.Level-1) * 16
			}
			ui.Row().FillWidth().PadLeft(indent).PadY(1).Gap(8).Items(ui.Center).Children(func() {
				ui.Text(entry.Text).FontSize(13).
					Color(colText)
				ui.Spacer().FillWidth()
				if entry.Note != "" {
					ui.Text(entry.Note).FontSize(11).Color(colMuted)
				}
			})
		}
	})
}

// iconKindColor is the accent a fresh node of this kind gets in the picker.
func iconKindColor(kind int) ui.Color {
	switch kind {
	case 1:
		return colDocFolder
	case 2:
		return colDocLink
	case 3:
		return colDocFile
	}
	return colDocNote
}

// applyRename saves the rename dialog's value.
func (a *App) applyRename() {
	node := a.ws.Find(a.sel)
	if node != nil {
		rel, err := a.ws.Rename(node.Rel, a.renameVal)
		if err != nil {
			a.status = err.Error()
		} else {
			a.sel = rel
			a.selectNode(rel)
		}
	}
	a.renameOpen = false
}

// saveTags writes the tag dialog's value back to the selected node.
func (a *App) saveTags() {
	if err := a.ws.SetTags(a.sel, a.tagVal); err != nil {
		a.status = err.Error()
	} else {
		a.status = "标签已保存"
	}
	a.tagOpen = false
}

// confirmDeleteNow removes the pending node and its subtree.
func (a *App) confirmDeleteNow() {
	if a.pendingDelete != "" {
		rel := a.pendingDelete
		if err := a.ws.Delete(rel); err != nil {
			a.status = err.Error()
		} else {
			a.forgetTab(rel)
		}
	}
	a.confirmDelete = false
	a.pendingDelete = ""
	a.sel = ""
	a.selectFirst()
}
