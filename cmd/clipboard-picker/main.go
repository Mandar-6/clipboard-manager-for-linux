package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"clipboard-manager-for-linux/internal/history"
	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/godbus/dbus/v5"
)

const serviceBus = "org.clipboardmanager.Service"
const extensionBus = "org.gnome.Shell.Extensions.ClipboardManager"

type picker struct {
	app        *adw.Application
	window     *adw.ApplicationWindow
	search     *gtk.SearchEntry
	list       *gtk.ListBox
	scroll     *gtk.ScrolledWindow
	empty      *adw.StatusPage
	status     *gtk.Label
	pause      *gtk.Button
	clear      *gtk.Button
	toasts     *adw.ToastOverlay
	items      []history.Preview
	readerMu   sync.Mutex
	reader     *history.Reader
	generation uint64
	cancel     context.CancelFunc
	busy       bool
	closed     bool
	smoke      string
	started    time.Time
	mapMS      int64
	searchMS   int64
	searchFrom time.Time
}

func main() {
	app := adw.NewApplication("org.clipboardmanager.Picker", gio.ApplicationDefaultFlags)
	p := &picker{app: app, started: time.Now()}
	if len(os.Args) == 2 && (os.Args[1] == "--smoke" || os.Args[1] == "--restore-first") {
		p.smoke = os.Args[1]
	}
	app.ConnectActivate(func() {
		if p.window != nil {
			p.window.Present()
			p.search.GrabFocus()
			p.refresh()
			p.refreshPause()
			return
		}
		p.build()
	})
	os.Exit(app.Run(os.Args[:1]))
}

func (p *picker) build() {
	p.closed = false
	p.window = adw.NewApplicationWindow(&p.app.Application)
	p.window.SetTitle("Clipboard Manager")
	p.window.SetDefaultSize(600, 500)
	p.window.ConnectMap(func() {
		p.mapMS = time.Since(p.started).Milliseconds()
		glib.IdleAdd(func() { p.search.GrabFocus() })
	})
	if p.smoke == "--smoke" {
		p.window.ConnectMap(func() {
			glib.TimeoutAdd(600, func() {
				focus, ok := p.window.Focus().(*gtk.Text)
				fmt.Printf("picker_mapped=true active=%t search_focused=%t items=%d state=%q map_ms=%d search_ms=%d\n",
					p.window.IsActive(), ok && focus.IsAncestor(p.search), len(p.items), p.empty.Title(), p.mapMS, p.searchMS)
				p.window.Close()
			})
		})
	}
	p.window.ConnectCloseRequest(func() bool {
		p.closed = true
		p.window = nil
		if p.cancel != nil {
			p.cancel()
		}
		return false
	})

	root := gtk.NewBox(gtk.OrientationVertical, 0)
	header := adw.NewHeaderBar()
	header.SetTitleWidget(gtk.NewLabel("Clipboard history"))
	p.pause = gtk.NewButtonWithLabel("Pause recording")
	p.pause.SetSensitive(false)
	p.pause.SetTooltipText("Stop capturing new copies until resumed")
	p.pause.ConnectClicked(p.togglePause)
	header.PackStart(p.pause)
	p.clear = gtk.NewButtonWithLabel("Clear history")
	p.clear.ConnectClicked(p.confirmClear)
	header.PackEnd(p.clear)
	root.Append(header)

	p.search = gtk.NewSearchEntry()
	if p.smoke == "--smoke" {
		p.search.SetText(os.Getenv("CLIPBOARD_PICKER_SMOKE_QUERY"))
	}
	p.search.SetPlaceholderText("Search clipboard history")
	p.search.SetSearchDelay(80)
	p.search.SetMarginTop(12)
	p.search.SetMarginBottom(8)
	p.search.SetMarginStart(12)
	p.search.SetMarginEnd(12)
	p.search.ConnectSearchChanged(p.refresh)
	p.search.ConnectActivate(p.activateSelected)
	p.search.ConnectStopSearch(func() { p.window.Close() })
	keys := gtk.NewEventControllerKey()
	keys.ConnectKeyPressed(func(keyval, _ uint, _ gdk.ModifierType) bool {
		switch keyval {
		case gdk.KEY_Down:
			p.moveSelection(1)
			return true
		case gdk.KEY_Up:
			p.moveSelection(-1)
			return true
		case gdk.KEY_Escape:
			p.window.Close()
			return true
		}
		return false
	})
	p.search.AddController(keys)
	root.Append(p.search)

	p.list = gtk.NewListBox()
	p.list.SetSelectionMode(gtk.SelectionSingle)
	p.list.SetActivateOnSingleClick(true)
	p.list.SetShowSeparators(true)
	p.list.ConnectRowActivated(func(row *gtk.ListBoxRow) { p.restore(row.Index()) })
	p.scroll = gtk.NewScrolledWindow()
	p.scroll.SetVExpand(true)
	p.scroll.SetChild(p.list)
	root.Append(p.scroll)
	p.empty = adw.NewStatusPage()
	p.empty.SetIconName("edit-paste-symbolic")
	p.empty.SetTitle("Loading history")
	p.empty.SetVExpand(true)
	root.Append(p.empty)

	p.status = gtk.NewLabel("")
	p.status.SetXAlign(0)
	p.status.SetMarginStart(12)
	p.status.SetMarginEnd(12)
	p.status.SetMarginTop(8)
	p.status.SetMarginBottom(10)
	root.Append(p.status)
	p.toasts = adw.NewToastOverlay()
	p.toasts.SetChild(root)
	p.window.SetContent(p.toasts)
	p.window.Present()
	p.search.GrabFocus()
	p.refresh()
	p.refreshPause()
}

