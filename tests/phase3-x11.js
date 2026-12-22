import Gtk from 'gi://Gtk?version=4.0';
import Gdk from 'gi://Gdk?version=4.0';
import GLib from 'gi://GLib';
const app = new Gtk.Application({application_id: 'org.clipboardmanager.Phase3X11Fixture'});
app.connect('activate', () => {
    const window = new Gtk.ApplicationWindow({application: app});
    window.set_child(new Gtk.Label({label: 'XWayland fixture'}));
    window.present();
    GLib.timeout_add(GLib.PRIORITY_DEFAULT, 400, () => {
        window.get_clipboard().set_content(Gdk.ContentProvider.new_for_bytes('text/plain;charset=utf-8',
            new GLib.Bytes(new TextEncoder().encode('xwayland-phase3'))));
        return GLib.SOURCE_REMOVE;
    });
    GLib.timeout_add(GLib.PRIORITY_DEFAULT, 2000, () => { app.quit(); return GLib.SOURCE_REMOVE; });
});
app.run([]);
