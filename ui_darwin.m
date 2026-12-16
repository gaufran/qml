#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>
#include "_cgo_export.h"
#include "ui_darwin.h"

static const CGFloat kWidth = 640;
static const CGFloat kFieldHeight = 52;
static const CGFloat kRowHeight = 38;
static const CGFloat kListPadding = 6;

@interface QMLPanel : NSPanel
@end

@implementation QMLPanel
- (BOOL)canBecomeKeyWindow { return YES; }
- (BOOL)canBecomeMainWindow { return YES; }
@end

@interface QMLContentView : NSVisualEffectView
@end

@implementation QMLContentView
- (BOOL)isFlipped { return YES; }
@end

@interface QMLRowView : NSTableRowView
@end

@implementation QMLRowView
- (BOOL)isEmphasized { return YES; }
@end

@interface QMLController : NSObject <NSApplicationDelegate, NSTextFieldDelegate, NSTableViewDataSource, NSTableViewDelegate, NSWindowDelegate>
@property(strong) QMLPanel *panel;
@property(strong) NSTextField *field;
@property(strong) NSTableView *table;
@property(strong) NSScrollView *scroll;
@property(strong) NSArray<NSArray<NSString *> *> *results;
@property CGFloat top;
@property CGFloat left;
- (void)toggle;
- (void)show;
@end

@implementation QMLController

- (instancetype)init {
    self = [super init];
    _results = @[];
    [self buildPanel];
    return self;
}

- (void)buildPanel {
    self.panel = [[QMLPanel alloc] initWithContentRect:NSMakeRect(0, 0, kWidth, kFieldHeight)
                                             styleMask:NSWindowStyleMaskBorderless
                                               backing:NSBackingStoreBuffered
                                                 defer:NO];
    self.panel.level = NSModalPanelWindowLevel;
    self.panel.animationBehavior = NSWindowAnimationBehaviorNone;
    self.panel.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
    self.panel.opaque = NO;
    self.panel.backgroundColor = NSColor.clearColor;
    self.panel.hasShadow = YES;
    self.panel.delegate = self;

    QMLContentView *content = [[QMLContentView alloc] initWithFrame:NSMakeRect(0, 0, kWidth, kFieldHeight)];
    content.material = NSVisualEffectMaterialPopover;
    content.blendingMode = NSVisualEffectBlendingModeBehindWindow;
    content.state = NSVisualEffectStateActive;
    content.wantsLayer = YES;
    content.layer.cornerRadius = 12;
    content.layer.masksToBounds = YES;
    self.panel.contentView = content;

    self.field = [[NSTextField alloc] initWithFrame:NSMakeRect(18, 11, kWidth - 36, 30)];
    self.field.bezeled = NO;
    self.field.drawsBackground = NO;
    self.field.focusRingType = NSFocusRingTypeNone;
    self.field.font = [NSFont systemFontOfSize:24 weight:NSFontWeightLight];
    self.field.placeholderString = @"Search applications";
    self.field.cell.usesSingleLineMode = YES;
    self.field.cell.scrollable = YES;
    self.field.delegate = self;
    [content addSubview:self.field];

    NSTableColumn *column = [[NSTableColumn alloc] initWithIdentifier:@"app"];
    column.width = kWidth;
    self.table = [[NSTableView alloc] initWithFrame:NSMakeRect(0, 0, kWidth, 0)];
    [self.table addTableColumn:column];
    self.table.headerView = nil;
    self.table.rowHeight = kRowHeight;
    self.table.intercellSpacing = NSMakeSize(0, 0);
    self.table.backgroundColor = NSColor.clearColor;
    self.table.refusesFirstResponder = YES;
    self.table.dataSource = self;
    self.table.delegate = self;
    self.table.target = self;
    self.table.doubleAction = @selector(openSelected);
    if (@available(macOS 11.0, *)) {
        self.table.style = NSTableViewStyleFullWidth;
    }

    self.scroll = [[NSScrollView alloc] initWithFrame:NSMakeRect(0, kFieldHeight, kWidth, 0)];
    self.scroll.documentView = self.table;
    self.scroll.drawsBackground = NO;
    self.scroll.hasVerticalScroller = NO;
    [content addSubview:self.scroll];
}

- (void)toggle {
    if (self.panel.isVisible) {
        [self hide];
    } else {
        [self show];
    }
}

- (void)show {
    qmlRefresh();
    self.field.stringValue = @"";
    [self setResults:@[]];
    [self placeOnActiveScreen];
    [self resize];
    [NSApp activateIgnoringOtherApps:YES];
    [self.panel makeKeyAndOrderFront:nil];
    [self.panel makeFirstResponder:self.field];
}

- (void)hide {
    if (!self.panel.isVisible) {
        return;
    }
    [self.panel orderOut:nil];
    [NSApp hide:nil];
}

- (void)placeOnActiveScreen {
    NSScreen *screen = NSScreen.mainScreen;
    NSPoint mouse = NSEvent.mouseLocation;
    for (NSScreen *s in NSScreen.screens) {
        if (NSMouseInRect(mouse, s.frame, NO)) {
            screen = s;
            break;
        }
    }
    NSRect area = screen.visibleFrame;
    self.left = NSMidX(area) - kWidth / 2;
    self.top = NSMinY(area) + NSHeight(area) * 0.75;
}

- (void)resize {
    CGFloat listHeight = self.results.count * kRowHeight;
    CGFloat height = kFieldHeight + (self.results.count > 0 ? listHeight + kListPadding : 0);
    [self.panel setFrame:NSMakeRect(self.left, self.top - height, kWidth, height) display:YES animate:NO];
    self.scroll.frame = NSMakeRect(0, kFieldHeight, kWidth, listHeight);
    [self.panel invalidateShadow];
}

