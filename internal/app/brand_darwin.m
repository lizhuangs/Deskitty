#import <AppKit/AppKit.h>
#import <dispatch/dispatch.h>
#include <string.h>
#include <sys/xattr.h>

// 桌面上的符号链接继承目标图标。Finder 替身可以保存独立图标，须显式更新。
static NSError *updateAliases(NSURL *bundle, NSImage *icon) {
    NSFileManager *fm = NSFileManager.defaultManager;
    NSURL *desktop = [fm URLsForDirectory:NSDesktopDirectory inDomains:NSUserDomainMask].firstObject;
    NSError *error = nil;
    NSArray *entries = [fm contentsOfDirectoryAtURL:desktop
                         includingPropertiesForKeys:@[NSURLIsAliasFileKey, NSURLIsSymbolicLinkKey]
                                            options:NSDirectoryEnumerationSkipsHiddenFiles error:&error];
    if (entries == nil) {
        return error.code == NSFileReadNoSuchFileError ? nil : error;
    }
    for (NSURL *entry in entries) {
        NSNumber *alias = nil, *link = nil;
        [entry getResourceValue:&link forKey:NSURLIsSymbolicLinkKey error:NULL];
        [entry getResourceValue:&alias forKey:NSURLIsAliasFileKey error:NULL];
        if (link.boolValue || !alias.boolValue) continue;
        NSURL *target = [NSURL URLByResolvingAliasFileAtURL:entry
                              options:NSURLBookmarkResolutionWithoutUI | NSURLBookmarkResolutionWithoutMounting
                                error:NULL];
        if (![target.URLByResolvingSymlinksInPath.path isEqualToString:bundle.URLByResolvingSymlinksInPath.path]) continue;
        if (![NSWorkspace.sharedWorkspace setIcon:icon forFile:entry.path options:0]) {
            return [NSError errorWithDomain:NSCocoaErrorDomain code:NSFileWriteNoPermissionError
                                   userInfo:@{NSFilePathErrorKey:entry.path}];
        }
    }
    return nil;
}

char *deskitty_apply_logo(const void *png, size_t length, int useDefault) {
    if (NSApp == nil && ![NSBundle.mainBundle.bundleIdentifier isEqualToString:@"com.github.lizhuangs.deskitty"]) {
        return NULL;
    }
    __block char *failure = NULL;
    void (^work)(void) = ^{
        @autoreleasepool {
            NSImage *image = [[NSImage alloc] initWithData:[NSData dataWithBytes:png length:length]];
            if (!image) {
                failure = strdup("Could not decode application icon");
                return;
            }
            [NSApp setApplicationIconImage:image];
            NSURL *bundle = NSBundle.mainBundle.bundleURL;
            if ([NSBundle.mainBundle.bundleIdentifier isEqualToString:@"com.github.lizhuangs.deskitty"]) {
                NSImage *custom = useDefault ? nil : image;
                NSWorkspace *workspace = NSWorkspace.sharedWorkspace;
                // 默认图标随包签名。切换仅通过 Finder 的自定义图标接口写入。
                // FinderInfo 中偏移 8 的大端 flags 含 kHasCustomIcon (0x0400)。
                unsigned char finderInfo[32] = {0};
                ssize_t count = getxattr(bundle.fileSystemRepresentation, "com.apple.FinderInfo",
                                         finderInfo, sizeof(finderInfo), 0, 0);
                BOOL hasCustom = count >= 10 && (finderInfo[8] & 0x04);
                if ((!useDefault || hasCustom) && ![workspace setIcon:custom forFile:bundle.path options:0]) {
                    failure = strdup("Cannot change the application icon. Install Deskitty.app in a writable Applications folder.");
                } else {
                    NSError *error = updateAliases(bundle, custom);
                    if (error) failure = strdup(error.localizedDescription.UTF8String);
                }
            }
            [image release];
        }
    };
    if (NSThread.isMainThread) work(); else dispatch_sync(dispatch_get_main_queue(), work);
    return failure;
}
