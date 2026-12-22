import Gio from 'gi://Gio';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';

const BUS = 'org.gnome.Shell.Extensions.ClipboardModeFixture';
const PATH = '/org/gnome/Shell/Extensions/ClipboardModeFixture';
const XML = `<node><interface name="${BUS}">
  <method name="LockMode"/>
  <method name="UnlockMode"/>
  <method name="GetMode"><arg type="s" direction="out" name="mode"/></method>
</interface></node>`;

export default class ModeFixture extends Extension {
    enable() {
        this._export = Gio.DBusExportedObject.wrapJSObject(XML, this);
        this._export.export(Gio.DBus.session, PATH);
        this._busId = Gio.bus_own_name_on_connection(Gio.DBus.session, BUS, Gio.BusNameOwnerFlags.NONE, null, null);
    }

    disable() {
        this._export.unexport();
        Gio.bus_unown_name(this._busId);
        this._export = null;
    }

    LockMode() {
        Main.sessionMode.pushMode('unlock-dialog');
    }

    UnlockMode() {
        Main.sessionMode.popMode('unlock-dialog');
    }

    GetMode() {
        return Main.sessionMode.currentMode;
    }
}
