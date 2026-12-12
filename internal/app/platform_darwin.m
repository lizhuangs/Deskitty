#import <AppKit/AppKit.h>
#import <AVFoundation/AVFoundation.h>
#import <QuartzCore/QuartzCore.h>
#import <ServiceManagement/ServiceManagement.h>
#include <limits.h>
#include <stdlib.h>
#include <string.h>

static void on_main(void (^action)(void)) {
    if (NSThread.isMainThread) {
        action();
    } else {
        dispatch_sync(dispatch_get_main_queue(), action);
    }
}

static char *copy_error(NSError *error, const char *fallback) {
    const char *message = error.localizedDescription.UTF8String;
    return strdup(message == NULL ? fallback : message);
}

// 每个屏幕独立持有播放器，等待所有屏幕都有画面再切换壁纸。
@interface DeskittyVideoScreen : NSObject {
@public
    NSWindow *window;
    AVQueuePlayer *player;
    AVPlayerLooper *looper;
    AVPlayerLayer *layer;
    BOOL pausedHidden;
}
@end

@implementation DeskittyVideoScreen
- (void)dealloc {
    [window orderOut:nil];
    [player pause];
    [looper disableLooping];
    layer.player = nil;
    [window close];
    [window release];
    [looper release];
    [player release];
    [super dealloc];
}
@end

void *deskitty_video_prepare(const char *path) {
    @autoreleasepool {
        NSString *file = [NSString stringWithUTF8String:path];
        if (!file) return NULL;
        AVURLAsset *asset = [AVURLAsset URLAssetWithURL:[NSURL fileURLWithPath:file] options:nil];
        CMTime duration = asset.duration;
        if (!CMTIME_IS_NUMERIC(duration) || CMTimeCompare(duration, kCMTimeZero) <= 0 ||
            ![asset tracksWithMediaType:AVMediaTypeVideo].count) return NULL;
        return [asset retain];
    }
}

void deskitty_video_release_asset(void *asset) {
    @autoreleasepool { [(AVURLAsset *)asset release]; }
}

void *deskitty_video_open(void *prepared) {
    __block NSMutableDictionary *outputs = nil;
    on_main(^{
        @autoreleasepool {
            if (!prepared || !NSScreen.screens.count) return;
            AVURLAsset *asset = (AVURLAsset *)prepared;
            outputs = [[NSMutableDictionary alloc] init];
            for (NSScreen *screen in NSScreen.screens) {
                DeskittyVideoScreen *output = [[[DeskittyVideoScreen alloc] init] autorelease];
                NSWindow *window = [[NSWindow alloc] initWithContentRect:screen.frame
                    styleMask:NSWindowStyleMaskBorderless backing:NSBackingStoreBuffered defer:NO];
                output->window = window;
                window.releasedWhenClosed = NO;
                window.level = CGWindowLevelForKey(kCGDesktopWindowLevelKey) + 1;
                window.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces |
                    NSWindowCollectionBehaviorStationary | NSWindowCollectionBehaviorIgnoresCycle;
                window.ignoresMouseEvents = YES;
                window.hidesOnDeactivate = NO;
                window.hasShadow = NO;
                window.excludedFromWindowsMenu = YES;
                output->player = [[AVQueuePlayer alloc] init];
                output->player.muted = YES;
                output->looper = [[AVPlayerLooper playerLooperWithPlayer:output->player
                    templateItem:[AVPlayerItem playerItemWithAsset:asset]] retain];
                output->layer = [AVPlayerLayer playerLayerWithPlayer:output->player];
                output->layer.videoGravity = AVLayerVideoGravityResizeAspectFill;
                window.contentView.layer = output->layer;
                window.contentView.wantsLayer = YES;
                outputs[screen.deviceDescription[@"NSScreenNumber"]] = output;
                [output->player play];
            }
        }
    });
    return outputs;
}

int deskitty_video_state(void *session, int show) {
    __block int state = 1;
    on_main(^{
        @autoreleasepool {
            NSDictionary *outputs = (NSDictionary *)session;
            NSArray *screens = NSScreen.screens;
            if (outputs.count != screens.count) { state = -1; return; }
            for (NSScreen *screen in screens) {
                DeskittyVideoScreen *output = outputs[screen.deviceDescription[@"NSScreenNumber"]];
                if (!output || output->looper.status == AVPlayerLooperStatusFailed ||
                    output->player.status == AVPlayerStatusFailed ||
                    output->player.currentItem.status == AVPlayerItemStatusFailed) {
                    state = -1;
                    return;
                }
                if (!NSEqualRects(output->window.frame, screen.frame))
                    [output->window setFrame:screen.frame display:YES];
                if (!output->layer.readyForDisplay) state = 0;
            }
            if (show && state == 1) {
                for (DeskittyVideoScreen *output in outputs.allValues)
                    [output->window orderFrontRegardless];
            }
        }
    });
    return state;
}

int deskitty_desktop_inactive(void) {
    CFDictionaryRef session = CGSessionCopyCurrentDictionary();
    if (!session) return 0;
    NSDictionary *info = (NSDictionary *)session;
    NSNumber *console = info[(NSString *)kCGSessionOnConsoleKey];
    BOOL inactive = [info[@"CGSSessionScreenIsLocked"] boolValue] || (console && !console.boolValue);
    CFRelease(session);
    return inactive;
}

