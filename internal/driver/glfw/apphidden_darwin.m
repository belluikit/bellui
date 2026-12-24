//go:build darwin

#import <AppKit/AppKit.h>
#include <stdbool.h>

extern void belluiAppHiddenChanged(void);

bool belluiAppIsHidden(void) {
    return [NSApp isHidden];
}

void belluiWatchAppHidden(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        NSNotificationCenter *center = [NSNotificationCenter defaultCenter];
        for (NSNotificationName name in @[ NSApplicationDidHideNotification, NSApplicationDidUnhideNotification ]) {
            [center addObserverForName:name object:nil queue:nil usingBlock:^(NSNotification *note) {
                belluiAppHiddenChanged();
            }];
        }
    });
}
