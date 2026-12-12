package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/godbus/dbus/v5"
)

const bridge = "org.gnome.Shell.Extensions.ClipboardManagerPhase1"
const objectPath = dbus.ObjectPath("/org/gnome/Shell/Extensions/ClipboardManagerPhase1")
const fixture = "Clipboard Manager Phase 1 — clipboard survives picker exit."

func main() {
	started := time.Now()
	smoke := len(os.Args) == 2 && os.Args[1] == "--smoke"
	restoreSmoke := len(os.Args) == 2 && os.Args[1] == "--restore-smoke"
	app := adw.NewApplication("org.clipboardmanager.Phase1", gio.ApplicationDefaultFlags)
	var window *adw.ApplicationWindow
	app.ConnectActivate(func() {
		if window != nil {
			window.Present()
			return
		}
		window = adw.NewApplicationWindow(&app.Application)
		window.SetTitle("Clipboard Manager — Phase 1")
		window.SetDefaultSize(520, 260)
		box := gtk.NewBox(gtk.OrientationVertical, 12)
		box.SetMarginTop(20)
		box.SetMarginBottom(20)
		box.SetMarginStart(20)
		box.SetMarginEnd(20)
		box.Append(gtk.NewLabel("Clipboard bridge feasibility test"))
		status := gtk.NewLabel("Copy some non-sensitive text, then restore it below.")
		status.SetWrap(true)
		box.Append(status)
		restore := gtk.NewButtonWithLabel("Restore latest captured text and close")
		sample := gtk.NewButtonWithLabel("Copy test text and close")
		box.Append(restore)
		box.Append(sample)
		call := func(method string, args ...interface{}) {
			restore.SetSensitive(false)
			sample.SetSensitive(false)
			status.SetText("Contacting the GNOME extension…")
			go func() {
				err := callBridge(method, args...)
				glib.IdleAdd(func() {
					if err != nil {
						status.SetText("Restore failed. Enable the Phase 1 extension and try again.")
						restore.SetSensitive(true)
						sample.SetSensitive(true)
					} else {
						app.Quit()
					}
				})
			}()
		}
		restore.ConnectClicked(func() { call("RestoreLatest") })
		sample.ConnectClicked(func() { call("SetText", fixture) })
		window.SetContent(box)
		window.ConnectMap(func() {
			fmt.Printf("window_mapped_ms=%d\n", time.Since(started).Milliseconds())
			if restoreSmoke {
				call("SetText", fixture)
			}
			if smoke {
				go func() {
					time.Sleep(2 * time.Second)
					glib.IdleAdd(func() {
						fmt.Printf("window_active=%t restore_button_focused=%t\n", window.IsActive(), restore.HasFocus())
						app.Quit()
					})
				}()
			}
		})
		window.Present()
		restore.GrabFocus()
	})
	os.Exit(app.Run(os.Args[:1]))
}

func callBridge(method string, args ...interface{}) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return conn.Object(bridge, objectPath).CallWithContext(ctx, bridge+"."+method, 0, args...).Err
}
