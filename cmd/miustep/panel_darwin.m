#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>
#import <QuartzCore/QuartzCore.h>
#import "_cgo_export.h"

static NSPanel *pet, *marker;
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
    if (!mode) {
        if (marker.visible)
            [marker orderOut:nil];
        return 0;
    }
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    [marker setFrameOrigin:NSMakePoint(x - 12, y - 12)];
    CALayer *rim=marker.contentView.layer.sublayers.firstObject;
    CALayer *dot = rim.sublayers.firstObject;
    marker.contentView.layer.sublayers.lastObject.hidden = mode != 3;
    rim.borderColor = (mode == 3 ? NSColor.whiteColor : NSColor.blackColor).CGColor;
    dot.borderColor = (mode == 3 ? NSColor.blackColor : NSColor.whiteColor).CGColor;
    dot.backgroundColor = (mode == 1 ? NSColor.systemOrangeColor : (mode == 3 ? NSColor.whiteColor : NSColor.clearColor)).CGColor;
    [CATransaction commit];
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

void present(void *pixels, int n, double x, double y, int points) {
    width = points;
    // Copy before returning to Go. Core Animation can display the preceding frame asynchronously.
    NSData *copy = [NSData dataWithBytes:pixels length:n * n * 4];
    CGDataProviderRef provider = CGDataProviderCreateWithCFData((__bridge CFDataRef)copy);
    CGImageRef frame = CGImageCreate(n, n, 8, 32, n * 4, colors,
                                     kCGImageAlphaPremultipliedFirst | kCGBitmapByteOrder32Little, provider,
                                     NULL, false, kCGRenderingIntentDefault);
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    // Align the backing image to physical pixels, including half-point
    // steps on Retina displays. Do not quantize the click marker.
    CGFloat scale = (CGFloat)n / width;
    [pet setFrame:NSMakeRect(round((x - width * .5) * scale) / scale,
                             round((-y - width * .5) * scale) / scale, width, width) display:NO];
    pet.contentView.layer.contentsScale = scale;
    pet.contentView.layer.contents = (__bridge id)frame;
    [CATransaction commit];
    CGImageRelease(frame);
    CGDataProviderRelease(provider);
}
@interface Keeper : NSObject <NSApplicationDelegate, NSMenuDelegate>
@property(strong) NSStatusItem *status;
@property(strong) id monitor;
@property(strong) CADisplayLink *link API_AVAILABLE(macos(14.0));
@property NSTimeInterval lastTick;
@end
static NSArray<NSString *> *menuTitles(void) {
    if (useVietnamese()) return
        @[ @"Thiết lập…", @"Ẩn / hiện thú cưng", @"Tắt âm thanh", @"Trả lại mũi tên",
           @"Japanese Bobtail", @"Shiba Inu", @"Thỏ tai dài", @"Mèo lông ngắn", @"Golden Retriever", @"Storm", @"Thoát MiuStep" ];
    return @[@"Settings…", @"Show or hide pet", @"Mute", @"Restore pointer",
             @"Japanese Bobtail", @"Shiba Inu", @"Rabbit", @"Domestic Shorthair",
             @"Golden Retriever", @"Storm", @"Quit MiuStep"];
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
    pet.opaque = NO;
    pet.hasShadow = NO;
    pet.backgroundColor = NSColor.clearColor;
    pet.ignoresMouseEvents = YES;
    pet.hidesOnDeactivate = NO;
    pet.level = NSStatusWindowLevel;
    pet.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces |
                             NSWindowCollectionBehaviorFullScreenAuxiliary |
                             NSWindowCollectionBehaviorIgnoresCycle;
    pet.contentView.wantsLayer = YES;
    [pet orderFrontRegardless];
    self.status = [NSStatusBar.systemStatusBar statusItemWithLength:NSVariableStatusItemLength];
    self.status.button.title = @"Miu";
    NSMenu *menu = [NSMenu new];
    self.status.menu = menu;
    menu.delegate = self;
    NSArray *items = menuTitles();
    int tags[] = {2, 1, 3, 4, 10, 11, 12, 13, 14, 15, 5};
    for (int i = 0; i < items.count; i++) {
        if (i == 4 || i == 10) [menu addItem:NSMenuItem.separatorItem];
        NSMenuItem *it = [menu addItemWithTitle:items[i] action:@selector(choose:) keyEquivalent:@""];
        it.tag = tags[i];
        it.target = self;
    }
    marker = [[NSPanel alloc] initWithContentRect:NSMakeRect(0, 0, 24, 24)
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
    edge.frame = CGRectMake(6,6,12,12);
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
    toes.frame = CGRectMake(0,0,24,24);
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
    self.monitor =
        [NSEvent addGlobalMonitorForEventsMatchingMask:NSEventMaskScrollWheel | NSEventMaskLeftMouseDown |
                                                       NSEventMaskRightMouseDown | NSEventMaskOtherMouseDown
                                               handler:^(NSEvent *e) {
                                                 if (e.type == NSEventTypeScrollWheel) {
                                                     if (e.momentumPhase == NSEventPhaseNone)
                                                         wheel = e.scrollingDeltaY;
                                                 } else if (e.buttonNumber < 3)
                                                     taps |= 1 << e.buttonNumber;
                                               }];
    if (@available(macOS 14.0, *))
        [self follow:NSScreen.mainScreen];
    // Keep menu actions and recovery live if the display stops scheduling frames.
    NSTimer *timer = [NSTimer
        timerWithTimeInterval:1. / 60
                      repeats:YES
                        block:^(NSTimer *timer) {
                          if (@available(macOS 14.0, *)) {
                              if (self.link && NSProcessInfo.processInfo.systemUptime - self.lastTick < .06)
                                  return;
                          }
                          [self refresh:nil];
                        }];
    [NSRunLoop.mainRunLoop addTimer:timer forMode:NSRunLoopCommonModes];
}
- (void)follow:(NSScreen *)screen API_AVAILABLE(macos(14.0)) {
    [self.link invalidate];
    self.link = [screen displayLinkWithTarget:self selector:@selector(refresh:)];
    self.link.preferredFrameRateRange = CAFrameRateRangeMake(30, 120, 120);
    [self.link addToRunLoop:NSRunLoop.mainRunLoop forMode:NSRunLoopCommonModes];
}
- (void)refresh:(id)sender {
    self.lastTick = NSProcessInfo.processInfo.systemUptime;
    NSPoint p = NSEvent.mouseLocation;
    NSScreen *screen = NSScreen.screens.firstObject;
    for (NSScreen *s in NSScreen.screens)
        if (NSPointInRect(p, s.frame)) {
            screen = s;
            break;
        }
    if (!screen) {
        menuAction(4);
        return;
    }
    if (@available(macOS 14.0, *)) {
        static CGDirectDisplayID current;
        CGDirectDisplayID next = [screen.deviceDescription[@"NSScreenNumber"] unsignedIntValue];
        if (current != next || !self.link) {
            current = next;
            [self follow:screen];
        }
    }
    NSRect r = screen.frame;
    int done = tick(p.x, -p.y, NSMinX(r), -NSMaxY(r), NSMaxX(r), -NSMinY(r), screen.backingScaleFactor,
                    (int)(NSEvent.pressedMouseButtons & 7) | taps, wheel);
    wheel = 0;
    taps = 0;
    if (done == 1)
        [NSApp terminate:nil];
    if (done == 2 && pet.visible)
        [pet orderOut:nil];
    if (!done && !pet.visible)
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
