package main

import (
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/egoist/mygo/ui"

	"kero/locales"
)

// filePreview presents a file's current editor buffer. The fileView owns
// editing, mode, focus and navigation; implementations keep only their
// rendering state. view runs on the UI thread, with no second file read.
type filePreview interface {
	view(c *ui.Context, pal *palette, a *App, fv *fileView)
}

// previewer selects by the current path, reusing this file's renderer.
// An unsupported extension hides the preview without losing its state,
// so renaming back restores it. A different format replaces the renderer.
func (fv *fileView) previewer() filePreview {
	switch strings.ToLower(path.Ext(fv.path)) {
	case ".md", ".markdown":
		if _, ok := fv.renderer.(*markdownPreview); !ok {
			fv.renderer = &markdownPreview{}
		}
		return fv.renderer
	}
	return nil
}

func (a *App) previewButtons(c *ui.Context, pal *palette, fv *fileView) {
	ui.Row(c.Key("file-mode")).Gap(2).Shrink(0).Children(func() {
		for i, label := range []string{locales.ViewerSource(), locales.ViewerPreview()} {
			preview := i == 1
			b := ui.ButtonBase(c.Key(label)).Height(26).Padding(0, 7).Radius(6).
				Label(label).TextColor(pal.textMuted)
			if fv.preview == preview {
				b.Background(pal.chip).TextColor(pal.text)
			}
			b.Children(func() { ui.Text(c, label).FontSize(12).SingleLine() })
			b.OnClick(func() {
				fv.preview = preview
				if !preview {
					fv.editor.Focus(c)
				}
			})
		}
	})
}

// previewPath resolves a URL path using the document host's path rules,
// not the GUI's. Markdown URLs use slashes; Windows host paths may not.
func previewPath(base, dest string, windows bool) (file, anchor string, err error) {
	u, err := url.Parse(dest)
	if err != nil || u == nil {
		return "", "", fmt.Errorf("invalid document link")
	}
	if u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" ||
		strings.HasPrefix(dest, "//") {
		return "", "", fmt.Errorf("not a relative document link")
	}
	if strings.ContainsAny(u.Path, "\\\x00") || strings.Contains(u.Path, ":") ||
		strings.ContainsRune(u.Fragment, 0) {
		return "", "", fmt.Errorf("invalid document path")
	}
	if u.Path == "" {
		return base, u.Fragment, nil
	}
	// Absolute paths can unexpectedly refer outside a project, particularly
	// for remote documents. Only document-relative paths are followed.
	if path.IsAbs(u.Path) {
		return "", "", fmt.Errorf("absolute document paths are not supported")
	}
	if !windows {
		file = path.Join(path.Dir(base), u.Path)
		if strings.HasPrefix(base, "//") {
			file = "/" + file
		}
		return file, u.Fragment, nil
	}

	// Keep the drive or UNC share outside path.Join so .. stops at that
	// root. filepath would use the GUI machine's rules on remote paths.
	original := base
	base = strings.ReplaceAll(base, `\`, "/")
	volume := ""
	switch {
	case len(base) >= 3 && base[1:3] == ":/" &&
		(base[0] >= 'A' && base[0] <= 'Z' || base[0] >= 'a' && base[0] <= 'z'):
		volume, base = base[:2], base[2:]
	case strings.HasPrefix(base, "//"):
		parts := strings.SplitN(base[2:], "/", 3)
		if len(parts) < 2 || parts[0] == "" || parts[0] == "." || parts[0] == ".." ||
			parts[0] == "?" || parts[1] == "" || parts[1] == "." || parts[1] == ".." {
			return "", "", fmt.Errorf("invalid Windows document path")
		}
		volume, base = "//"+parts[0]+"/"+parts[1], "/"
		if len(parts) == 3 {
			base += parts[2]
		}
	default:
		return "", "", fmt.Errorf("invalid Windows document path")
	}
	file = path.Join(path.Dir(base), u.Path)
	if file == path.Clean(base) {
		// Preserve file identity for same-document anchors even when the
		// original host path used slashes or mixed separators.
		return original, u.Fragment, nil
	}
	return strings.ReplaceAll(volume+file, "/", `\`), u.Fragment, nil
}

func (a *App) previewLink(fv *fileView, dest string, services ui.Services) {
	if ui.SafeToOpen(dest) {
		services.OpenURL(dest)
		return
	}
	file, anchor, err := previewPath(fv.path, dest, a.hostOf(fv.pane).windows())
	if err != nil {
		a.toast(locales.ViewerLinkUnsupported())
		return
	}
	if file == fv.path {
		fv.anchor = anchor
		fv.anchorVersion++
		return
	}
	// Resolve the owning session by file identity: a callback from an old
	// document must not replace another file that the user has since opened.
	var sid string
	for id, v := range a.side.views {
		if v.file == fv && v.kind == sideFiles {
			sid = id
			break
		}
	}
	if sid == "" {
		return
	}
	var targets []editTarget
	if t := a.fileTarget(fv); t.dirty() {
		targets = append(targets, t)
	}
	a.askToSave(targets, func() {
		s := a.session(sid)
		if s == nil || a.viewOf(s) == nil || a.viewOf(s).file != fv {
			return
		}
		u, _ := url.Parse(dest)
		next := &fileView{pane: fv.pane, path: file, rel: path.Clean(path.Join(path.Dir(fv.rel), u.Path))}
		next.preview = next.previewer() != nil
		next.anchor = anchor
		a.openView(s, sideFiles, next)
		a.focusViewer()
	})
}
