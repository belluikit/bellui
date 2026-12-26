//go:build darwin

#import <AppKit/AppKit.h>

extern bool belluiCtrlTabLeaves(void* window);

static id ctrlTabMonitor;

void watchCtrlTab(void) {
    if (ctrlTabMonitor != nil) {
        return;
    }
    ctrlTabMonitor = [[NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskKeyDown
                                                            handler:^NSEvent*(NSEvent* event) {
        const unsigned short tab = 48;
        NSEventModifierFlags held = [event modifierFlags] &
            (NSEventModifierFlagControl | NSEventModifierFlagOption | NSEventModifierFlagCommand);
        if ([event keyCode] != tab || held != NSEventModifierFlagControl) {
            return event;
        }
        // Only when bellui's own view has the keyboard: a native panel or an
        // embedded web view keeps the key.
        NSView* view = [[event window] contentView];
        if (![view isKindOfClass:NSClassFromString(@"GLFWContentView")] ||
            [[event window] firstResponder] != view) {
            return event;
        }
        if (!belluiCtrlTabLeaves([event window]) && [[NSApp mainMenu] performKeyEquivalent:event]) {
            return nil;
        }
        [view keyDown:event];
        return nil;
    }] retain];
}

// test_sendCtrlTab sends window a Ctrl+Tab through the application, as a real
// key press arrives.
void test_sendCtrlTab(void* window, bool shift) {
    for (int i = 0; i < 2; i++) {
        [NSApp sendEvent:[NSEvent keyEventWithType:i == 0 ? NSEventTypeKeyDown : NSEventTypeKeyUp
            location:NSZeroPoint
            modifierFlags:NSEventModifierFlagControl | (shift ? NSEventModifierFlagShift : 0)
            timestamp:[[NSProcessInfo processInfo] systemUptime]
            windowNumber:[(NSWindow*)window windowNumber] context:nil
            characters:@"\t" charactersIgnoringModifiers:@"\t" isARepeat:NO keyCode:48]];
    }
}
