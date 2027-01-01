#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>
#import <IOKit/ps/IOPowerSources.h>
#import <IOKit/ps/IOPSKeys.h>
#import <QuartzCore/QuartzCore.h>
#import "_cgo_export.h"

static NSPanel *pet, *marker;
static CALayer *sprite;
static EventHotKeyRef shortcut;
static OSStatus pressed(EventHandlerCallRef next, EventRef event, void *ctx) {
    menuAction(1);
    return noErr;
}
int bindKey(int k) {
    if (shortcut) {
        UnregisterEventHotKey(shortcut);
        shortcut = NULL;
    }
    EventHotKeyID ident = {'MiuS', 1};
    return RegisterEventHotKey(k == 'M' ? kVK_ANSI_M : kVK_ANSI_J, controlKey | optionKey, ident,
                               GetApplicationEventTarget(), 0, &shortcut) == noErr;
}
int updateMarker(double x, double y, int mode) {
    static int previousMode;
    if (!mode) {
        previousMode = 0;
        if (marker.visible)
            [marker orderOut:nil];
        return 0;
    }
    NSPoint target = NSMakePoint(x - 18, y - 18);
    if (!NSEqualPoints(marker.frame.origin, target))
        [marker setFrameOrigin:target];
    if (mode != previousMode) {
        previousMode = mode;
        [CATransaction begin];
        [CATransaction setDisableActions:YES];
        CALayer *rim = marker.contentView.layer.sublayers.firstObject;
        CALayer *dot = rim.sublayers.firstObject;
        CALayer *toes = marker.contentView.layer.sublayers.lastObject;
        CGFloat scale = (mode & 4) ? 1.5 : 1;
        rim.affineTransform = toes.affineTransform = CGAffineTransformMakeScale(scale, scale);
        mode &= 3;
        toes.hidden = mode != 3;
        rim.borderColor = (mode == 3 ? NSColor.whiteColor : NSColor.blackColor).CGColor;
        dot.borderColor = (mode == 3 ? NSColor.blackColor : NSColor.whiteColor).CGColor;
        dot.backgroundColor = (mode == 1 ? NSColor.systemOrangeColor : (mode == 3 ? NSColor.whiteColor : NSColor.clearColor)).CGColor;
        [CATransaction commit];
    }
    if (!marker.visible) {
        [marker orderFrontRegardless];
        [marker displayIfNeeded];
        [CATransaction flush];
    }
    return marker.visible && pet.visible && marker.screen &&
           (marker.occlusionState & NSWindowOcclusionStateVisible);
}
static int width;
static double wheel;
static int taps;
static CGColorSpaceRef colors;

int activeApp(char *name, int capacity, int checkFull) {
    if (name) {
        NSString *app = NSWorkspace.sharedWorkspace.frontmostApplication.localizedName;
        if (![app getCString:name maxLength:capacity encoding:NSUTF8StringEncoding]) name[0]=0;
    }
    return checkFull && (NSApp.currentSystemPresentationOptions & NSApplicationPresentationFullScreen) != 0;
}

int batteryPower(void) {
    CFTypeRef info = IOPSCopyPowerSourcesInfo();
    if (!info) return 0;
    CFStringRef source = IOPSGetProvidingPowerSourceType(info);
    int battery = source && CFEqual(source, CFSTR(kIOPSBatteryPowerValue));
    CFRelease(info);
    return battery;
}

