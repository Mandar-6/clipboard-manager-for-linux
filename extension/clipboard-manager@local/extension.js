import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Meta from 'gi://Meta';
import St from 'gi://St';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import {MAX_BYTES, chooseMime, decodeText} from './policy.js';

const BUS = 'org.gnome.Shell.Extensions.ClipboardManager';
const PATH = '/org/gnome/Shell/Extensions/ClipboardManager';
const SERVICE = 'org.clipboardmanager.Service';
const SERVICE_PATH = '/org/clipboardmanager/Service';
const XML = `<node><interface name="${BUS}">
  <method name="SetText"><arg type="s" direction="in" name="text"/></method>
  <method name="SetPaused"><arg type="b" direction="in" name="paused"/></method>
  <method name="GetStatus"><arg type="u" direction="out" name="stored"/><arg type="b" direction="out" name="paused"/><arg type="s" direction="out" name="state"/></method>
</interface></node>`;

export default class ClipboardManager extends Extension {
    enable() {
        this._enabled = true;
        this._paused = false;
        this._stored = 0;
        this._state = 'ready';
        this._request = null;
        this._writing = false;
        this._selection = global.display.get_selection();
        this._ownerChangedId = this._selection.connect('owner-changed', (_selection, type, owner) => {
            if (type !== Meta.SelectionType.SELECTION_CLIPBOARD)
                return;
            this._cancelPending();
            if (this._writing || !owner || this._paused || Main.sessionMode.isLocked)
                return;
            this._capture();
        });
        this._sessionId = Main.sessionMode.connect('updated', () => {
            if (Main.sessionMode.isLocked) {
                this._cancelPending();
                this._state = 'locked';
            }
        });
        this._export = Gio.DBusExportedObject.wrapJSObject(XML, this);
        this._export.export(Gio.DBus.session, PATH);
        this._busId = Gio.bus_own_name_on_connection(Gio.DBus.session, BUS, Gio.BusNameOwnerFlags.NONE, null, null);
    }

    disable() {
        this._enabled = false;
        this._cancelPending();
        this._selection.disconnect(this._ownerChangedId);
        Main.sessionMode.disconnect(this._sessionId);
        this._export.unexport();
        Gio.bus_unown_name(this._busId);
        this._selection = null;
        this._export = null;
    }

    _cancelPending() {
        const request = this._request;
        this._request = null;
        if (!request)
            return;
        request.cancel.cancel();
        if (request.timer) {
            GLib.source_remove(request.timer);
            request.timer = 0;
        }
    }

    _capture() {
        const type = Meta.SelectionType.SELECTION_CLIPBOARD;
        const mime = chooseMime(this._selection.get_mimetypes(type));
        if (!mime) {
            this._state = 'skipped-mime';
            return;
        }
        const request = {cancel: new Gio.Cancellable(), timer: 0};
        this._request = request;
        const output = Gio.MemoryOutputStream.new_resizable();
        request.timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, 2000, () => {
            request.timer = 0;
            request.cancel.cancel();
            return GLib.SOURCE_REMOVE;
        });
        this._selection.transfer_async(type, mime, MAX_BYTES + 1, output, request.cancel, (selection, result) => {
            try {
                selection.transfer_finish(result);
                if (!this._current(request))
                    return;
                output.close(null);
                const text = decodeText(output.steal_as_bytes().get_data());
                if (text === null) {
                    this._state = 'skipped-content';
                    this._cancelPending();
                    return;
                }
                if (request.timer) {
                    GLib.source_remove(request.timer);
                    request.timer = 0;
                }
                this._store(request, text);
            } catch {
                if (this._current(request)) {
                    this._state = request.cancel.is_cancelled() ? 'cancelled-or-timeout' : 'read-error';
                    this._cancelPending();
                }
            } finally {
                if (!output.is_closed())
                    output.close(null);
            }
        });
    }

    _current(request) {
        return this._enabled && this._request === request && !this._paused && !Main.sessionMode.isLocked;
    }

    _store(request, text) {
        Gio.DBus.session.call(SERVICE, SERVICE_PATH, SERVICE, 'AddText',
            new GLib.Variant('(s)', [text]), null, Gio.DBusCallFlags.NONE, 2000,
            request.cancel, (connection, result) => {
                try {
                    connection.call_finish(result);
                    if (this._current(request)) {
                        this._stored++;
                        this._state = 'stored';
                    }
                } catch (error) {
                    if (this._current(request)) {
                        this._state = 'service-error';
                        console.warn(`Clipboard history service call failed: ${error.message}`);
                    }
                } finally {
                    if (this._request === request)
                        this._cancelPending();
                }
            });
    }

    SetPaused(paused) {
        this._paused = paused;
        if (paused)
            this._cancelPending();
        this._state = paused ? 'paused' : 'ready';
    }

    GetStatus() {
        return [this._stored, this._paused, this._state];
    }

    SetText(text) {
        if (Main.sessionMode.isLocked)
            throw new Error('Session is locked');
        if (decodeText(new TextEncoder().encode(text)) === null)
            throw new Error('Text must be nonempty valid UTF-8 without NUL and at most 256 KiB');
        this._cancelPending();
        this._writing = true;
        try {
            St.Clipboard.get_default().set_text(St.ClipboardType.CLIPBOARD, text);
            this._state = 'restored';
        } finally {
            this._writing = false;
        }
    }
}
