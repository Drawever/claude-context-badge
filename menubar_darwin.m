// Menu bar UI for Context Badge (AppKit). The logic lives in Go; this file only draws the menu,
// forwards clicks (goMenuAction) and wraps the macOS login-item API (SMAppService, macOS 13+).
#import <Cocoa/Cocoa.h>
#import <ServiceManagement/ServiceManagement.h>

extern void goMenuAction(int tag);
extern void goAppReady(void);

enum { A_REFRESH = 0, A_TOGGLE = 1, A_EDIT = 2, A_LOGIN = 3, A_UNINSTALL = 4, A_QUIT = 5, A_LOG = 6 };

// Menu bar glyph: a small pill with a dot and a line, like the badge itself. Template image, so it follows
// the menu bar's light/dark appearance.
static NSImage *menuIcon(void) {
    NSImage *img = [NSImage imageWithSize:NSMakeSize(22, 16) flipped:NO drawingHandler:^BOOL(NSRect r) {
        [[NSColor blackColor] set];
        NSBezierPath *pill = [NSBezierPath bezierPathWithRoundedRect:NSMakeRect(1.75, 3.25, 18.5, 9.5)
                                                             xRadius:4.75 yRadius:4.75];
        pill.lineWidth = 1.5;
        [pill stroke];
        [[NSBezierPath bezierPathWithOvalInRect:NSMakeRect(4.6, 5.6, 4.8, 4.8)] fill];
        NSBezierPath *text = [NSBezierPath bezierPath];
        [text moveToPoint:NSMakePoint(11.8, 8)];
        [text lineToPoint:NSMakePoint(16.6, 8)];
        text.lineWidth = 1.6;
        text.lineCapStyle = NSLineCapStyleRound;
        [text stroke];
        return YES;
    }];
    img.template = YES;
    img.accessibilityDescription = @"Context Badge";
    return img;
}

@interface CBDelegate : NSObject <NSApplicationDelegate, NSMenuDelegate>
@property(strong) NSStatusItem *item;
@property(strong) NSMenuItem *line1, *line2, *toggle, *login;
@end

@implementation CBDelegate
- (NSMenuItem *)add:(NSMenu *)m title:(NSString *)t tag:(NSInteger)tag key:(NSString *)k {
    NSMenuItem *i = [[NSMenuItem alloc] initWithTitle:t action:@selector(act:) keyEquivalent:k];
    i.target = self;
    i.tag = tag;
    [m addItem:i];
    return i;
}
- (NSMenuItem *)info:(NSMenu *)m {
    NSMenuItem *i = [[NSMenuItem alloc] initWithTitle:@"" action:nil keyEquivalent:@""];
    i.enabled = NO;
    [m addItem:i];
    return i;
}
- (void)applicationDidFinishLaunching:(NSNotification *)n {
    self.item = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
    self.item.button.image = menuIcon();
    self.item.button.toolTip = @"Context Badge";

    NSMenu *m = [[NSMenu alloc] init];
    m.autoenablesItems = NO;
    m.delegate = self;
    NSMenuItem *title = [self info:m];
    title.attributedTitle = [[NSAttributedString alloc] initWithString:@"Context Badge"
        attributes:@{NSFontAttributeName: [NSFont boldSystemFontOfSize:13]}];
    self.line1 = [self info:m];
    self.line2 = [self info:m];
    self.line1.title = @"Starting…";
    self.line2.hidden = YES;
    [m addItem:[NSMenuItem separatorItem]];
    self.toggle = [self add:m title:@"Pause Badge" tag:A_TOGGLE key:@""];
    [self add:m title:@"Customize Badge…" tag:A_EDIT key:@","];
    [self add:m title:@"Show Log" tag:A_LOG key:@""];
    [m addItem:[NSMenuItem separatorItem]];
    self.login = [self add:m title:@"Open at Login" tag:A_LOGIN key:@""];
    [self add:m title:@"Uninstall…" tag:A_UNINSTALL key:@""];
    [m addItem:[NSMenuItem separatorItem]];
    [self add:m title:@"Quit Context Badge" tag:A_QUIT key:@"q"];
    self.item.menu = m;

    goAppReady();
}
- (void)menuWillOpen:(NSMenu *)menu {
    SMAppServiceStatus s = SMAppService.mainAppService.status;
    self.login.state = s == SMAppServiceStatusEnabled ? NSControlStateValueOn : NSControlStateValueOff;
    self.login.title = s == SMAppServiceStatusRequiresApproval ? @"Open at Login (approve in System Settings)"
                                                               : @"Open at Login";
    goMenuAction(A_REFRESH);
}
- (void)act:(NSMenuItem *)sender {
    goMenuAction((int)sender.tag);
}
@end

