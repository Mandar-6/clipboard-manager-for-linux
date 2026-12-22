import System from 'system';
import Gtk from 'gi://Gtk?version=4.0';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';

const captureBus = 'org.gnome.Shell.Extensions.ClipboardManager';
const modeBus = 'org.gnome.Shell.Extensions.ClipboardModeFixture';
const call = (bus, method) => new Promise((resolve, reject) => {
    Gio.DBus.session.call(bus, `/org/gnome/Shell/Extensions/${bus === modeBus ? 'ClipboardModeFixture' : 'ClipboardManager'}`,
        bus, method, null, null, Gio.DBusCallFlags.NONE, 3000, null, (connection, result) => {
            try { resolve(connection.call_finish(result).deep_unpack()); } catch (error) { reject(error); }
        });
});
const sleep = ms => new Promise(resolve => GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => { resolve(); return GLib.SOURCE_REMOVE; }));
async function waitFor(check, label) {
    for (let i = 0; i < 40; i++) {
        if (await check()) return;
        await sleep(100);
    }
    throw new Error(`Timed out waiting for ${label}`);
}

const app = new Gtk.Application({application_id: 'org.clipboardmanager.Phase3LockFixture'});
let failed = false;
app.connect('activate', () => {
    const window = new Gtk.ApplicationWindow({application: app});
    window.present();
    (async () => {
        await sleep(400);
        const clipboard = window.get_clipboard();
        await call(modeBus, 'LockMode');
        await waitFor(async () => (await call(modeBus, 'GetMode'))[0] === 'unlock-dialog', 'unlock-dialog mode');
        await waitFor(async () => {
            try { await call(captureBus, 'GetStatus'); return false; } catch { return true; }
        }, 'capture extension to stop');
        clipboard.set('locked-copy-should-not-store');
        await sleep(500);
        await call(modeBus, 'UnlockMode');
        await waitFor(async () => (await call(modeBus, 'GetMode'))[0] === 'user', 'user mode');
        await waitFor(async () => {
            try { await call(captureBus, 'GetStatus'); return true; } catch { return false; }
        }, 'capture extension to restart');
        clipboard.set('copy-after-unlock');
        await waitFor(async () => (await call(captureBus, 'GetStatus'))[0] === 1, 'post-unlock capture');
        print('PASS simulated lock/unlock extension lifecycle and capture resumption');
    })().catch(error => { failed = true; printerr(`${error.message}\n${error.stack ?? ''}`); }).finally(() => app.quit());
});
app.run([]);
if (failed) System.exit(1);
