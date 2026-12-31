#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/extensions/shape.h>
#include <X11/extensions/Xrender.h>
#include <stdio.h>
#include <X11/extensions/Xfixes.h>
#include <X11/keysym.h>
static Window marker;
static Atom compositor;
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
    int x, y, width, height, buttons, wheel;
} Sample;
static Display *display;
static Window root, panel;
static XImage *image;
static GC gc;
static Colormap map;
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
    XStoreName(display, panel, "MiuStep");
    gc = XCreateGC(display, panel, 0, NULL);
    image = XCreateImage(display, v, 32, ZPixmap, 0, NULL, n, n, 32, n * 4);
    if (!image || image->byte_order != LSBFirst || image->bits_per_pixel != 32)
        return 0;
    marker = XCreateWindow(display, root, 0, 0, 13, 13, 0, 32, InputOutput, v,
                           CWColormap | CWBorderPixel | CWBackPixel | CWOverrideRedirect, &attr);
    XShapeCombineRectangles(display, marker, ShapeInput, 0, 0, NULL, 0, ShapeSet, Unsorted);
    XStoreName(display, marker, "MiuStep marker");
    XMapRaised(display, panel);
    return 1;
}
static int mark(int x, int y, int mode) {
    static int last;
    if (!mode) {
        if (last)
            XUnmapWindow(display, marker);
        last = 0;
        XFlush(display);
        return 0;
    }
    if (XGetSelectionOwner(display, compositor) == None)
        return 0;
    int offset = mode == 3 ? 6 : 0;
    if ((last == 3) != (mode == 3) || !last)
        XResizeWindow(display, marker, 13+2*offset, 13+2*offset);
    XMoveWindow(display, marker, x - 6-offset, y - 6-offset);
    if (!last)
        XMapRaised(display, marker);
    if (last != mode) {
        XSetForeground(display, gc, 0);
        XFillRectangle(display, marker, gc, 0, 0, 25, 25);
        for (int i = 0; i < 3; i++) {
            XSetForeground(display, gc, mode==3 ? (i==1 ? 0xff151119 : 0xffffffff) :
                           i == 0 ? 0xff151119 : (i == 1 ? 0xffffffff : (mode == 1 ? 0xffff8028 : 0)));
            XFillArc(display, marker, gc, offset+i * 2, offset+i * 2, 13 - 4 * i, 13 - 4 * i, 0, 360 * 64);
        }
        if(mode==3){
            for(int i=0;i<4;i++){
                int x=6*i, y=(i==0||i==3)?4:0;
                XSetForeground(display,gc,0xffffffff);
                XFillArc(display,marker,gc,x,y,6,6,0,360*64);
                XSetForeground(display,gc,0xff151119);
                XFillArc(display,marker,gc,x+1,y+1,4,4,0,360*64);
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
static int pet_poll(Sample *s) {
    XEvent e;
    while (XPending(display)) {
        XNextEvent(display, &e);
        if (e.type == KeyPress)
            command = 1;
    }
    if (command) {
        command = 0;
        return 2;
    }
    if (XGetSelectionOwner(display, compositor) == None)
        return -1;
    unsigned int mask;
    Window r, ch;
    int x, y;
    if (!XQueryPointer(display, root, &r, &ch, &s->x, &s->y, &x, &y, &mask))
        return 0;
    s->width = DisplayWidth(display, DefaultScreen(display));
    s->height = DisplayHeight(display, DefaultScreen(display));
    s->buttons =
        ((mask & Button1Mask) ? 1 : 0) | ((mask & Button3Mask) ? 2 : 0) | ((mask & Button2Mask) ? 4 : 0);
    s->wheel = (mask & Button4Mask) ? 1 : ((mask & Button5Mask) ? -1 : 0);
    return 1;
}
static void pet_draw(void *bytes, int x, int y) {
    int n = image->width;
    XMoveWindow(display, panel, x - n / 2, y - n / 2);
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
