import System from 'system';
import Gtk from 'gi://Gtk?version=4.0';
import Gdk from 'gi://Gdk?version=4.0';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';

const BUS = 'org.gnome.Shell.Extensions.ClipboardManagerPhase1';
const PATH = '/org/gnome/Shell/Extensions/ClipboardManagerPhase1';
const fixture = 'Clipboard Manager Phase 1 — clipboard survives picker exit.';
const sleep = ms => new Promise(resolve => GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => { resolve(); return GLib.SOURCE_REMOVE; }));
const call = (method, args = null) => new Promise((resolve, reject) => {
    Gio.DBus.session.call(BUS, PATH, BUS, method, args, null, Gio.DBusCallFlags.NONE, 3000, null, (connection, result) => {
        try { resolve(connection.call_finish(result).deep_unpack()); } catch (e) { reject(e); }
    });
});
const read = clipboard => new Promise((resolve, reject) => clipboard.read_text_async(null, (obj, result) => {
    try { resolve(obj.read_text_finish(result)); } catch (e) { reject(e); }
}));
function assert(ok, message) { if (!ok) throw new Error(message); }
async function awaitState(state) {
    for (let i = 0; i < 30; i++) {
        const status = await call('GetStatus');
        if (status[2] === state) return status;
        await sleep(100);
    }
    throw new Error('Expected bridge state: ' + state);
}
const app = new Gtk.Application({application_id: 'org.clipboardmanager.Phase1Fixture'});
let failed = false;
app.connect('activate', () => {
    const window = new Gtk.ApplicationWindow({application: app, title: 'Phase 1 fixture', default_width: 400, default_height: 200});
    const entry = new Gtk.Entry();
    window.set_child(entry);
    window.present();
    (async () => {
        await sleep(1500);
        const clipboard = window.get_clipboard();
        const setText = value => clipboard.set_content(Gdk.ContentProvider.new_for_bytes('text/plain;charset=utf-8', new GLib.Bytes(new TextEncoder().encode(value))));
        const text = '  Phase 1 नमस्कार 👋\n';
        setText(text);
        const first = await awaitState('captured');
        assert(first[1] === new TextEncoder().encode(text).length, 'capture byte count');
        print('PASS capture Unicode/whitespace');
        clipboard.set_content(Gdk.ContentProvider.new_for_bytes('image/png', new GLib.Bytes(new Uint8Array([1]))));
        await awaitState('skipped-mime');
        await call('RestoreLatest');
        await sleep(200);
        assert(await read(clipboard) === text, 'restore exact captured text');
        await sleep(200);
        assert((await call('GetStatus'))[0] === first[0], 'restore must not recapture');
        print('PASS exact restore and recapture suppression');
        setText('x'.repeat(256 * 1024 + 1));
        await awaitState('skipped-content');
        assert((await call('GetStatus'))[0] === first[0], 'oversize must not capture');
        print('PASS bounded oversize rejection');
        const sensitive = Gdk.ContentProvider.new_union([
            Gdk.ContentProvider.new_for_bytes('text/plain', new GLib.Bytes(new TextEncoder().encode('synthetic-secret'))),
            Gdk.ContentProvider.new_for_bytes('x-kde-passwordManagerHint', new GLib.Bytes(new TextEncoder().encode('secret'))),
        ]);
        clipboard.set_content(sensitive);
        await awaitState('skipped-mime');
        assert((await call('GetStatus'))[0] === first[0], 'sensitive hint must not capture');
        print('PASS sensitive MIME skip');
        const process = Gio.Subprocess.new([ARGV[0], '--restore-smoke'], Gio.SubprocessFlags.NONE);
        await new Promise((resolve, reject) => process.wait_check_async(null, (p, result) => {
            try { p.wait_check_finish(result); resolve(); } catch (e) { reject(e); }
        }));
        window.present();
        await sleep(700);
        assert(await read(clipboard) === fixture, 'clipboard after picker process exits');
        entry.grab_focus();
        entry.get_delegate().emit('paste-clipboard');
        await sleep(300);
        assert(entry.get_text() === fixture, 'paste into entry after picker exit');
        print('PASS Go GTK picker exits and text remains pasteable');
        const run = args => new Promise((resolve, reject) => {
            const child = Gio.Subprocess.new(args, Gio.SubprocessFlags.NONE);
            child.wait_check_async(null, (p, result) => {
                try { p.wait_check_finish(result); resolve(); } catch (e) { reject(e); }
            });
        });
        await run(['gnome-extensions', 'disable', 'clipboard-manager-phase1@local']);
        let unavailable = false;
        try { await call('GetStatus'); } catch { unavailable = true; }
        assert(unavailable, 'bridge must be unexported on disable');
        await run(['gnome-extensions', 'enable', 'clipboard-manager-phase1@local']);
        await sleep(200);
        assert((await call('GetStatus'))[0] === 0, 're-enable resets prototype state');
        setText('after-reenable');
        await awaitState('captured');
        print('PASS extension disable cleanup and re-enable capture');

    })().catch(e => { failed = true; printerr(e.message); }).finally(() => app.quit());
});
app.run([]);
if (failed) System.exit(1);
