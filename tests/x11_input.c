// Read-only probe for tests/x11.sh. The shell supplies completed clicks
// on its private Xvfb display before allowing each sample to be taken.
#include "../cmd/miustep/overlay_x11.h"

int main(void) {
    if (!pet_open(96))
        return 1;
    XSync(display, False);
    puts("ready");
    fflush(stdout);
    for (int i = 1; i <= 7; i++) {
        int button = i == 1 ? 1 : i == 2 ? 4 : i == 3 ? 2 : 0;
        int wheel = i < 4 ? 0 : i % 2 ? -1 : 1;
        Sample s = {0};
        if (getchar() != '\n')
            return 1;
        XSync(display, False);
        if (pet_poll(&s) != 1 || s.buttons != button || s.wheel != wheel) {
            fprintf(stderr, "Missed button %d: got buttons=%d wheel=%d\n", i, s.buttons, s.wheel);
            return 1;
        }
        if (pet_poll(&s) != 1 || s.buttons || s.wheel) {
            fprintf(stderr, "Repeated button %d\n", i);
            return 1;
        }
        puts("ok");
        fflush(stdout);
    }
    pet_close();
    return 0;
}