static BOOL covered_screen(NSScreen *screen, NSArray *windows) {
    // Cocoa 以主屏左下角为原点，窗口列表以主屏左上角为原点。
    CGRect work = screen.visibleFrame;
    work.origin.y = NSMaxY(NSScreen.screens.firstObject.frame) - NSMaxY(work);
    for (NSDictionary *item in windows) {
        if ([item[(NSString *)kCGWindowLayer] intValue] != 0 ||
            [item[(NSString *)kCGWindowAlpha] doubleValue] < 1) continue;
        CGRect frame;
        if (CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)item[(NSString *)kCGWindowBounds], &frame) &&
            CGRectContainsRect(frame, work)) return YES;
    }
    return NO;
}

void deskitty_video_visibility(void *session, int pauseWhenCovered) {
    on_main(^{
        @autoreleasepool {
            BOOL locked = deskitty_desktop_inactive();
            CFArrayRef windows = NULL;
            if (!locked && pauseWhenCovered) {
                windows = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly |
                    kCGWindowListExcludeDesktopElements, kCGNullWindowID);
            }
            NSDictionary *outputs = (NSDictionary *)session;
            for (NSScreen *screen in NSScreen.screens) {
                DeskittyVideoScreen *output = outputs[screen.deviceDescription[@"NSScreenNumber"]];
                if (!output) continue;
                BOOL hidden = locked || (windows && covered_screen(screen, (NSArray *)windows));
                if (hidden == output->pausedHidden) continue;
                output->pausedHidden = hidden;
                if (hidden) [output->player pause];
                else [output->player play];
            }
            if (windows) CFRelease(windows);
        }
    });
}

void deskitty_video_close(void *session) {
    on_main(^{ @autoreleasepool { [(NSDictionary *)session release]; } });
}

char *deskitty_set_wallpaper(const char *path) {
    __block char *failure = NULL;
    on_main(^{
        @autoreleasepool {
            NSScreen *screen = NSScreen.screens.firstObject;
            NSString *file = [NSString stringWithUTF8String:path];
            if (screen == nil || file == nil) {
                failure = strdup("No desktop screen or invalid wallpaper path");
                return;
            }
            NSError *error = nil;
            BOOL updated = [NSWorkspace.sharedWorkspace setDesktopImageURL:[NSURL fileURLWithPath:file]
                                                                 forScreen:screen options:@{} error:&error];
            if (!updated) {
                failure = copy_error(error, "Could not set the desktop wallpaper");
            }
        }
    });
    return failure;
}

char *deskitty_set_login_startup(int enabled) {
    if (@available(macOS 13.0, *)) {
        @autoreleasepool {
            SMAppService *service = SMAppService.mainAppService;
            SMAppServiceStatus status = service.status;
            if (enabled && (status == SMAppServiceStatusEnabled || status == SMAppServiceStatusRequiresApproval)) {
                return NULL;
            }
            if (!enabled && status == SMAppServiceStatusNotRegistered) {
                return NULL;
            }
            NSError *error = nil;
            BOOL updated = enabled ? [service registerAndReturnError:&error] : [service unregisterAndReturnError:&error];
            return updated ? NULL : copy_error(error, "Could not change login startup");
        }
    }
    return strdup("Login startup requires macOS 13 or later");
}

int deskitty_minimize_window(const char *title) {
    __block BOOL minimized = NO;
    on_main(^{
        @autoreleasepool {
            NSString *name = [NSString stringWithUTF8String:title];
            for (NSWindow *window in NSApp.windows) {
                if ([window.title isEqualToString:name]) {
                    [window miniaturize:nil];
                    minimized = window.isMiniaturized;
                    break;
                }
            }
        }
    });
    return minimized;
}

char *deskitty_trash_file(const char *path) {
    @autoreleasepool {
        NSString *file = [NSString stringWithUTF8String:path];
        if (file == nil) {
            return strdup("Invalid file path");
        }
        NSError *error = nil;
        BOOL moved = [NSFileManager.defaultManager trashItemAtURL:[NSURL fileURLWithPath:file] resultingItemURL:NULL error:&error];
        return moved ? NULL : copy_error(error, "Could not move the file to Trash");
    }
}

unsigned char *deskitty_video_thumbnail(const char *path, int limit, int *size) {
    @autoreleasepool {
        NSString *file = [NSString stringWithUTF8String:path];
        if (file == nil) {
            return NULL;
        }
        AVURLAsset *asset = [AVURLAsset URLAssetWithURL:[NSURL fileURLWithPath:file] options:nil];
        AVAssetImageGenerator *generator = [AVAssetImageGenerator assetImageGeneratorWithAsset:asset];
        generator.maximumSize = CGSizeMake(limit, limit);
        generator.appliesPreferredTrackTransform = YES;
        CGImageRef frame = [generator copyCGImageAtTime:kCMTimeZero actualTime:NULL error:NULL];
        if (frame == NULL) {
            return NULL;
        }
        NSBitmapImageRep *bitmap = [[[NSBitmapImageRep alloc] initWithCGImage:frame] autorelease];
        CGImageRelease(frame);
        NSData *png = [bitmap representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
        if (png.length == 0 || png.length > INT_MAX) {
            return NULL;
        }
        unsigned char *result = malloc(png.length);
        if (result != NULL) {
            memcpy(result, png.bytes, png.length);
            *size = (int)png.length;
        }
        return result;
    }
}