void present(void *pixels, int n, double x, double y, int points, int reuse) {
    width = points;
    CGImageRef frame = NULL;
    CGDataProviderRef provider = NULL;
    if (!reuse || !sprite.contents || sprite.contentsScale != (CGFloat)n / width) {
        // Copy before returning to Go. Core Animation can display the preceding frame asynchronously.
        NSData *copy = [NSData dataWithBytes:pixels length:n * n * 4];
        provider = CGDataProviderCreateWithCFData((__bridge CFDataRef)copy);
        frame = CGImageCreate(n, n, 8, 32, n * 4, colors,
                                         kCGImageAlphaPremultipliedFirst | kCGBitmapByteOrder32Little, provider,
                                         NULL, false, kCGRenderingIntentDefault);
    }
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    // Align the backing image to physical pixels, including half-point
    // steps on Retina displays. Do not quantize the click marker.
    CGFloat scale = (CGFloat)n / width;
    NSRect target = NSMakeRect(round((x - width * .5) * scale) / scale,
                               round((-y - width * .5) * scale) / scale, width, width);
    // Move the image inside a small transparent margin. Only ask
    // WindowServer to reposition the panel when the pet leaves it.
    NSRect outer = NSInsetRect(target, -24, -24);
    if (!NSEqualSizes(outer.size, pet.frame.size) || sprite.contentsScale != scale)
        [pet setFrame:outer display:NO];
    else if (!NSContainsRect(pet.frame, target))
        [pet setFrameOrigin:outer.origin];
    NSRect local = NSOffsetRect(target, -NSMinX(pet.frame), -NSMinY(pet.frame));
    if (!NSEqualRects(local, sprite.frame)) sprite.frame = local;
    if (sprite.contentsScale != scale) sprite.contentsScale = scale;
    if (frame) sprite.contents = (__bridge id)frame;
    [CATransaction commit];
    if (frame) CGImageRelease(frame);
    if (provider) CGDataProviderRelease(provider);
}
@interface Keeper : NSObject <NSApplicationDelegate, NSMenuDelegate>
@property(strong) NSStatusItem *status;
@property(strong) id monitor;
@property(strong) CADisplayLink *link API_AVAILABLE(macos(14.0));
@property(strong) NSTimer *timer;
@property(strong) id motionMonitor;
@property(strong) id localMonitor;
@property(strong) NSScreen *screen;
@property NSTimeInterval lastDisplay;
@property int state;
- (void)refresh:(id)sender;
@end
static NSArray<NSString *> *menuTitles(void) {
    if (useVietnamese()) return
        @[ @"Thiết lập…", @"Ẩn / hiện thú cưng", @"Tắt âm thanh", @"Trả lại mũi tên", @"Ẩn trong 15 phút",
           @"Japanese Bobtail", @"Shiba Inu", @"Thỏ tai dài", @"Mèo lông ngắn", @"Golden Retriever", @"Storm", @"Thoát MiuStep" ];
    return @[@"Settings…", @"Show or hide pet", @"Mute", @"Restore pointer", @"Hide for 15 minutes",
             @"Japanese Bobtail", @"Shiba Inu", @"Rabbit", @"Domestic Shorthair",
             @"Golden Retriever", @"Storm", @"Quit MiuStep"];
}
void requestRefresh(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        Keeper *keeper = (Keeper *)NSApp.delegate;
        if ([keeper isKindOfClass:Keeper.class]) [keeper refresh:nil];
    });
}
@implementation Keeper
- (void)menuWillOpen:(NSMenu *)menu {
    NSArray *items = menuTitles();
    NSUInteger index = 0;
    int active = selectedPet();
    for (NSMenuItem *item in menu.itemArray) {
        if (item.isSeparatorItem) continue;
        item.title = items[index++];
        if (item.tag >= 10)
            item.state = item.tag == active + 10 ? NSControlStateValueOn : NSControlStateValueOff;
    }
}
- (void)choose:(NSMenuItem *)item {
    menuAction((int)item.tag);
}
- (void)restore:(NSNotification *)note {
    menuAction(4);
    self.screen = nil;
}
- (void)applicationWillTerminate:(NSNotification *)note {
    menuAction(5);
}
- (BOOL)applicationShouldHandleReopen:(NSApplication *)app hasVisibleWindows:(BOOL)visible {
    menuAction(2);
    return YES;
}
- (void)applicationDidFinishLaunching:(NSNotification *)note {
    colors = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
    EventTypeSpec event = {kEventClassKeyboard, kEventHotKeyPressed};
    InstallApplicationEventHandler(pressed, 1, &event, NULL, NULL);
    NSNotificationCenter *workspace = NSWorkspace.sharedWorkspace.notificationCenter;
    for (NSString *name in @[
             NSWorkspaceWillSleepNotification, NSWorkspaceScreensDidSleepNotification,
             NSWorkspaceSessionDidResignActiveNotification, NSWorkspaceActiveSpaceDidChangeNotification
         ])
        [workspace addObserver:self selector:@selector(restore:) name:name object:nil];
    [NSNotificationCenter.defaultCenter addObserver:self
                                           selector:@selector(restore:)
                                               name:NSApplicationDidChangeScreenParametersNotification
                                             object:nil];
    pet =
        [[NSPanel alloc] initWithContentRect:NSMakeRect(0, 0, width, width)
                                   styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel
                                     backing:NSBackingStoreBuffered
                                       defer:NO];
    // Match the generated image profile so Core Animation can use the
    // BGRA samples directly. WindowServer handles the destination display.
    pet.colorSpace = NSColorSpace.sRGBColorSpace;
    pet.opaque = NO;
    pet.hasShadow = NO;
    pet.backgroundColor = NSColor.clearColor;
    pet.ignoresMouseEvents = YES;
    pet.hidesOnDeactivate = NO;
    pet.level = NSStatusWindowLevel;
    pet.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces |
                             NSWindowCollectionBehaviorFullScreenAuxiliary |
                             NSWindowCollectionBehaviorIgnoresCycle;
    pet.contentView.layer = [CALayer layer];
    pet.contentView.wantsLayer = YES;
    sprite = [CALayer layer];
    [pet.contentView.layer addSublayer:sprite];
    [pet orderFrontRegardless];
    self.status = [NSStatusBar.systemStatusBar statusItemWithLength:NSVariableStatusItemLength];
    self.status.button.title = @"Miu";
    NSMenu *menu = [NSMenu new];
    self.status.menu = menu;
    menu.delegate = self;
    NSArray *items = menuTitles();
    int tags[] = {2, 1, 3, 4, 6, 10, 11, 12, 13, 14, 15, 5};
    for (int i = 0; i < items.count; i++) {
        if (i == 5 || i == 11) [menu addItem:NSMenuItem.separatorItem];
        NSMenuItem *it = [menu addItemWithTitle:items[i] action:@selector(choose:) keyEquivalent:@""];
        it.tag = tags[i];
        it.target = self;
    }
    marker = [[NSPanel alloc] initWithContentRect:NSMakeRect(0, 0, 36, 36)
                                        styleMask:pet.styleMask
                                          backing:NSBackingStoreBuffered
                                            defer:NO];
    marker.opaque = NO;
    marker.hasShadow = NO;
    marker.backgroundColor = NSColor.clearColor;
    marker.ignoresMouseEvents = YES;
    marker.hidesOnDeactivate = NO;
    marker.level = NSStatusWindowLevel + 1;
    marker.collectionBehavior = pet.collectionBehavior;
    marker.contentView.wantsLayer = YES;
    CALayer *edge = [CALayer layer];
    edge.frame = CGRectMake(12,12,12,12);
    [marker.contentView.layer addSublayer:edge];
    edge.cornerRadius = 6;
    edge.borderWidth = 2;
    edge.borderColor = NSColor.blackColor.CGColor;
    CALayer *dot = [CALayer layer];
    dot.frame = CGRectMake(2, 2, 8, 8);
    dot.cornerRadius = 4;
    dot.borderWidth = 2;
    dot.borderColor = NSColor.whiteColor.CGColor;
    [edge addSublayer:dot];
    CALayer *toes = [CALayer layer];
    toes.frame = CGRectMake(6,6,24,24);
    [marker.contentView.layer addSublayer:toes];
    for (int i=0;i<4;i++) {
        CALayer *pad=[CALayer layer];
        pad.frame=CGRectMake(5.8*i+.3, (i==0||i==3) ? 14 : 18, 5.6, 6);
        pad.cornerRadius=2.8;
        pad.backgroundColor=NSColor.blackColor.CGColor;
        pad.borderColor=NSColor.whiteColor.CGColor;
        pad.borderWidth=1;
        [toes addSublayer:pad];
    }
    [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(powerChanged:)
            name:NSProcessInfoPowerStateDidChangeNotification object:nil];
    __weak Keeper *owner = self;
    self.monitor =
        [NSEvent addGlobalMonitorForEventsMatchingMask:NSEventMaskScrollWheel | NSEventMaskLeftMouseDown |
                                                       NSEventMaskRightMouseDown | NSEventMaskOtherMouseDown
                                               handler:^(NSEvent *e) {
                                                 if (owner.state == MiuHidden) return;
                                                 if (e.type == NSEventTypeScrollWheel) {
                                                     if (e.momentumPhase == NSEventPhaseNone)
                                                         wheel = e.scrollingDeltaY;
                                                 } else if (e.buttonNumber < 3)
                                                     taps |= 1 << e.buttonNumber;
                                                 [owner wake];
                                               }];
    [self refresh:nil];
}
- (void)powerChanged:(NSNotification *)note {
    if (@available(macOS 14.0, *)) {
        float cap = NSProcessInfo.processInfo.lowPowerModeEnabled ? 60 : 120;
        self.link.preferredFrameRateRange = CAFrameRateRangeMake(30, cap, cap);
    }
}
- (void)wake {
    // Leave the event handler before removing its monitor.
    if (self.state == MiuRest || self.state == MiuNap) {
        dispatch_async(dispatch_get_main_queue(), ^{
            if (self.state == MiuRest || self.state == MiuNap) [self refresh:nil];
        });
    }
}
- (void)watchMovement:(BOOL)watch {
    if (!watch) {
        if (self.motionMonitor) [NSEvent removeMonitor:self.motionMonitor];
        if (self.localMonitor) [NSEvent removeMonitor:self.localMonitor];
        self.motionMonitor = self.localMonitor = nil;
        return;
    }
    if (self.motionMonitor || self.localMonitor) return;
    // Listen only until the first movement. Held buttons and scrolling
    // also wake the animation through the existing input monitor.
    __weak Keeper *owner = self;
    NSEventMask moves = NSEventMaskMouseMoved | NSEventMaskLeftMouseDragged |
                        NSEventMaskRightMouseDragged | NSEventMaskOtherMouseDragged;
    self.motionMonitor = [NSEvent addGlobalMonitorForEventsMatchingMask:moves
                                    handler:^(NSEvent *event) { [owner wake]; }];
    self.localMonitor = [NSEvent addLocalMonitorForEventsMatchingMask:moves | NSEventMaskScrollWheel |
                             NSEventMaskLeftMouseDown | NSEventMaskRightMouseDown | NSEventMaskOtherMouseDown
                                    handler:^NSEvent *(NSEvent *event) {
                                        [owner wake];
                                        return event;
                                    }];
}
- (void)schedule:(int)state {
    if (self.state != state) {
        self.state = state;
        [self watchMovement:state == MiuRest || state == MiuNap];
        if (@available(macOS 14.0, *)) self.link.paused = state != MiuActive;
    }
    // The timer is the only clock on Ventura. With a healthy display
    // link it just watches for stalls, reverting to 60 Hz on a missed beat.
    double hz = 60;
    if (state == MiuHidden) hz = 4;
    else if (state == MiuNap && self.motionMonitor) hz = 4;
    else if (state == MiuRest || state == MiuNap) hz = 24;
    else if (@available(macOS 14.0, *)) {
        if (self.link && CACurrentMediaTime() - self.lastDisplay < .06) hz = 16;
    }
    if (self.timer && self.timer.timeInterval == 1. / hz) return;
    [self.timer invalidate];
    __weak Keeper *owner = self;
    self.timer = [NSTimer timerWithTimeInterval:1. / hz repeats:YES block:^(NSTimer *timer) {
        Keeper *keeper = owner;
        if (keeper.state == MiuActive && CACurrentMediaTime() - keeper.lastDisplay < .06) return;
        [keeper refresh:nil];
    }];
    [NSRunLoop.mainRunLoop addTimer:self.timer forMode:NSRunLoopCommonModes];
}
- (void)refresh:(id)sender {
    if (sender) {
        if (self.state != MiuActive) return;
        self.lastDisplay = CACurrentMediaTime();
    }
    NSPoint p = NSEvent.mouseLocation;
    NSScreen *screen = self.screen;
    if (!screen || !NSPointInRect(p, screen.frame)) {
        NSArray<NSScreen *> *screens = NSScreen.screens;
        screen = screens.firstObject;
        for (NSScreen *s in screens)
            if (NSPointInRect(p, s.frame)) {
                screen = s;
                break;
            }
        if (!screen) {
            menuAction(4);
            // A display can vanish during sleep or hot unplug. Still service
            // shutdown and the timeout without presenting a synthetic frame.
            if (tick(0,0,0,0,0,0,0,0,0) == MiuQuit) [NSApp terminate:nil];
            [self schedule:MiuHidden];
            return;
        }
        self.screen = screen;
        if (@available(macOS 14.0, *)) {
            [self.link invalidate];
            self.link = [screen displayLinkWithTarget:self selector:@selector(refresh:)];
            self.link.paused = self.state != MiuActive;
            [self powerChanged:nil];
            [self.link addToRunLoop:NSRunLoop.mainRunLoop forMode:NSRunLoopCommonModes];
        }
    }
    NSRect r = screen.frame;
    int done = tick(p.x, -p.y, NSMinX(r), -NSMaxY(r), NSMaxX(r), -NSMinY(r), screen.backingScaleFactor,
                    (int)(NSEvent.pressedMouseButtons & 7) | taps, wheel);
    wheel = 0;
    taps = 0;
    if (done == MiuQuit) {
        [NSApp terminate:nil];
        return;
    }
    [self schedule:done];
    if (done == MiuHidden && pet.visible)
        [pet orderOut:nil];
    if (done != MiuHidden && !pet.visible)
        [pet orderFrontRegardless];
}
@end
void launchPet(int w) {
    @autoreleasepool {
        width = w;
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
        __attribute__((objc_precise_lifetime)) Keeper *keeper = [Keeper new];
        NSApp.delegate = keeper;
        [NSApp run];
        (void)keeper;
    }
}