func (p *picker) getReader() (*history.Reader, error) {
	p.readerMu.Lock()
	defer p.readerMu.Unlock()
	if p.reader != nil {
		return p.reader, nil
	}
	path, err := history.DefaultPath()
	if err != nil {
		return nil, err
	}
	r, err := history.OpenReadOnly(path)
	if err == nil {
		p.reader = r
	}
	return r, err
}

func (p *picker) refresh() {
	p.searchFrom = time.Now()
	p.generation++
	generation := p.generation
	if p.cancel != nil {
		p.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	p.cancel = cancel
	query := p.search.Text()
	p.items = nil
	p.list.RemoveAll()
	p.showState("Searching…", "")
	go func() {
		defer cancel()
		r, err := p.getReader()
		var items []history.Preview
		if err == nil {
			items, err = r.SearchPreviews(ctx, query)
		}
		glib.IdleAdd(func() {
			if p.closed || generation != p.generation {
				return
			}
			p.showResults(query, items, err)
		})
	}()
}

func (p *picker) showResults(query string, items []history.Preview, err error) {
	p.searchMS = time.Since(p.searchFrom).Milliseconds()
	p.list.RemoveAll()
	p.items = items
	if errors.Is(err, os.ErrNotExist) {
		p.showState("No history yet", "Copy text in another app, then reopen or search here.")
		p.status.SetText("The history service has not created a database yet.")
		return
	}
	if err != nil {
		p.showState("History unavailable", "Check the database and history service, then retry the search.")
		p.status.SetText("Could not read clipboard history.")
		return
	}
	if len(items) == 0 {
		if query == "" {
			p.showState("No history yet", "Copy text in another app, then reopen or search here.")
		} else {
			p.showState("No matches", "Try a different search.")
		}
		p.status.SetText("")
		return
	}
	for _, item := range items {
		preview := strings.NewReplacer("\r", " ↵ ", "\n", " ↵ ", "\t", " ⇥ ").Replace(item.Text)
		if item.Truncated {
			preview += "…"
		}
		row := gtk.NewListBoxRow()
		label := gtk.NewLabel(preview)
		label.SetXAlign(0)
		label.SetWrap(true)
		label.SetLines(2)
		label.SetMarginTop(10)
		label.SetMarginBottom(10)
		label.SetMarginStart(14)
		label.SetMarginEnd(14)
		row.SetChild(label)
		p.list.Append(row)
	}
	p.scroll.SetVisible(true)
	p.empty.SetVisible(false)
	p.list.SelectRow(p.list.RowAtIndex(0))
	p.search.GrabFocus()
	if p.smoke == "--restore-first" {
		p.restore(0)
	}
	if len(items) == history.PickerLimit {
		p.status.SetText("Showing the newest 50 matches. Type to narrow results.")
	} else {
		p.status.SetText("")
	}
}

func (p *picker) showState(title, description string) {
	p.scroll.SetVisible(false)
	p.empty.SetVisible(true)
	p.empty.SetTitle(title)
	p.empty.SetDescription(description)
}

func (p *picker) moveSelection(step int) {
	if len(p.items) == 0 || p.busy {
		return
	}
	index := 0
	if selected := p.list.SelectedRow(); selected != nil {
		index = selected.Index() + step
	}
	if index < 0 {
		index = 0
	}
	if index >= len(p.items) {
		index = len(p.items) - 1
	}
	p.list.SelectRow(p.list.RowAtIndex(index))
}

func (p *picker) activateSelected() {
	if row := p.list.SelectedRow(); row != nil {
		p.restore(row.Index())
	}
}

func (p *picker) restore(index int) {
	if p.busy || index < 0 || index >= len(p.items) {
		return
	}
	p.busy = true
	id := p.items[index].ID
	p.status.SetText("Restoring selection…")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		r, err := p.getReader()
		var text string
		if err == nil {
			text, err = r.Text(ctx, id)
		}
		if err == nil {
			err = call(ctx, extensionBus, "/org/gnome/Shell/Extensions/ClipboardManager", "SetText", text)
		}
		glib.IdleAdd(func() {
			if p.closed {
				return
			}
			p.busy = false
			if err != nil {
				p.status.SetText("Could not restore. Check that the clipboard extension is enabled.")
				p.toasts.AddToast(adw.NewToast("Clipboard restore failed"))
				return
			}
			p.window.Close()
		})
	}()
}

