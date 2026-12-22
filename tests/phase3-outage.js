import System from 'system';
import Gtk from 'gi://Gtk?version=4.0';
import Gdk from 'gi://Gdk?version=4.0';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
const BUS='org.gnome.Shell.Extensions.ClipboardManager';
const PATH='/org/gnome/Shell/Extensions/ClipboardManager';
const sleep=ms=>new Promise(resolve=>GLib.timeout_add(GLib.PRIORITY_DEFAULT,ms,()=>{resolve();return GLib.SOURCE_REMOVE;}));
const status=()=>new Promise((resolve,reject)=>Gio.DBus.session.call(BUS,PATH,BUS,'GetStatus',null,null,Gio.DBusCallFlags.NONE,3000,null,(c,r)=>{try{resolve(c.call_finish(r).deep_unpack());}catch(e){reject(e);}}));
const app=new Gtk.Application({application_id:'org.clipboardmanager.Phase3OutageFixture'});
let failed=false;
app.connect('activate',()=>{
 const window=new Gtk.ApplicationWindow({application:app});window.set_child(new Gtk.Entry());window.present();
 (async()=>{
  await sleep(1000);
  window.get_clipboard().set_content(Gdk.ContentProvider.new_for_bytes('text/plain;charset=utf-8',new GLib.Bytes(new TextEncoder().encode('outage-fixture'))));
  for(let i=0;i<40;i++){const [stored,,state]=await status();if(state==='service-error'){if(stored!==0)throw new Error('outage was stored');print('PASS service outage handled without Shell crash');return;}await sleep(100);}
  throw new Error(`Expected service-error, got ${JSON.stringify(await status())}`);
 })().catch(e=>{failed=true;printerr(e.message);}).finally(()=>app.quit());
});
app.run([]);if(failed)System.exit(1);
