#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import "_cgo_export.h"

// Keep WebKit state private to the settings window. Dropping the web view
// on close stops previews and frees its process while the pet stays up.
@interface Preferences : NSObject <NSWindowDelegate, WKUIDelegate>
@property(strong) NSWindow *window;
@end

@implementation Preferences
- (void)windowWillClose:(NSNotification *)note {
    self.window.contentView = nil;
    self.window = nil;
}
- (void)webView:(WKWebView *)webView
    runJavaScriptConfirmPanelWithMessage:(NSString *)message
                        initiatedByFrame:(WKFrameInfo *)frame
                       completionHandler:(void (^)(BOOL))completion {
    NSAlert *alert = [NSAlert new];
    alert.messageText = message;
    [alert addButtonWithTitle:useVietnamese() ? @"Tiếp tục" : @"Continue"];
    [alert addButtonWithTitle:useVietnamese() ? @"Hủy" : @"Cancel"];
    [alert beginSheetModalForWindow:self.window
                  completionHandler:^(NSModalResponse response) {
                    completion(response == NSAlertFirstButtonReturn);
                  }];
}
- (void)show:(NSURL *)url {
    if (!self.window) {
        NSRect bounds = NSScreen.mainScreen.visibleFrame;
        NSRect rect = NSMakeRect(0, 0, MIN(994, bounds.size.width - 24), MIN(698, bounds.size.height - 60));
        self.window =
            [[NSWindow alloc] initWithContentRect:rect
                                        styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                                                  NSWindowStyleMaskResizable | NSWindowStyleMaskMiniaturizable
                                          backing:NSBackingStoreBuffered
                                            defer:NO];
        self.window.title = @"MiuStep";
        self.window.delegate = self;
        self.window.releasedWhenClosed = NO;
        self.window.minSize = NSMakeSize(360, 420);
        [self.window center];
        WKWebViewConfiguration *config = [WKWebViewConfiguration new];
        config.websiteDataStore = WKWebsiteDataStore.nonPersistentDataStore;
        WKWebView *view = [[WKWebView alloc] initWithFrame:rect configuration:config];
        view.UIDelegate = self;
        self.window.contentView = view;
        [view loadRequest:[NSURLRequest requestWithURL:url]];
#ifdef MIU_UI_CHECK
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 2 * NSEC_PER_SEC), dispatch_get_main_queue(), ^{
          [view takeSnapshotWithConfiguration:nil
                            completionHandler:^(NSImage *image, NSError *error) {
                              NSBitmapImageRep *bitmap =
                                  [NSBitmapImageRep imageRepWithData:image.TIFFRepresentation];
                              [[bitmap representationUsingType:NSBitmapImageFileTypePNG
                                                    properties:@{}] writeToFile:@"dist/webkit.png"
                                                                     atomically:YES];
                            }];
        });
#endif
    }
    [self.window makeKeyAndOrderFront:nil];
    [NSApp activateIgnoringOtherApps:YES];
}
@end

void openPreferences(const char *address) {
    @autoreleasepool {
        NSURL *url = [NSURL URLWithString:[NSString stringWithUTF8String:address]];
        dispatch_async(dispatch_get_main_queue(), ^{
          static Preferences *ui;
          if (!ui)
              ui = [Preferences new];
          [ui show:url];
        });
    }
}
