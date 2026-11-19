package main

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/sys/windows"

	"github.com/schowave/bmp/remake/internal/update"
)

// version is the release of this build, set by remake:dist with
// -ldflags "-X main.version=X.Y.Z"; empty in a development build, which
// never looks for updates. The Mac app takes its version from Info.plist.
var version string

// Results of MessageBox (winuser.h), which x/sys/windows does not define.
const (
	idYes = 6
	idNo  = 7
)

// startUpdates asks GitHub in the background whether a newer release is out
// and, if so, offers it in a dialog of Windows: Ja opens the release page in
// the browser, Nein skips this version for good, Abbrechen asks again at the
// next start. The program does not replace itself: it is a single .exe the
// player put somewhere, often without rights to write there.
func startUpdates(saves string) {
	go func() {
		v, err := update.Offer(context.Background(), update.LatestURL, version, saves)
		if err != nil || v == "" {
			return
		}
		text := fmt.Sprintf("Version %s des Bundesliga Manager Professional ist erschienen "+
			"(Sie spielen Version %s).\n\n"+
			"Ja: die Download-Seite öffnen\n"+
			"Nein: diese Version nicht mehr anbieten\n"+
			"Abbrechen: beim nächsten Start wieder fragen", v, version)
		t, _ := windows.UTF16PtrFromString(text)
		c, _ := windows.UTF16PtrFromString("Neue Version")
		r, _ := windows.MessageBox(0, t, c,
			windows.MB_YESNOCANCEL|windows.MB_ICONINFORMATION|windows.MB_TOPMOST|windows.MB_SETFOREGROUND)
		switch r {
		case idYes:
			verb, _ := windows.UTF16PtrFromString("open")
			url, _ := windows.UTF16PtrFromString(update.PageURL)
			_ = windows.ShellExecute(0, verb, url, nil, nil, windows.SW_SHOWNORMAL)
		case idNo:
			if err := update.Skip(saves, v); err != nil {
				fmt.Fprintln(os.Stderr, "bmp:", err)
			}
		}
	}()
}
