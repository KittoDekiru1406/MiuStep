#import <AVFoundation/AVFoundation.h>

// All completion paths use the same main-queue gate. Cancellation is
// successful even if it wins the race with the initial play request.
@interface MiuCue : NSObject <AVAudioPlayerDelegate>
@property(strong) AVAudioPlayer *player;
@property(strong) dispatch_semaphore_t done;
@property BOOL finished;
@property BOOL success;
@end
@implementation MiuCue
- (void)finish:(BOOL)success {
    if (self.finished) return;
    self.finished = YES;
    self.success = success;
    self.player.delegate = nil;
    [self.player stop];
    dispatch_semaphore_signal(self.done);
}
- (void)audioPlayerDidFinishPlaying:(AVAudioPlayer *)player successfully:(BOOL)flag {
    dispatch_async(dispatch_get_main_queue(), ^{ [self finish:flag]; });
}
- (void)audioPlayerDecodeErrorDidOccur:(AVAudioPlayer *)player error:(NSError *)error {
    dispatch_async(dispatch_get_main_queue(), ^{ [self finish:NO]; });
}
@end

void *cueCreate(const void *bytes, int len) {
    @autoreleasepool {
        MiuCue *cue = [MiuCue new];
        NSData *data = [NSData dataWithBytes:bytes length:len];
        cue.player = [[AVAudioPlayer alloc] initWithData:data error:NULL];
        if (!cue.player) return NULL;
        cue.done = dispatch_semaphore_create(0);
        return (__bridge_retained void *)cue;
    }
}
int cuePlayAndWait(void *token) {
    @autoreleasepool {
        MiuCue *cue = (__bridge MiuCue *)token;
        dispatch_async(dispatch_get_main_queue(), ^{
            if (cue.finished) return;
            cue.player.delegate = cue;
            if (![cue.player play]) [cue finish:NO];
        });
        // A lost device must not occupy the voice indefinitely.
        if (dispatch_semaphore_wait(cue.done, dispatch_time(DISPATCH_TIME_NOW, 3 * NSEC_PER_SEC))) {
            dispatch_async(dispatch_get_main_queue(), ^{ [cue finish:NO]; });
            return 0;
        }
        return cue.success;
    }
}
void cueStop(void *token) {
    MiuCue *cue = (__bridge MiuCue *)token;
    dispatch_async(dispatch_get_main_queue(), ^{ [cue finish:YES]; });
}
void cueRelease(void *token) {
    CFRelease(token);
}
