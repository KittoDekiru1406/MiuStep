"""GTK selection and pane resizing fixture for the private Xvfb display."""

from pathlib import Path
import sys

import gi

gi.require_version("Gtk", "3.0")
from gi.repository import GLib, Gtk

root = Path(sys.argv[1])
window = Gtk.Window()
window.set_decorated(False)
window.move(0, 0)
window.set_default_size(800, 400)
split = Gtk.Paned.new(Gtk.Orientation.HORIZONTAL)
split.set_wide_handle(True)
split.set_position(400)
window.add(split)
text = "Select this text with the replacement cursor."
label = Gtk.Label(label=text)
label.set_selectable(True)
label.set_xalign(0)
split.pack1(label, resize=True, shrink=True)
split.pack2(Gtk.Label(label="Resize"), resize=True, shrink=True)


def ready():
    label.select_region(0, 0)
    (root / "selection-ready").touch()


def check():
    if not (root / "selection-ready").exists():
        return True
    bounds = label.get_selection_bounds()
    if bounds[-2:] == (0, len(text)) and label.get_text() == text:
        (root / "selected").touch()
    if (root / "selected").exists() and split.get_position() >= 500:
        (root / "resized").touch()
        Gtk.main_quit()
        return False
    return True


window.show_all()
window.present()
GLib.timeout_add(150, ready)
GLib.timeout_add(30, check)
GLib.timeout_add_seconds(7, Gtk.main_quit)
Gtk.main()
