"""Private Xvfb fixture for tests/x11.sh. Only accept our own temporary URI."""

from pathlib import Path
import sys
import gi

gi.require_version("Gtk", "3.0")
gi.require_version("Gdk", "3.0")
from gi.repository import Gdk, GLib, Gtk

root = Path(sys.argv[1])
source = root / "miu sample.txt"
source.write_bytes(b"MiuStep test payload\n")
window = Gtk.Window()
window.set_decorated(False)
window.move(0, 0)
window.set_default_size(800, 400)
box = Gtk.Box(homogeneous=True)
window.add(box)
left, right = Gtk.EventBox(), Gtk.EventBox()
for widget, name in [(left, "Source"), (right, "Destination")]:
    widget.add(Gtk.Label(label=name))
    box.pack_start(widget, True, True, 0)

targets = [Gtk.TargetEntry.new("text/uri-list", 0, 0)]
left.drag_source_set(Gdk.ModifierType.BUTTON1_MASK, targets, Gdk.DragAction.COPY)
right.drag_dest_set(Gtk.DestDefaults.ALL, targets, Gdk.DragAction.COPY)


def send(widget, context, data, info, timestamp):
    data.set_uris([source.as_uri()])


def receive(widget, context, x, y, data, info, timestamp):
    valid = data.get_uris() == [source.as_uri()]
    if valid:
        (root / "received.txt").write_bytes(source.read_bytes())
    Gtk.drag_finish(context, valid, False, timestamp)
    GLib.idle_add(Gtk.main_quit)


left.connect("drag-data-get", send)
right.connect("drag-data-received", receive)
window.show_all()
window.present()
GLib.idle_add(lambda: (root / "ready").touch())
GLib.timeout_add_seconds(6, Gtk.main_quit)
Gtk.main()