- (void)setResults:(NSArray<NSArray<NSString *> *> *)results {
    _results = results;
    [self.table reloadData];
    if (results.count > 0) {
        [self.table selectRowIndexes:[NSIndexSet indexSetWithIndex:0] byExtendingSelection:NO];
    }
}

- (void)updateResults {
    char *raw = qmlSearch((char *)self.field.stringValue.UTF8String);
    NSString *text = [NSString stringWithUTF8String:raw];
    free(raw);
    NSMutableArray *rows = [NSMutableArray array];
    for (NSString *line in [text componentsSeparatedByString:@"\n"]) {
        NSArray *parts = [line componentsSeparatedByString:@"\t"];
        if (parts.count == 2 && [parts[0] length] > 0) {
            [rows addObject:parts];
        }
    }
    [self setResults:rows];
    [self resize];
}

- (void)moveSelection:(NSInteger)delta {
    NSInteger count = (NSInteger)self.results.count;
    if (count == 0) {
        return;
    }
    NSInteger row = (self.table.selectedRow + delta + count) % count;
    [self.table selectRowIndexes:[NSIndexSet indexSetWithIndex:row] byExtendingSelection:NO];
    [self.table scrollRowToVisible:row];
}

- (void)openSelected {
    NSInteger row = self.table.selectedRow;
    if (row < 0 || row >= (NSInteger)self.results.count) {
        return;
    }
    [self hide];
    qmlOpen((int)row);
}

- (void)controlTextDidChange:(NSNotification *)notification {
    [self updateResults];
}

- (BOOL)control:(NSControl *)control textView:(NSTextView *)textView doCommandBySelector:(SEL)selector {
    if (selector == @selector(moveDown:)) {
        [self moveSelection:1];
        return YES;
    }
    if (selector == @selector(moveUp:)) {
        [self moveSelection:-1];
        return YES;
    }
    if (selector == @selector(insertNewline:)) {
        [self openSelected];
        return YES;
    }
    if (selector == @selector(cancelOperation:)) {
        [self hide];
        return YES;
    }
    return NO;
}

- (NSInteger)numberOfRowsInTableView:(NSTableView *)tableView {
    return (NSInteger)self.results.count;
}

- (NSTableRowView *)tableView:(NSTableView *)tableView rowViewForRow:(NSInteger)row {
    return [[QMLRowView alloc] init];
}

- (NSView *)tableView:(NSTableView *)tableView viewForTableColumn:(NSTableColumn *)column row:(NSInteger)row {
    NSTableCellView *cell = [tableView makeViewWithIdentifier:@"cell" owner:self];
    if (cell == nil) {
        cell = [[NSTableCellView alloc] initWithFrame:NSMakeRect(0, 0, kWidth, kRowHeight)];
        cell.identifier = @"cell";
        NSImageView *icon = [[NSImageView alloc] initWithFrame:NSMakeRect(16, 5, 28, 28)];
        NSTextField *label = [NSTextField labelWithString:@""];
        label.frame = NSMakeRect(54, 9, kWidth - 70, 20);
        label.font = [NSFont systemFontOfSize:15];
        label.lineBreakMode = NSLineBreakByTruncatingTail;
        [cell addSubview:icon];
        [cell addSubview:label];
        cell.imageView = icon;
        cell.textField = label;
    }
    NSArray<NSString *> *result = self.results[row];
    cell.textField.stringValue = result[0];
    cell.imageView.image = result[1].length > 0 ? [NSWorkspace.sharedWorkspace iconForFile:result[1]] : [NSImage imageNamed:NSImageNameNetwork];
    return cell;
}

- (void)windowDidResignKey:(NSNotification *)notification {
    [self hide];
}

- (BOOL)applicationShouldHandleReopen:(NSApplication *)app hasVisibleWindows:(BOOL)visible {
    [self show];
    return NO;
}

@end

static QMLController *controller;

static OSStatus onHotKey(EventHandlerCallRef next, EventRef event, void *data) {
    [controller toggle];
    return noErr;
}

static void registerHotKey(void) {
    EventTypeSpec spec = {kEventClassKeyboard, kEventHotKeyPressed};
    InstallApplicationEventHandler(&onHotKey, 1, &spec, NULL, NULL);
    EventHotKeyID hotKeyID = {'qmlk', 1};
    EventHotKeyRef ref;
    OSStatus status = RegisterEventHotKey(kVK_Space, cmdKey, hotKeyID, GetApplicationEventTarget(), 0, &ref);
    if (status != noErr) {
        NSLog(@"qml: cannot register Cmd+Space (status %d), disable the Spotlight shortcut first", (int)status);
    }
}

static void buildMenu(void) {
    NSMenu *main = [[NSMenu alloc] init];
    NSMenuItem *editItem = [[NSMenuItem alloc] init];
    NSMenu *edit = [[NSMenu alloc] initWithTitle:@"Edit"];
    [edit addItemWithTitle:@"Undo" action:@selector(undo:) keyEquivalent:@"z"];
    [edit addItemWithTitle:@"Cut" action:@selector(cut:) keyEquivalent:@"x"];
    [edit addItemWithTitle:@"Copy" action:@selector(copy:) keyEquivalent:@"c"];
    [edit addItemWithTitle:@"Paste" action:@selector(paste:) keyEquivalent:@"v"];
    [edit addItemWithTitle:@"Select All" action:@selector(selectAll:) keyEquivalent:@"a"];
    editItem.submenu = edit;
    [main addItem:editItem];
    NSApp.mainMenu = main;
}

void qmlRun(void) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
        controller = [[QMLController alloc] init];
        NSApp.delegate = controller;
        buildMenu();
        registerHotKey();
        [NSApp run];
    }
}
