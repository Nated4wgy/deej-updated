package deej

import (
	"os"
	"path/filepath"

	"github.com/getlantern/systray"
	"github.com/omriharel/deej/pkg/deej/icon"
)

type trayAction uint32

const (
	traySettings trayAction = iota + 1
	trayRefresh
	trayReconnect
	trayQuit
)

func (d *Deej) initializeTray(onDone func()) {
	logger := d.logger.Named("tray")
	ready := func(actions <-chan trayAction) {
		go func() {
			for action := range actions {
				switch action {
				case traySettings:
					d.openTraySettings()
				case trayRefresh:
					d.sessions.refreshSessions(true)
				case trayReconnect:
					d.serial.Reconnect()
				case trayQuit:
					d.signalStop()
					return
				}
			}
		}()
		if d.openSettingsOnStart {
			d.openTraySettings()
		}
		onDone()
	}
	if d.runPlatformTray(ready) {
		return
	}

	// Keep the upstream menu for Linux and as a Windows fallback.
	systray.Run(func() {
		systray.SetTemplateIcon(trayIcon, trayIcon)
		systray.SetTitle("deej")
		systray.SetTooltip("deej")
		settings := systray.AddMenuItem("Settings...", "Configure sliders and connection")
		settings.SetIcon(icon.EditConfig)
		refresh := systray.AddMenuItem("Re-scan audio sessions", "Refresh audio sessions")
		refresh.SetIcon(icon.RefreshSessions)
		reconnect := systray.AddMenuItem("Reconnect controller", "Reopen the configured COM port")
		if d.version != "" {
			systray.AddSeparator()
			systray.AddMenuItem(d.version, "").Disable()
		}
		systray.AddSeparator()
		quit := systray.AddMenuItem("Quit", "Stop deej and quit")
		actions := make(chan trayAction)
		go func() {
			for {
				select {
				case <-settings.ClickedCh:
					actions <- traySettings
				case <-refresh.ClickedCh:
					actions <- trayRefresh
				case <-reconnect.ClickedCh:
					actions <- trayReconnect
				case <-quit.ClickedCh:
					actions <- trayQuit
					return
				}
			}
		}()
		ready(actions)
	}, func() { logger.Debug("Tray exited") })
}

func (d *Deej) openTraySettings() {
	if err := OpenSettings(filepath.Join(mustWorkingDirectory(), "config.yaml")); err != nil {
		d.logger.Warnw("Open interface", "error", err)
		d.notifier.Notify("Could not open Deej", err.Error())
	}
}

func (d *Deej) stopTray() {
	if d.closeTray != nil {
		d.closeTray()
	} else if _, disabled := os.LookupEnv(envNoTray); !disabled {
		systray.Quit()
	}
}

func mustWorkingDirectory() string { directory, _ := os.Getwd(); return directory }
