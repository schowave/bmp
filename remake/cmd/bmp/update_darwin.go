package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// startUpdates starts Sparkle in the Mac app that remake:dist built with
// Sparkle.framework (the download, DMG): it reads SUFeedURL of Info.plist
// (the appcast of the latest release) once a day, checks the update's EdDSA
// signature against SUPublicEDKey, shows the release notes, replaces the app
// and restarts it. Without the framework (go run, go build) it does nothing.
// Sparkle is loaded at run time with purego, which Ebitengine uses already,
// so the build needs neither cgo nor the framework.
func startUpdates(_ string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	fw := filepath.Join(filepath.Dir(exe), "..", "Frameworks", "Sparkle.framework", "Sparkle")
	if _, err := os.Stat(fw); err != nil {
		return
	}
	if _, err := purego.Dlopen(fw, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		fmt.Fprintln(os.Stderr, "bmp: Sparkle:", err)
		return
	}
	// AppKit wants the controller made on the main thread, which runs
	// Ebitengine's event loop: a helper object performs it there as soon as
	// the loop runs.
	start := objc.RegisterName("start")
	cls, err := objc.RegisterClass("BMPUpdateStarter", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: start,
		Fn: func(_ objc.ID, _ objc.SEL) {
			// alloc/init hands over a reference that is never released, so
			// the controller lives as long as the app.
			ctrl := objc.ID(objc.GetClass("SPUStandardUpdaterController")).Send(objc.RegisterName("alloc"))
			ctrl.Send(objc.RegisterName("initWithStartingUpdater:updaterDelegate:userDriverDelegate:"), true, objc.ID(0), objc.ID(0))
		},
	}})
	if err != nil {
		fmt.Fprintln(os.Stderr, "bmp: Sparkle:", err)
		return
	}
	helper := objc.ID(cls).Send(objc.RegisterName("new"))
	helper.Send(objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:"), start, objc.ID(0), false)
}
