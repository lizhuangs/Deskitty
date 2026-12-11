package app

import (
	"github.com/vivaui/viva/ui"
	"time"
)

func (g *gallery) deleteDialog(c ui.C) {
	description := tr("将文件移入回收站：\n") + g.deleteTarget.path
	action := tr("移入回收站")
	if g.permanentDelete {
		description = tr("回收站操作失败。永久删除无法恢复：\n") + g.deleteTarget.path + "\n" + g.deleteError
		action = tr("永久删除")
	}
	if g.deleteTarget.path == g.active && !g.deleteTarget.isVideo {
		description += tr("\n当前静态壁纸会继续显示独立导入副本。")
	}
	if g.deleteTarget.path == g.active && g.deleteTarget.isVideo {
		description += tr("\n将先停止动态壁纸并恢复静态背景。")
	}
	if ui.AlertDialog(c, &g.deleteOpen, ui.AlertDialogSpec{Title: tr("删除本地素材"), Description: description, ActionLabel: action, CancelLabel: tr("取消"), ActionVariant: ui.ButtonDestructive, Disabled: g.deleting}) {
		g.deletionTarget = g.deleteTarget
		g.deletionPermanent = g.permanentDelete
		g.intent++
		if g.preview != nil && g.previewPath == g.deleteTarget.path {
			g.previewIntent++
			if g.previewCancel != nil {
				g.previewCancel()
			}
			g.deletingWindow = g.preview
			g.preview.Close()
			g.preview = nil
		}
		if g.active == g.deleteTarget.path && g.dynamic != nil {
			g.stopDynamicWallpaper()
		}
		g.deleting = true
		g.performDelete()
	}
}

func (g *gallery) performDelete() {
	if g.applying || (g.deletingWindow != nil && (!g.deletingWindow.Closed() || !previewWorkDone(g.deletingWindow))) || g.thumbBusy[g.deletionTarget.path] > 0 {
		if g.application != nil {
			g.application.PostAfter(100*time.Millisecond, g.performDelete)
		}
		return
	}
	g.deletingWindow = nil
	target := g.deletionTarget
	permanent := g.deletionPermanent
	if g.active == target.path && g.dynamic != nil {
		g.stopDynamicWallpaper()
	}
	go func() {
		var err error
		if permanent {
			err = permanentlyDeleteLocalFile(target.path)
		} else {
			err = trashLocalFile(target.path)
		}
		deleted := err == nil
		var favoriteErr error
		if favorite := localFavoriteItem(target); deleted && g.favorites != nil && g.favorites.Contains(favorite.ID) {
			favoriteErr = g.favorites.Set(favorite, false)
		}
		if deleted && g.library != nil {
			err = g.library.ForgetFile(target.path)
		}
		g.post(func() {
			g.deleting = false
			if err != nil {
				g.status = tr("删除失败：") + err.Error()
				if !deleted && !permanent {
					g.deleteError = err.Error()
					g.permanentDelete = true
					g.deleteOpen = true
				}
				return
			}
			delete(g.thumbnails, target.path)
			delete(g.thumbKeys, target.path)
			if g.library != nil {
				g.syncLocal()
			} else {
				for i, p := range g.pictures {
					if p.path == target.path {
						g.pictures = append(g.pictures[:i], g.pictures[i+1:]...)
						break
					}
				}
			}
			for id, status := range g.downloadsState {
				key, _ := canonicalLibraryPath(status.path)
				targetKey, _ := canonicalLibraryPath(target.path)
				if status.path != "" && key == targetKey {
					delete(g.downloadsState, id)
				}
			}
			g.status = tr("已删除：") + target.name
			if favoriteErr != nil {
				g.status += tr("（收藏记录移除失败）")
			}
		})
	}()
}
