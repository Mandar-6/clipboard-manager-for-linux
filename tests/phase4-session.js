import System from 'system';
import Gtk from 'gi://Gtk?version=4.0';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';

const text = '  Phase 4 नमस्कार 👋\nsecond line\t  ';
const call = (bus, path, method, args = null) => new Promise((resolve, reject) => {
    Gio.DBus.session.call(bus, path, bus, method, args, null, Gio.DBusCallFlags.NONE, 5000, null, (connection, result) => {
        try { resolve(connection.call_finish(result).deep_unpack()); } catch (error) { reject(error); }
    });
});
const run = args => new Promise((resolve, reject) => {
    const child = Gio.Subprocess.new(args, Gio.SubprocessFlags.STDOUT_PIPE);
    child.communicate_utf8_async(null, null, (process, result) => {
        try {
            const [, stdout] = process.communicate_utf8_finish(result);
            if (!process.get_successful()) throw new Error(`Picker exited with ${process.get_exit_status()}`);
            resolve(stdout);
        } catch (error) { reject(error); }
    });
});
const sleep = ms => new Promise(resolve => GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => { resolve(); return GLib.SOURCE_REMOVE; }));
const app = new Gtk.Application({application_id: 'org.clipboardmanager.Phase4Fixture'});
let failed = false;
app.connect('activate', () => {
    const window = new Gtk.ApplicationWindow({application: app});
    const entry = new Gtk.Entry();
    window.set_child(entry);
    window.present();
    (async () => {
        await sleep(400);
        const empty = await run([ARGV[0], '--smoke']);
        if (!empty.includes('items=0 state="No history yet"'))
            throw new Error(`Expected empty-history state: ${empty}`);
        print('PASS empty-history state');
        await call('org.clipboardmanager.Service', '/org/clipboardmanager/Service', 'AddText', new GLib.Variant('(s)', [text]));
        window.hide();
        const smoke = await run([ARGV[0], '--smoke']);
        if (!smoke.includes('picker_mapped=true') || !smoke.includes('search_focused=true') || !smoke.includes('items=1'))
            throw new Error(`Picker did not map with focused search: ${smoke}`);
        print('PASS picker maps, focuses search, and exits');
        await run([ARGV[0], '--restore-first']);
        window.present();
        await sleep(350);
        entry.grab_focus();
        entry.get_delegate().emit('paste-clipboard');
        await sleep(250);
        if (entry.get_text() !== text) throw new Error('Restored text was not pasteable after picker exited');
        print('PASS exact Unicode/multiline restore and manual paste after exit');
        await new Promise((resolve, reject) => {
            const child = Gio.Subprocess.new(['gnome-extensions', 'disable', 'clipboard-manager@local'], Gio.SubprocessFlags.NONE);
            child.wait_check_async(null, (process, result) => {
                try { process.wait_check_finish(result); resolve(); } catch (error) { reject(error); }
            });
        });
        const unavailable = Gio.Subprocess.new([ARGV[0], '--restore-first'], Gio.SubprocessFlags.NONE);
        const waiting = new Gio.Cancellable();
        GLib.timeout_add(GLib.PRIORITY_DEFAULT, 2500, () => { waiting.cancel(); return GLib.SOURCE_REMOVE; });
        let exited = false;
        try {
            await new Promise((resolve, reject) => unavailable.wait_async(waiting, (process, result) => {
                try { process.wait_finish(result); resolve(); } catch (error) { reject(error); }
            }));
            exited = true;
        } catch (error) {
            if (!error.matches(Gio.IOErrorEnum, Gio.IOErrorEnum.CANCELLED)) throw error;
        }
        if (exited) throw new Error('Picker closed after failed restoration');
        unavailable.force_exit();
        print('PASS unavailable extension leaves picker open');
    })().catch(error => { failed = true; printerr(`${error.message}\n${error.stack ?? ''}`); }).finally(() => app.quit());
});
app.run([]);
if (failed) System.exit(1);