func (p *picker) confirmClear() {
	dialog := adw.NewAlertDialog("Clear clipboard history?", "This permanently removes all saved text items.")
	dialog.AddResponse("cancel", "Cancel")
	dialog.AddResponse("clear", "Clear history")
	dialog.SetDefaultResponse("cancel")
	dialog.SetCloseResponse("cancel")
	dialog.SetResponseAppearance("clear", adw.ResponseDestructive)
	dialog.ConnectResponse(func(response string) {
		if response == "clear" {
			p.clearHistory()
		}
	})
	dialog.Present(p.window)
}

func (p *picker) clearHistory() {
	p.clear.SetSensitive(false)
	p.generation++
	if p.cancel != nil {
		p.cancel()
	}
	p.items = nil
	p.list.RemoveAll()
	p.showState("Clearing history…", "")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := call(ctx, serviceBus, "/org/clipboardmanager/Service", "Clear")
		glib.IdleAdd(func() {
			if p.closed {
				return
			}
			p.clear.SetSensitive(true)
			if err != nil {
				p.toasts.AddToast(adw.NewToast("Could not clear history"))
				p.refresh()
				return
			}
			p.refresh()
		})
	}()
}

func (p *picker) refreshPause() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		paused, err := recordingPaused(ctx)
		glib.IdleAdd(func() {
			if p.closed {
				return
			}
			if err != nil {
				p.pause.SetLabel("Extension unavailable")
				p.pause.SetSensitive(false)
				return
			}
			p.pause.SetSensitive(true)
			if paused {
				p.pause.SetLabel("Resume recording")
			} else {
				p.pause.SetLabel("Pause recording")
			}
		})
	}()
}

func (p *picker) togglePause() {
	paused := p.pause.Label() == "Pause recording"
	p.pause.SetSensitive(false)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := call(ctx, extensionBus, "/org/gnome/Shell/Extensions/ClipboardManager", "SetPaused", paused)
		glib.IdleAdd(func() {
			if p.closed {
				return
			}
			if err != nil {
				p.toasts.AddToast(adw.NewToast("Could not change recording state"))
			}
			p.refreshPause()
		})
	}()
}

func call(ctx context.Context, bus, path, method string, args ...interface{}) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()
	return conn.Object(bus, dbus.ObjectPath(path)).CallWithContext(ctx, bus+"."+method, 0, args...).Err
}

func recordingPaused(ctx context.Context) (bool, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false, err
	}
	defer conn.Close()
	var count uint32
	var paused bool
	var state string
	err = conn.Object(extensionBus, dbus.ObjectPath("/org/gnome/Shell/Extensions/ClipboardManager")).
		CallWithContext(ctx, extensionBus+".GetStatus", 0).Store(&count, &paused, &state)
	return paused, err
}
