#import <AppKit/AppKit.h>
#import <AVFoundation/AVFoundation.h>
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