static CBDelegate *gDelegate;

void runApp(void) {
    @autoreleasepool {
        NSApplication *app = [NSApplication sharedApplication];
        [app setActivationPolicy:NSApplicationActivationPolicyAccessory]; // no Dock icon
        gDelegate = [CBDelegate new];
        app.delegate = gDelegate;
        [app run];
    }
}

void setStatus(const char *l1, const char *l2, int paused) {
    NSString *a = [NSString stringWithUTF8String:l1], *b = [NSString stringWithUTF8String:l2];
    dispatch_async(dispatch_get_main_queue(), ^{
        gDelegate.line1.title = a;
        gDelegate.line2.title = b;
        gDelegate.line2.hidden = b.length == 0;
        gDelegate.toggle.title = paused ? @"Resume Badge" : @"Pause Badge";
        gDelegate.item.button.appearsDisabled = paused;
    });
}

// 0 not registered, 1 enabled, 2 requires approval, 3 not found
int loginItemStatus(void) { return (int)SMAppService.mainAppService.status; }

int setLoginItem(int on) {
    NSError *e = nil;
    BOOL ok = on ? [SMAppService.mainAppService registerAndReturnError:&e]
                 : [SMAppService.mainAppService unregisterAndReturnError:&e];
    if (!ok) NSLog(@"login item: %@", e);
    return ok;
}

void openLoginItemsSettings(void) { [SMAppService openSystemSettingsLoginItems]; }

// Returns 1 for the default button.
int ask(const char *title, const char *text, const char *yes, const char *no) {
    NSAlert *a = [NSAlert new];
    a.messageText = [NSString stringWithUTF8String:title];
    a.informativeText = [NSString stringWithUTF8String:text];
    [a addButtonWithTitle:[NSString stringWithUTF8String:yes]];
    if (no[0]) [a addButtonWithTitle:[NSString stringWithUTF8String:no]];
    [NSApp activateIgnoringOtherApps:YES];
    return [a runModal] == NSAlertFirstButtonReturn;
}

const char *bundlePath(void) { return NSBundle.mainBundle.bundlePath.fileSystemRepresentation; }

// Copy the app into /Applications, open the copy and quit this one. Returns 0 on failure.
int moveToApplications(void) {
    NSString *src = NSBundle.mainBundle.bundlePath;
    NSString *dst = [@"/Applications" stringByAppendingPathComponent:src.lastPathComponent];
    NSFileManager *fm = NSFileManager.defaultManager;
    NSError *e = nil;
    if ([fm fileExistsAtPath:dst]) [fm trashItemAtURL:[NSURL fileURLWithPath:dst] resultingItemURL:nil error:nil];
    if (![fm copyItemAtPath:src toPath:dst error:&e]) {
        NSLog(@"move to Applications: %@", e);
        return 0;
    }
    NSWorkspaceOpenConfiguration *cfg = [NSWorkspaceOpenConfiguration configuration];
    cfg.createsNewApplicationInstance = YES;
    [[NSWorkspace sharedWorkspace] openApplicationAtURL:[NSURL fileURLWithPath:dst] configuration:cfg
        completionHandler:^(NSRunningApplication *app, NSError *err) {
            dispatch_async(dispatch_get_main_queue(), ^{ [NSApp terminate:nil]; });
        }];
    return 1;
}

void trashSelfAndQuit(void) {
    [[NSWorkspace sharedWorkspace] recycleURLs:@[ NSBundle.mainBundle.bundleURL ]
        completionHandler:^(NSDictionary *m, NSError *e) {
            dispatch_async(dispatch_get_main_queue(), ^{ [NSApp terminate:nil]; });
        }];
}

void quitApp(void) { [NSApp terminate:nil]; }
