// Input and window-state probe for tests/x11.sh. The shell supplies completed clicks
// on its private Xvfb display before allowing each sample to be taken.
#include "../cmd/miustep/overlay_x11.h"
#include <string.h>

int main(void) {
    if (!pet_open(96))
        return 1;
    // A static pet may go for minutes without a new pose. Check that
    // damage to its window requests one repaint, not a continuous loop.
    Sample exposed = {0};
    XClearArea(display, panel, 0, 0, 0, 0, True);
    XSync(display, False);
    if (pet_poll(&exposed, 1) != 1 || !exposed.exposed ||
        pet_poll(&exposed, 1) != 1 || exposed.exposed) {
        fprintf(stderr, "Incorrect expose handling\n");
        return 1;
    }
    // This display has no window manager. Publish the two EWMH properties
    // explicitly so a title or a partial match cannot pass as an app class.
    Atom active = XInternAtom(display, "_NET_ACTIVE_WINDOW", False);
    Atom state = XInternAtom(display, "_NET_WM_STATE", False);
    Atom full = XInternAtom(display, "_NET_WM_STATE_FULLSCREEN", False);
    XClassHint hint = {"test", "MiuDemo"};
    XSetClassHint(display, panel, &hint);
    XChangeProperty(display, root, active, XA_WINDOW, 32, PropModeReplace, (unsigned char *)&panel, 1);
    XChangeProperty(display, panel, state, XA_ATOM, 32, PropModeReplace, (unsigned char *)&full, 1);
    char name[64] = {0};
    if (!active_app(name, sizeof(name), 1) || strcmp(name, "MiuDemo") || active_app(NULL, 0, 0))
        return 1;
    XDeleteProperty(display, root, active);
    if (active_app(NULL, 0, 1))
        return 1;
    puts("ready");
    fflush(stdout);
    for (int i = 1; i <= 7; i++) {
        int button = i == 1 ? 1 : i == 2 ? 4 : i == 3 ? 2 : 0;
        int wheel = i < 4 ? 0 : i % 2 ? -1 : 1;
        Sample s = {0};
        if (getchar() != '\n')
            return 1;
        XSync(display, False);
        if (poll_sleeping(&s) != 1 || s.buttons != button || s.wheel != wheel) {
            fprintf(stderr, "Missed button %d: got buttons=%d wheel=%d\n", i, s.buttons, s.wheel);
            return 1;
        }
        if (pet_poll(&s, 1) != 1 || s.buttons || s.wheel) {
            fprintf(stderr, "Repeated button %d\n", i);
            return 1;
        }
        puts("ok");
        fflush(stdout);
    }
    pet_close();
    return 0;
}
