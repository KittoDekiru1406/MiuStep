#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/Xatom.h>
#include <X11/extensions/shape.h>
#include <X11/extensions/Xrender.h>
#include <stdio.h>
#include <poll.h>
#include <time.h>
#include <X11/extensions/Xfixes.h>
#include <X11/extensions/XInput2.h>
#include <X11/keysym.h>
static Window marker;
static Atom compositor;
static int selection_event = -1;
static int failed, command;
static int xerr(Display *d, XErrorEvent *e) {
    failed = 1;
    return 0;
}
static Display *owner;
static int hide_pointer(void) {
    owner = XOpenDisplay(NULL);
    int major = 4, minor = 0;
    if (!owner || !XFixesQueryVersion(owner, &major, &minor) || major < 4)
        return 0;
    XFixesHideCursor(owner, DefaultRootWindow(owner));
    XSync(owner, False);
    return 1;
}
static void restore_pointer(void) {
    XFixesShowCursor(owner, DefaultRootWindow(owner));
    XCloseDisplay(owner);
}
typedef struct {
    int x, y, width, height, buttons, wheel, exposed;
} Sample;
static Display *display;
static Window root, panel;
static XImage *image;
static GC gc;
static Colormap map;
static int xi_opcode;

// Listen only for button presses, never raw motion or keys. A complete
// click or wheel notch can fall between consecutive XQueryPointer calls.
static void observe_buttons(void) {
    int opcode, evt, err, major = 2, minor = 1;
    if (!XQueryExtension(display, "XInputExtension", &opcode, &evt, &err))
        return;
    unsigned char bits[XIMaskLen(XI_RawButtonPress)] = {0};
    XISetMask(bits, XI_RawButtonPress);
    XIEventMask mask = {XIAllMasterDevices, sizeof bits, bits};
    XSync(display, False);
    failed = 0;
    XErrorHandler prev = XSetErrorHandler(xerr);
    if (XIQueryVersion(display, &major, &minor) == Success && major >= 2 &&
        XISelectEvents(display, root, &mask, 1) == Success) {
        XSync(display, False);
        if (!failed)
            xi_opcode = opcode;
    }
    XSetErrorHandler(prev);
}

static void read_button(XGenericEventCookie *cookie, Sample *s) {
    if (!xi_opcode || cookie->extension != xi_opcode || cookie->evtype != XI_RawButtonPress ||
        !XGetEventData(display, cookie))
        return;
    switch (((XIRawEvent *)cookie->data)->detail) {
    case 1: s->buttons |= 1; break;
    case 2: s->buttons |= 4; break;
    case 3: s->buttons |= 2; break;
    case 4: case 6: s->wheel = 1; break;
    case 5: case 7: s->wheel = -1; break;
    }
    XFreeEventData(display, cookie);
}
// Only query opted-in EWMH fields. The active window can disappear
// between requests. Treat missing properties as no matching rule.
static int active_app(char *name, int capacity, int checkFull) {
    static Atom active, state, fullscreen;
    if (!active) {
        active = XInternAtom(display, "_NET_ACTIVE_WINDOW", False);
        state = XInternAtom(display, "_NET_WM_STATE", False);
        fullscreen = XInternAtom(display, "_NET_WM_STATE_FULLSCREEN", False);
    }
    Atom type;
    int format, full = 0;
    unsigned long count, rest;
    unsigned char *data = NULL;
    Window w = None;
    if (XGetWindowProperty(display, root, active, 0, 1, False, XA_WINDOW, &type,
                           &format, &count, &rest, &data) == Success &&
        type == XA_WINDOW && format == 32 && count == 1)
        w = *(Window *)data;
    if (data) XFree(data);
    if (!w) return 0;
    XErrorHandler prev = XSetErrorHandler(xerr);
    if (name) {
        XClassHint hint = {0};
        if (XGetClassHint(display, w, &hint)) {
            if (hint.res_class) {
                snprintf(name, capacity, "%s", hint.res_class);
                XFree(hint.res_class);
            }
            if (hint.res_name) XFree(hint.res_name);
        }
    }
    if (checkFull) {
        data = NULL;
        if (XGetWindowProperty(display, w, state, 0, 256, False, XA_ATOM, &type,
                               &format, &count, &rest, &data) == Success &&
            type == XA_ATOM && format == 32) {
            for (unsigned long i=0; i<count; i++)
                if (((Atom *)data)[i] == fullscreen) full = 1;
        }
        if (data) XFree(data);
    }
    XSetErrorHandler(prev);
    return full;
}

