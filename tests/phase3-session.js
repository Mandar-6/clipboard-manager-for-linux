import System from 'system';
import Gtk from 'gi://Gtk?version=4.0';
import Gdk from 'gi://Gdk?version=4.0';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
const BUS = 'org.gnome.Shell.Extensions.ClipboardManager';
const PATH = '/org/gnome/Shell/Extensions/ClipboardManager';
const sleep = ms => new Promise(resolve => GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => { resolve(); return GLib.SOURCE_REMOVE; }));
const call = (method, args = null) => new Promise((resolve, reject) => Gio.DBus.session.call(BUS, PATH, BUS, method, args, null, Gio.DBusCallFlags.NONE, 3000, null, (connection, result) => {
    try { resolve(connection.call_finish(result).deep_unpack()); } catch (e) { reject(e); }
}));
const status = () => call('GetStatus');
async function waitFor(expected, state = 'stored') {
    for (let i = 0; i < 40; i++) {
        const value = await status();
        if (value[0] === expected && value[2] === state) return;
        await sleep(100);
    }
    throw new Error(`Expected ${expected} ${state}, got ${JSON.stringify(await status())}`);
}
function assert(ok, message) { if (!ok) throw new Error(message); }
const app = new Gtk.Application({application_id: 'org.clipboardmanager.Phase3Fixture'});
let failed = false;
app.connect('activate', () => {
    const window = new Gtk.ApplicationWindow({application: app, title: 'Phase 3 fixture'});
    window.set_child(new Gtk.Entry());
    window.present();
    (async () => {
        await sleep(1200);
        const clipboard = window.get_clipboard();
        const bytes = (mime, text) => Gdk.ContentProvider.new_for_bytes(mime, new GLib.Bytes(new TextEncoder().encode(text)));
        const setText = text => clipboard.set_content(bytes('text/plain;charset=utf-8', text));
        setText('  नमस्कार phase3 👋\n');
        await waitFor(1);
        print('PASS Wayland capture and service activation');
        await call('SetPaused', new GLib.Variant('(b)', [true]));
        setText('paused-item');
        await sleep(400);
        assert((await status())[0] === 1, 'pause should prevent capture');
        await call('SetPaused', new GLib.Variant('(b)', [false]));
        setText('after-pause');
        await waitFor(2);
        print('PASS pause and resume');
        setText('x'.repeat(256 * 1024 + 1));
        await sleep(400);
        assert((await status())[0] === 2, 'oversized item stored');
        clipboard.set_content(Gdk.ContentProvider.new_union([
            bytes('text/plain', 'synthetic-secret'), bytes('x-kde-passwordManagerHint', 'hint'),
        ]));
        await sleep(400);
        assert((await status())[0] === 2, 'sensitive item stored');
        print('PASS oversized and sensitive content skipped');
        setText('transient-copy');
        setText('final-copy');
        await waitFor(3);
        await call('SetText', new GLib.Variant('(s)', ['restored-copy']));
        await sleep(250);
        assert((await status())[0] === 3, 'restoration was recaptured');
        print('PASS rapid copy and restore suppression');
        const run = args => new Promise((resolve, reject) => {
            const child = Gio.Subprocess.new(args, Gio.SubprocessFlags.NONE);
            child.wait_check_async(null, (p, result) => { try { p.wait_check_finish(result); resolve(); } catch (e) { reject(e); } });
        });
        await run(['gnome-extensions', 'disable', 'clipboard-manager@local']);
        let unavailable = false;
        try { await status(); } catch { unavailable = true; }
        assert(unavailable, 'D-Bus export remained after disable');
        await run(['gnome-extensions', 'enable', 'clipboard-manager@local']);
        await sleep(250);
        assert((await status())[0] === 0, 'counter not reset on re-enable');
        print('PASS disable and re-enable cleanup');
    })().catch(e => { failed = true; printerr(`${e.message}\n${e.stack ?? ""}`); }).finally(() => app.quit());
});
app.run([]);
if (failed) System.exit(1);
