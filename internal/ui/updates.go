//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
)

// installed reports whether this is the copy the MSI installed, in
// %LOCALAPPDATA%\Programs\srdp4win, and not the portable exe. A portable copy
// cannot update itself: the MSI would install a second copy next to it.
func installed() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "srdp4win")
	return strings.EqualFold(filepath.Clean(filepath.Dir(exe)), filepath.Clean(dir))
}

// checkForUpdates runs from the menu; see updatecheck.go.
func (me *mainWindow) checkForUpdates() {
	note := ""
	if me.TabCount() > 0 {
		note = "Open sessions are disconnected."
	}
	checkUpdates(updateHooks{
		version: me.version,
		owner:   func() ui.Parent { return me.wnd },
		modal:   func(o *ui.VarOptsModal) *ui.Modal { return newModal(me.wnd, o) },
		msgBox: func(text string, flags co.MB) co.ID {
			id, _ := me.wnd.Hwnd().MessageBox(text, appName, flags)
			return id
		},
		note: note,
		quit: func() {
			// The user agreed to end the sessions: close without asking again.
			for _, p := range me.pages[1:] {
				me.ClosePage(p)
			}
			me.wnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0)
		},
	})
}
