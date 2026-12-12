import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Meta from 'gi://Meta';
import St from 'gi://St';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import {MAX_BYTES, chooseMime, decodeText} from './policy.js';

const BUS = 'org.gnome.Shell.Extensions.ClipboardManagerPhase1';
const PATH = '/org/gnome/Shell/Extensions/ClipboardManagerPhase1';
const XML = `<node><interface name="${BUS}">
  <method name="SetText"><arg type="s" direction="in" name="text"/></method>
  <method name="RestoreLatest"/>
  <method name="GetStatus"><arg type="u" direction="out" name="captures"/><arg type="u" direction="out" name="bytes"/><arg type="s" direction="out" name="state"/></method>
</interface></node>`;

export default class ClipboardPrototype extends Extension {
    enable() {
        this._enabled = true;
        this._latest = null;
        this._captures = 0;
        this._state = 'ready';
        this._request = null;
        this._writing = false;
        this._selection = global.display.get_selection();
        this._signal = this._selection.connect('owner-changed', (_selection, type, owner) => {
            if (type !== Meta.SelectionType.SELECTION_CLIPBOARD)
                return;
            this._cancelRead();
            if (this._writing || !owner || Main.sessionMode.isLocked)
                return;
            this._capture();
        });
        this._export = Gio.DBusExportedObject.wrapJSObject(XML, this);
        this._export.export(Gio.DBus.session, PATH);
        this._bus = Gio.bus_own_name_on_connection(Gio.DBus.session, BUS, Gio.BusNameOwnerFlags.NONE, null, null);
    }

    disable() {
        this._enabled = false;
        this._cancelRead();
        this._selection.disconnect(this._signal);
        this._export.unexport();
        Gio.bus_unown_name(this._bus);
        this._selection = null;
        this._export = null;
        this._latest = null;
    }

    _cancelRead() {
        if (!this._request)
            return;
        this._request.cancel.cancel();
        if (this._request.timer) {
            GLib.source_remove(this._request.timer);
            this._request.timer = 0;
        }
        this._request = null;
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
        // Read one extra byte so oversize content is rejected rather than truncated.
        this._selection.transfer_async(type, mime, MAX_BYTES + 1, output, request.cancel, (selection, result) => {
            try {
                selection.transfer_finish(result);
                if (!this._enabled || this._request !== request)
                    return;
                output.close(null);
                const text = decodeText(output.steal_as_bytes().get_data());
                if (text === null) {
                    this._state = 'skipped-content';
                    return;
                }
                this._latest = text;
                this._captures++;
                this._state = 'captured';
            } catch {
                if (this._enabled && this._request === request)
                    this._state = request.cancel.is_cancelled() ? 'cancelled-or-timeout' : 'read-error';
            } finally {
                if (request.timer) {
                    GLib.source_remove(request.timer);
                    request.timer = 0;
                }
                if (this._request === request)
                    this._request = null;
                if (!output.is_closed())
                    output.close(null);
            }
        });
    }

    GetStatus() {
        return [this._captures, this._latest === null ? 0 : new TextEncoder().encode(this._latest).length, this._state];
    }

    SetText(text) {
        if (Main.sessionMode.isLocked)
            throw new Error('Session is locked');
        if (decodeText(new TextEncoder().encode(text)) === null)
            throw new Error('Text must be nonempty valid UTF-8 without NUL and at most 256 KiB');
        this._cancelRead();
        this._writing = true;
        try {
            St.Clipboard.get_default().set_text(St.ClipboardType.CLIPBOARD, text);
            this._state = 'restored';
        } finally {
            this._writing = false;
        }
    }

    RestoreLatest() {
        if (this._latest === null)
            throw new Error('No captured text');
        this.SetText(this._latest);
    }
}