static int bind_key(int key) {
    XUngrabKey(display, AnyKey, AnyModifier, root);
    XSync(display, False);
    failed = 0;
    XErrorHandler prev = XSetErrorHandler(xerr);
    for (int i = 0; i < 4; i++) {
        int mod = ControlMask | Mod1Mask | (i & 1 ? LockMask : 0) | (i & 2 ? Mod2Mask : 0);
        KeyCode code = XKeysymToKeycode(display, key == 'M' ? XK_m : XK_j);
        if (!code) {
            failed = 1;
            break;
        }
        XGrabKey(display, code, mod, root, False, GrabModeAsync, GrabModeAsync);
    }
    XSync(display, False);
    XSetErrorHandler(prev);
    if (failed)
        XUngrabKey(display, AnyKey, AnyModifier, root);
    return !failed;
}
static int pet_open(int n) {
    display = XOpenDisplay(NULL);
    if (!display)
        return 0;
    int screen = DefaultScreen(display), evt, err, major, minor;
    root = RootWindow(display, screen);
    char cm[64];
    snprintf(cm, sizeof cm, "_NET_WM_CM_S%d", screen);
    compositor = XInternAtom(display, cm, False);
    // Subscribe before the first owner check so a disconnect cannot fall
    // between checking the selection and starting the listener.
    if (XFixesQueryExtension(display, &evt, &err)) {
        selection_event = evt + XFixesSelectionNotify;
        XFixesSelectSelectionInput(display, root, compositor,
            XFixesSetSelectionOwnerNotifyMask | XFixesSelectionWindowDestroyNotifyMask |
            XFixesSelectionClientCloseNotifyMask);
    }
    if (XGetSelectionOwner(display, compositor) == None || !XShapeQueryExtension(display, &evt, &err) ||
        !XShapeQueryVersion(display, &major, &minor) || (major == 1 && minor < 1))
        return 0;
    XVisualInfo match = {0};
    match.screen = screen;
    match.depth = 32;
    int count = 0;
    Visual *v = NULL;
    XVisualInfo *vis = XGetVisualInfo(display, VisualScreenMask | VisualDepthMask, &match, &count);
    for (int i = 0; i < count; i++) {
        XRenderPictFormat *f = XRenderFindVisualFormat(display, vis[i].visual);
        if (f && f->type == PictTypeDirect && f->direct.alphaMask && f->direct.red == 16 &&
            f->direct.green == 8 && f->direct.blue == 0) {
            v = vis[i].visual;
            break;
        }
    }
    if (vis)
        XFree(vis);
    if (!v)
        return 0;
    map = XCreateColormap(display, root, v, AllocNone);
    XSetWindowAttributes attr = {0};
    attr.colormap = map;
    attr.override_redirect = True;
    panel = XCreateWindow(display, root, 0, 0, n, n, 0, 32, InputOutput, v,
                          CWColormap | CWBorderPixel | CWBackPixel | CWOverrideRedirect, &attr);
    XShapeCombineRectangles(display, panel, ShapeInput, 0, 0, NULL, 0, ShapeSet, Unsorted);
    XSelectInput(display, panel, ExposureMask);
    XStoreName(display, panel, "MiuStep");
    gc = XCreateGC(display, panel, 0, NULL);
    image = XCreateImage(display, v, 32, ZPixmap, 0, NULL, n, n, 32, n * 4);
    if (!image || image->byte_order != LSBFirst || image->bits_per_pixel != 32)
        return 0;
    marker = XCreateWindow(display, root, 0, 0, 13, 13, 0, 32, InputOutput, v,
                           CWColormap | CWBorderPixel | CWBackPixel | CWOverrideRedirect, &attr);
    XShapeCombineRectangles(display, marker, ShapeInput, 0, 0, NULL, 0, ShapeSet, Unsorted);
    XStoreName(display, marker, "MiuStep marker");
    observe_buttons();
    XMapRaised(display, panel);
    return 1;
}
static int mark(int x, int y, int mode) {
    static int last;
    if (!mode) {
        if (last) {
            XUnmapWindow(display, marker);
            last = 0;
            XFlush(display);
        }
        return 0;
    }
    if (XGetSelectionOwner(display, compositor) == None)
        return 0;
    int shape = mode & 3;
    int radius = (mode & 4) ? 9 : 6;
    int offset = shape == 3 ? radius : 0;
    int center = radius + offset;
    int side = 2 * center + 1;
    if (last != mode)
        XResizeWindow(display, marker, side, side);
    XMoveWindow(display, marker, x - center, y - center);
    if (!last)
        XMapRaised(display, marker);
    if (last != mode) {
        XSetForeground(display, gc, 0);
        XFillRectangle(display, marker, gc, 0, 0, side, side);
        for (int i = 0; i < 3; i++) {
            int r = radius - i * (radius / 3);
            XSetForeground(display, gc, shape == 3 ? (i == 1 ? 0xff151119 : 0xffffffff) :
                           i == 0 ? 0xff151119 : (i == 1 ? 0xffffffff : (shape == 1 ? 0xffff8028 : 0)));
            XFillArc(display, marker, gc, center-r, center-r, 2*r+1, 2*r+1, 0, 360*64);
        }
        if (shape == 3) {
            for (int i = 0; i < 4; i++) {
                int x = radius*i, y = (i == 0 || i == 3) ? radius*2/3 : 0;
                XSetForeground(display, gc, 0xffffffff);
                XFillArc(display, marker, gc, x, y, radius, radius, 0, 360*64);
                XSetForeground(display, gc, 0xff151119);
                XFillArc(display, marker, gc, x+1, y+1, radius-2, radius-2, 0, 360*64);
            }
        }
        last = mode;
    }
    XRaiseWindow(display, marker);
    XWindowAttributes a;
    return XGetWindowAttributes(display, marker, &a) && a.map_state == IsViewable;
}
static void pet_resize(int n) {
    XResizeWindow(display, panel, n, n);
    image->width = image->height = n;
    image->bytes_per_line = n * 4;
}
static void pet_visible(int visible) {
    if (visible)
        XMapRaised(display, panel);
    else
        XUnmapWindow(display, panel);
    XFlush(display);
}
// Suspend the render ticker while hidden. A shortcut or compositor
// event wakes the loop immediately. Bound the delay for settings changes.
static void wait_hidden(void) {
    if (XPending(display)) return;
    struct pollfd fd = {ConnectionNumber(display), POLLIN, 0};
    if (poll(&fd, 1, 200) > 0) XPending(display);
}
static int pet_poll(Sample *s, int visible) {
    // wait_hidden or XQueryPointer has already read the pending events.
    // Without selection events retain the synchronous compositor check.
    // mark() independently checks ownership before every heartbeat.
    if (selection_event < 0 && XGetSelectionOwner(display, compositor) == None)
        return -1;
    unsigned int mask;
    Window r, ch;
    int x, y;
    int on_screen = visible && XQueryPointer(display, root, &r, &ch, &s->x, &s->y, &x, &y, &mask);
    s->buttons = s->wheel = s->exposed = 0;
    XEvent e;
    // Drain only events already queued at the query boundary. Coalesce
    // held and transient presses into the same per-frame button mask.
    while (XEventsQueued(display, QueuedAlready)) {
        XNextEvent(display, &e);
        if (e.type == selection_event && XGetSelectionOwner(display, compositor) == None)
            return -1;
        if (e.type == KeyPress)
            command = 1;
        else if (e.type == Expose && e.xexpose.window == panel)
            s->exposed = 1;
        else if (e.type == GenericEvent)
            read_button(&e.xcookie, s);
    }
    if (command) {
        command = 0;
        return 2;
    }
    if (!on_screen)
        return 0;
    s->width = DisplayWidth(display, DefaultScreen(display));
    s->height = DisplayHeight(display, DefaultScreen(display));
    s->buttons |=
        ((mask & Button1Mask) ? 1 : 0) | ((mask & Button3Mask) ? 2 : 0) | ((mask & Button2Mask) ? 4 : 0);
    if (!xi_opcode)
        s->wheel = (mask & Button4Mask) ? 1 : ((mask & Button5Mask) ? -1 : 0);
    return 1;
}
// The sleeping pose only changes four times per second. Keep querying
// the pointer at desktop cadence, but avoid waking the Go scheduler on
// every unchanged sample. The socket can wake us earlier for a button,
// the recovery shortcut, compositor loss or a damaged window.
static int poll_sleeping(Sample *s) {
    Sample old = *s;
    struct pollfd fd = {ConnectionNumber(display), POLLIN, 0};
    struct timespec started, now;
    if (clock_gettime(CLOCK_MONOTONIC, &started))
        return pet_poll(s, 1);
    int elapsed = 0;
    do {
        if (!XPending(display)) {
            int remaining = 250 - elapsed;
            poll(&fd, 1, remaining < 16 ? remaining : 16);
        }
        int status = pet_poll(s, 1);
        if (status != 1 || s->buttons || s->wheel || s->exposed ||
            s->x != old.x || s->y != old.y ||
            s->width != old.width || s->height != old.height)
            return status;
        if (clock_gettime(CLOCK_MONOTONIC, &now))
            break;
        elapsed = 1000 * (now.tv_sec - started.tv_sec) +
                  (now.tv_nsec - started.tv_nsec) / 1000000;
    } while (elapsed < 250);
    return 1;
}

static void pet_draw(void *bytes, int x, int y) {
    int n = image->width;
    static int last_x, last_y, positioned;
    x -= n / 2;
    y -= n / 2;
    if (!positioned || x != last_x || y != last_y) {
        XMoveWindow(display, panel, x, y);
        last_x = x;
        last_y = y;
        positioned = 1;
    }
    // An Expose event forces a full repaint on the following sample.
    if (!bytes) {
        XFlush(display);
        return;
    }
    image->data = bytes;
    XPutImage(display, panel, gc, image, 0, 0, 0, 0, n, n);
    image->data = NULL;
    XFlush(display);
}
static void pet_close(void) {
    XDestroyImage(image);
    XFreeGC(display, gc);
    XDestroyWindow(display, panel);
    XFreeColormap(display, map);
    XCloseDisplay(display);
}
