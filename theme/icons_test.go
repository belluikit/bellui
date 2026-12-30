package theme_test

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/theme"
)

func init() {
	bellui.SetCurrentApp(&themedApp{})
}

func helperNewStaticResource() *bellui.StaticResource {
	return &bellui.StaticResource{
		StaticName: "content-remove.svg",
		StaticContent: []byte{
			60, 115, 118, 103, 32, 120, 109, 108, 110, 115, 61, 34, 104, 116, 116, 112, 58, 47, 47, 119, 119, 119, 46, 119, 51, 46, 111, 114, 103, 47, 50, 48, 48, 48, 47, 115, 118, 103, 34, 32, 119, 105, 100, 116, 104, 61, 34, 50, 52, 34, 32, 104, 101, 105, 103, 104, 116, 61, 34, 50, 52, 34, 32, 118, 105, 101, 119, 66, 111, 120, 61, 34, 48, 32, 48, 32, 50, 52, 32, 50, 52, 34, 62, 60, 112, 97, 116, 104, 32, 102, 105, 108, 108, 61, 34, 35, 102, 102, 102, 102, 102, 102, 34, 32, 100, 61, 34, 77, 49, 57, 32, 49, 51, 72, 53, 118, 45, 50, 104, 49, 52, 118, 50, 122, 34, 47, 62, 60, 112, 97, 116, 104, 32, 100, 61, 34, 77, 48, 32, 48, 104, 50, 52, 118, 50, 52, 72, 48, 122, 34, 32, 102, 105, 108, 108, 61, 34, 110, 111, 110, 101, 34, 47, 62, 60, 47, 115, 118, 103, 62,
		},
	}
}

func helperLoadRes(t *testing.T, name string) bellui.Resource {
	path := filepath.Join("testdata", name) // pathObj relative to this file
	res, err := bellui.LoadResourceFromPath(path)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestIconThemeChangeDoesNotChangeName(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	cancel := theme.CancelIcon()
	name := cancel.Name()

	bellui.CurrentApp().Settings().SetTheme(theme.LightTheme())
	assert.Equal(t, name, cancel.Name())
}

func TestIconThemeChangeContent(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	cancel := theme.CancelIcon()
	content := cancel.Content()

	bellui.CurrentApp().Settings().SetTheme(theme.LightTheme())
	assert.NotEqual(t, content, cancel.Content())
}

func TestIconThemeResourceWithViewboxOnly(t *testing.T) {
	r1 := &bellui.StaticResource{
		StaticName:    "unsplash.svg",
		StaticContent: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M7.5 6.75V0h9v6.75h-9zm9 3.75H24V24H0V10.5h7.5v6.75h9V10.5z"></path></svg>`),
	}
	r2 := theme.NewThemedResource(r1)
	re := regexp.MustCompile(`\s+fill\S+`)
	content := re.ReplaceAll(r2.Content(), []byte(""))

	assert.Equal(t, r1.Content(), content)
}

func TestNewThemedResource_StaticResourceSupport(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	custom := theme.NewThemedResource(helperNewStaticResource())
	content := custom.Content()
	name := custom.Name()

	bellui.CurrentApp().Settings().SetTheme(theme.LightTheme())
	assert.NotEqual(t, content, custom.Content())
	assert.Equal(t, name, custom.Name())
}

func TestNewColoredResource(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	source := helperNewStaticResource()
	custom := theme.NewColoredResource(source, theme.ColorNameSuccess)

	assert.Equal(t, theme.ColorNameSuccess, custom.ColorName)
	assert.Equal(t, custom.Name(), fmt.Sprintf("success_%v", source.Name()))

	custom = theme.NewColoredResource(source, theme.ColorNamePrimary)
	assert.Equal(t, custom.Name(), fmt.Sprintf("primary_%v", source.Name()))
}

func TestNewDisabledResource(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	source := helperNewStaticResource()
	custom := theme.NewDisabledResource(source)
	name := custom.Name()

	assert.Equal(t, name, fmt.Sprintf("disabled_%v", source.Name()))
}

func TestThemedResource_Invert(t *testing.T) {
	staticResource := helperLoadRes(t, "cancel_Paths.svg")
	inverted := theme.NewInvertedThemedResource(staticResource)
	assert.Equal(t, "inverted_"+staticResource.Name(), inverted.Name())
}

func TestThemedResource_Name(t *testing.T) {
	staticResource := helperLoadRes(t, "cancel_Paths.svg")
	themedResource := theme.NewThemedResource(staticResource)
	assert.Equal(t, "foreground_"+staticResource.Name(), themedResource.Name())
}

func TestThemedResource_Content_NoGroupsFile(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	staticResource := helperLoadRes(t, "cancel_Paths.svg")
	themedResource := theme.NewThemedResource(staticResource)
	assert.NotEqual(t, staticResource.Content(), themedResource.Content())
}

func TestThemedResource_Content_GroupPathFile(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	staticResource := helperLoadRes(t, "check_GroupPaths.svg")
	themedResource := theme.NewThemedResource(staticResource)
	assert.NotEqual(t, staticResource.Content(), themedResource.Content())
}

func TestThemedResource_Content_GroupRectFile(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	staticResource := helperLoadRes(t, "info_GroupRects.svg")
	themedResource := theme.NewThemedResource(staticResource)
	assert.NotEqual(t, staticResource.Content(), themedResource.Content())
}

func TestThemedResource_Content_GroupPolygonsFile(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	staticResource := helperLoadRes(t, "warning_GroupPolygons.svg")
	themedResource := theme.NewThemedResource(staticResource)
	assert.NotEqual(t, staticResource.Content(), themedResource.Content())
}

// a black svg object omits the fill tag, this checks if it still properly updated
func TestThemedResource_Content_BlackFillIsUpdated(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	staticResource := helperLoadRes(t, "cancel_PathsBlackFill.svg")
	themedResource := theme.NewThemedResource(staticResource)
	assert.NotEqual(t, staticResource.Content(), themedResource.Content())
}

func TestThemedResource_Error(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	source := helperNewStaticResource()
	custom := theme.NewThemedResource(source)
	custom.ColorName = theme.ColorNameError

	assert.Equal(t, custom.Name(), fmt.Sprintf("error_%v", source.Name()))
	custom2 := theme.NewErrorThemedResource(source)
	assert.Equal(t, custom2.Name(), fmt.Sprintf("error_%v", source.Name()))
}

func TestThemedResource_Success(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	source := helperNewStaticResource()
	custom := theme.NewThemedResource(source)
	custom.ColorName = theme.ColorNameSuccess

	assert.Equal(t, custom.Name(), fmt.Sprintf("success_%v", source.Name()))

	custom = theme.NewSuccessThemedResource(source)
	assert.Equal(t, custom.Name(), fmt.Sprintf("success_%v", source.Name()))
}

func TestThemedResource_Warning(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	source := helperNewStaticResource()
	custom := theme.NewThemedResource(source)
	custom.ColorName = theme.ColorNameWarning

	assert.Equal(t, custom.Name(), fmt.Sprintf("warning_%v", source.Name()))
	custom = theme.NewWarningThemedResource(source)
	assert.Equal(t, custom.Name(), fmt.Sprintf("warning_%v", source.Name()))
}

func TestDisabledResource_Name(t *testing.T) {
	staticResource := helperLoadRes(t, "cancel_Paths.svg")
	disabledResource := theme.NewDisabledResource(staticResource)
	assert.Equal(t, fmt.Sprintf("disabled_%v", staticResource.Name()), disabledResource.Name())
}

func TestDisabledResource_Content_NoGroupsFile(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	staticResource := helperLoadRes(t, "cancel_Paths.svg")
	disabledResource := theme.NewDisabledResource(staticResource)
	assert.NotEqual(t, staticResource.Content(), disabledResource.Content())
}

// Test Asset Sources
func Test_CancelIcon_FileSource(t *testing.T) {
	result := theme.CancelIcon().Name()
	assert.Equal(t, "foreground_cancel.svg", result)
}

func Test_ConfirmIcon_FileSource(t *testing.T) {
	result := theme.ConfirmIcon().Name()
	assert.Equal(t, "foreground_check.svg", result)
}

func Test_DeleteIcon_FileSource(t *testing.T) {
	result := theme.DeleteIcon().Name()
	assert.Equal(t, "foreground_delete.svg", result)
}

func Test_SearchIcon_FileSource(t *testing.T) {
	result := theme.SearchIcon().Name()
	assert.Equal(t, "foreground_search.svg", result)
}

func Test_SearchReplaceIcon_FileSource(t *testing.T) {
	result := theme.SearchReplaceIcon().Name()
	assert.Equal(t, "foreground_search-replace.svg", result)
}

func Test_CheckButtonIcon_FileSource(t *testing.T) {
	result := theme.CheckButtonIcon().Name()
	assert.Equal(t, "foreground_check-box.svg", result)
}

func Test_CheckButtonCheckedIcon_FileSource(t *testing.T) {
	result := theme.CheckButtonCheckedIcon().Name()
	assert.Equal(t, "foreground_check-box-checked.svg", result)
}

func Test_RadioButtonIcon_FileSource(t *testing.T) {
	result := theme.RadioButtonIcon().Name()
	assert.Equal(t, "foreground_radio-button.svg", result)
}

func Test_RadioButtonCheckedIcon_FileSource(t *testing.T) {
	result := theme.RadioButtonCheckedIcon().Name()
	assert.Equal(t, "foreground_radio-button-checked.svg", result)
}

func Test_ContentAddIcon_FileSource(t *testing.T) {
	result := theme.ContentAddIcon().Name()
	assert.Equal(t, "foreground_content-add.svg", result)
}

func Test_ContentRemoveIcon_FileSource(t *testing.T) {
	result := theme.ContentRemoveIcon().Name()
	assert.Equal(t, "foreground_content-remove.svg", result)
}

func Test_ContentClearIcon_FileSource(t *testing.T) {
	result := theme.ContentClearIcon().Name()
	assert.Equal(t, "foreground_clear.svg", result)
}

func Test_ContentCutIcon_FileSource(t *testing.T) {
	result := theme.ContentCutIcon().Name()
	assert.Equal(t, "foreground_content-cut.svg", result)
}

func Test_ContentCopyIcon_FileSource(t *testing.T) {
	result := theme.ContentCopyIcon().Name()
	assert.Equal(t, "foreground_content-copy.svg", result)
}

func Test_ContentPasteIcon_FileSource(t *testing.T) {
	result := theme.ContentPasteIcon().Name()
	assert.Equal(t, "foreground_content-paste.svg", result)
}

func Test_ContentRedoIcon_FileSource(t *testing.T) {
	result := theme.ContentRedoIcon().Name()
	assert.Equal(t, "foreground_content-redo.svg", result)
}

func Test_ContentUndoIcon_FileSource(t *testing.T) {
	result := theme.ContentUndoIcon().Name()
	assert.Equal(t, "foreground_content-undo.svg", result)
}

func Test_DocumentCreateIcon_FileSource(t *testing.T) {
	result := theme.DocumentCreateIcon().Name()
	assert.Equal(t, "foreground_document-create.svg", result)
}

func Test_DocumentPrintIcon_FileSource(t *testing.T) {
	result := theme.DocumentPrintIcon().Name()
	assert.Equal(t, "foreground_document-print.svg", result)
}

func Test_DocumentSaveIcon_FileSource(t *testing.T) {
	result := theme.DocumentSaveIcon().Name()
	assert.Equal(t, "foreground_document-save.svg", result)
}

func Test_InfoIcon_FileSource(t *testing.T) {
	result := theme.InfoIcon().Name()
	assert.Equal(t, "foreground_info.svg", result)
}

func Test_QuestionIcon_FileSource(t *testing.T) {
	result := theme.QuestionIcon().Name()
	assert.Equal(t, "foreground_question.svg", result)
}

func Test_WarningIcon_FileSource(t *testing.T) {
	result := theme.WarningIcon().Name()
	assert.Equal(t, "foreground_warning.svg", result)
}

func Test_BrokenImageIcon_FileSource(t *testing.T) {
	result := theme.BrokenImageIcon().Name()
	assert.Equal(t, "foreground_broken-image.svg", result)
}

func Test_FolderIcon_FileSource(t *testing.T) {
	result := theme.FolderIcon().Name()
	assert.Equal(t, "foreground_folder.svg", result)
}

func Test_FolderNewIcon_FileSource(t *testing.T) {
	result := theme.FolderNewIcon().Name()
	assert.Equal(t, "foreground_folder-new.svg", result)
}

func Test_FolderOpenIcon_FileSource(t *testing.T) {
	result := theme.FolderOpenIcon().Name()
	assert.Equal(t, "foreground_folder-open.svg", result)
}

func Test_HelpIcon_FileSource(t *testing.T) {
	result := theme.HelpIcon().Name()
	assert.Equal(t, "foreground_help.svg", result)
}

func Test_HomeIcon_FileSource(t *testing.T) {
	result := theme.HomeIcon().Name()
	assert.Equal(t, "foreground_home.svg", result)
}

func Test_SettingsIcon_FileSource(t *testing.T) {
	result := theme.SettingsIcon().Name()
	assert.Equal(t, "foreground_settings.svg", result)
}

func Test_MailAttachmentIcon_FileSource(t *testing.T) {
	result := theme.MailAttachmentIcon().Name()
	assert.Equal(t, "foreground_mail-attachment.svg", result)
}

func Test_MailComposeIcon_FileSource(t *testing.T) {
	result := theme.MailComposeIcon().Name()
	assert.Equal(t, "foreground_mail-compose.svg", result)
}

func Test_MailForwardIcon_FileSource(t *testing.T) {
	result := theme.MailForwardIcon().Name()
	assert.Equal(t, "foreground_mail-forward.svg", result)
}

func Test_MailReplyIcon_FileSource(t *testing.T) {
	result := theme.MailReplyIcon().Name()
	assert.Equal(t, "foreground_mail-reply.svg", result)
}

func Test_MailReplyAllIcon_FileSource(t *testing.T) {
	result := theme.MailReplyAllIcon().Name()
	assert.Equal(t, "foreground_mail-reply_all.svg", result)
}

func Test_MailSendIcon_FileSource(t *testing.T) {
	result := theme.MailSendIcon().Name()
	assert.Equal(t, "foreground_mail-send.svg", result)
}

func Test_MoveDownIcon_FileSource(t *testing.T) {
	result := theme.MoveDownIcon().Name()
	assert.Equal(t, "foreground_arrow-down.svg", result)
}

func Test_MoveUpIcon_FileSource(t *testing.T) {
	result := theme.MoveUpIcon().Name()
	assert.Equal(t, "foreground_arrow-up.svg", result)
}

func Test_NavigateBackIcon_FileSource(t *testing.T) {
	result := theme.NavigateBackIcon().Name()
	assert.Equal(t, "foreground_arrow-back.svg", result)
}

func Test_NavigateNextIcon_FileSource(t *testing.T) {
	result := theme.NavigateNextIcon().Name()
	assert.Equal(t, "foreground_arrow-forward.svg", result)
}

func Test_ViewFullScreenIcon_FileSource(t *testing.T) {
	result := theme.ViewFullScreenIcon().Name()
	assert.Equal(t, "foreground_view-fullscreen.svg", result)
}

func Test_ViewRestoreIcon_FileSource(t *testing.T) {
	result := theme.ViewRestoreIcon().Name()
	assert.Equal(t, "foreground_fullscreen-exit.svg", result)
}

func Test_ViewRefreshIcon_FileSource(t *testing.T) {
	result := theme.ViewRefreshIcon().Name()
	assert.Equal(t, "foreground_view-refresh.svg", result)
}

func Test_ZoomFitIcon_FileSource(t *testing.T) {
	result := theme.ZoomFitIcon().Name()
	assert.Equal(t, "foreground_view-zoom-fit.svg", result)
}

func Test_ZoomInIcon_FileSource(t *testing.T) {
	result := theme.ZoomInIcon().Name()
	assert.Equal(t, "foreground_view-zoom-in.svg", result)
}

func Test_ZoomOutIcon_FileSource(t *testing.T) {
	result := theme.ZoomOutIcon().Name()
	assert.Equal(t, "foreground_view-zoom-out.svg", result)
}

func Test_VisibilityIcon_FileSource(t *testing.T) {
	result := theme.VisibilityIcon().Name()
	assert.Equal(t, "foreground_visibility.svg", result)
}

func Test_VisibilityOffIcon_FileSource(t *testing.T) {
	result := theme.VisibilityOffIcon().Name()
	assert.Equal(t, "foreground_visibility-off.svg", result)
}

func Test_AccountIcon_FileSource(t *testing.T) {
	result := theme.AccountIcon().Name()
	assert.Equal(t, "foreground_account.svg", result)
}

func Test_LoginIcon_FileSource(t *testing.T) {
	result := theme.LoginIcon().Name()
	assert.Equal(t, "foreground_login.svg", result)
}

func Test_LogoutIcon_FileSource(t *testing.T) {
	result := theme.LogoutIcon().Name()
	assert.Equal(t, "foreground_logout.svg", result)
}

func Test_ListIcon_FileSource(t *testing.T) {
	result := theme.ListIcon().Name()
	assert.Equal(t, "foreground_list.svg", result)
}

func Test_GridIcon_FileSource(t *testing.T) {
	result := theme.GridIcon().Name()
	assert.Equal(t, "foreground_grid.svg", result)
}

// The heart icons are their own files, themed like the rest (#912).
func TestFavoriteIcons(t *testing.T) {
	for _, c := range []struct {
		icon bellui.Resource
		file string
	}{{theme.FavoriteIcon(), "favorite.svg"}, {theme.FavoriteBorderIcon(), "favorite-border.svg"}} {
		if c.icon == nil || !strings.HasSuffix(c.icon.Name(), c.file) {
			t.Errorf("icon %v, want one named for %s", c.icon, c.file)
			continue
		}
		if !strings.Contains(string(c.icon.Content()), "<path") {
			t.Errorf("%s has no path", c.file)
		}
	}
	if theme.FavoriteIcon().Name() == theme.FavoriteBorderIcon().Name() {
		t.Error("filled and outlined hearts are the same icon")
	}
}

// The bookmark icons are their own files, themed like the rest (#968).
func TestBookmarkIcons(t *testing.T) {
	for _, c := range []struct {
		icon bellui.Resource
		file string
	}{{theme.BookmarkIcon(), "bookmark.svg"}, {theme.BookmarkBorderIcon(), "bookmark-border.svg"}} {
		if c.icon == nil || !strings.HasSuffix(c.icon.Name(), c.file) {
			t.Errorf("icon %v, want one named for %s", c.icon, c.file)
			continue
		}
		if !strings.Contains(string(c.icon.Content()), "<path") {
			t.Errorf("%s has no path", c.file)
		}
	}
	if theme.BookmarkIcon().Name() == theme.BookmarkBorderIcon().Name() {
		t.Error("filled and outlined bookmarks are the same icon")
	}
}

// The notifications icon is its own file, themed like the rest (#1104).
func TestNotificationsIcon(t *testing.T) {
	icon := theme.NotificationsIcon()
	if icon == nil || !strings.HasSuffix(icon.Name(), "notifications.svg") {
		t.Fatalf("icon %v, want one named for notifications.svg", icon)
	}
	if !strings.Contains(string(icon.Content()), "<path") {
		t.Error("notifications.svg has no path")
	}
	if _, ok := icon.(*theme.ThemedResource); !ok {
		t.Errorf("icon is %T, want a *theme.ThemedResource so it takes the theme's colour", icon)
	}
}

// The closed-captions icons are their own files, themed like the rest:
// filled for captions on, outlined for off (#1191).
func TestClosedCaptionIcons(t *testing.T) {
	for _, c := range []struct {
		icon bellui.Resource
		file string
	}{
		{theme.ClosedCaptionIcon(), "closed-caption.svg"},
		{theme.ClosedCaptionOffIcon(), "closed-caption-off.svg"},
	} {
		if c.icon == nil || !strings.HasSuffix(c.icon.Name(), c.file) {
			t.Fatalf("icon %v, want one named for %s", c.icon, c.file)
		}
		if !strings.Contains(string(c.icon.Content()), "<path") {
			t.Errorf("%s has no path", c.file)
		}
		if _, ok := c.icon.(*theme.ThemedResource); !ok {
			t.Errorf("%s is %T, want a *theme.ThemedResource so it takes the theme's colour", c.file, c.icon)
		}
	}
	if theme.ClosedCaptionIcon().Name() == theme.ClosedCaptionOffIcon().Name() {
		t.Error("captions on and off are the same icon")
	}
}

// ContentClearIcon, ViewRestoreIcon and ZoomFitIcon are their own files,
// Material's clear, fullscreen_exit and fit_screen, rather than borrowing
// another icon's (#1309). Material has no zoom_fit; fit_screen is the
// drawing chosen for ZoomFitIcon on #1309.
//
// One pair still looks the same, by Material's design: Material draws clear
// and close with the same path, and CancelIcon is that X (tabs, chips, search
// fields and dialogs use it as a close mark). sameDrawing pins it.
func TestClearRestoreAndZoomFitIconsAreTheirOwnFiles(t *testing.T) {
	for _, c := range []struct {
		icon, other bellui.Resource
		file        string
		path        string // Material Icons' path, from its 24px SVG
		sameDrawing bool   // other draws path too
	}{
		{
			theme.ContentClearIcon(), theme.CancelIcon(), "clear.svg",
			"M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z",
			true,
		},
		{
			theme.ViewRestoreIcon(), theme.ZoomFitIcon(), "fullscreen-exit.svg",
			"M5 16h3v3h2v-5H5v2zm3-8H5v2h5V5H8v3zm6 11h2v-3h3v-2h-5v5zm2-11V5h-2v5h5V8h-3z",
			false,
		},
		{
			theme.ZoomFitIcon(), theme.ViewRestoreIcon(), "view-zoom-fit.svg",
			"M17 4h3c1.1 0 2 .9 2 2v2h-2V6h-3V4zM4 8V6h3V4H4c-1.1 0-2 .9-2 2v2h2zm16 8v2h-3v2h3c1.1 0 2-.9 2-2v-2h-2zM7 18H4v-2H2v2c0 1.1.9 2 2 2h3v-2zM18 8H6v8h12V8z",
			false,
		},
	} {
		if !strings.HasSuffix(c.icon.Name(), "_"+c.file) {
			t.Errorf("icon %s, want one named for %s", c.icon.Name(), c.file)
		}
		if c.icon.Name() == c.other.Name() {
			t.Errorf("%s shares its file with %s", c.icon.Name(), c.other.Name())
		}
		if _, ok := c.icon.(*theme.ThemedResource); !ok {
			t.Errorf("%s is %T, want a *theme.ThemedResource so it takes the theme's colour", c.file, c.icon)
		}
		if !strings.Contains(string(c.icon.Content()), `d="`+c.path+`"`) {
			t.Errorf("%s does not draw Material's path", c.file)
		}
		if got := strings.Contains(string(c.other.Content()), `d="`+c.path+`"`); got != c.sameDrawing {
			t.Errorf("%s draws %s's path: %v, want %v", c.other.Name(), c.file, got, c.sameDrawing)
		}
	}
}

// The icons for an in-app purchase flow (subscriptions and paid features)
// are their own files, themed like the rest (#1303).
func TestPurchaseIcons(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range []struct {
		icon bellui.Resource
		file string
	}{
		{theme.ShoppingCartIcon(), "shopping-cart.svg"},
		{theme.AddShoppingCartIcon(), "add-shopping-cart.svg"},
		{theme.StorefrontIcon(), "storefront.svg"},
		{theme.ShoppingBagIcon(), "shopping-bag.svg"},
		{theme.WorkspacePremiumIcon(), "workspace-premium.svg"},
		{theme.DiamondIcon(), "diamond.svg"},
		{theme.AutorenewIcon(), "autorenew.svg"},
		{theme.CardMembershipIcon(), "card-membership.svg"},
		{theme.CreditCardIcon(), "credit-card.svg"},
		{theme.ReceiptLongIcon(), "receipt-long.svg"},
		{theme.LockIcon(), "lock.svg"},
	} {
		if c.icon == nil || !strings.HasSuffix(c.icon.Name(), c.file) {
			t.Fatalf("icon %v, want one named for %s", c.icon, c.file)
		}
		// The diamond is drawn with polygons, the rest with paths.
		if content := string(c.icon.Content()); !strings.Contains(content, "<path") && !strings.Contains(content, "<polygon") {
			t.Errorf("%s has no shape", c.file)
		}
		if _, ok := c.icon.(*theme.ThemedResource); !ok {
			t.Errorf("%s is %T, want a *theme.ThemedResource so it takes the theme's colour", c.file, c.icon)
		}
		if seen[c.icon.Name()] {
			t.Errorf("%s is listed twice", c.file)
		}
		seen[c.icon.Name()] = true
	}
}

// The blocked-contact icon is its own file, themed like the rest, and draws
// the account icon's person with a block sign beside it (#1485).
func TestAccountCancelIcon(t *testing.T) {
	icon := theme.AccountCancelIcon()
	if icon == nil || !strings.HasSuffix(icon.Name(), "account_cancel.svg") {
		t.Fatalf("icon %v, want one named for account_cancel.svg", icon)
	}
	if !strings.Contains(string(icon.Content()), "<path") {
		t.Error("account_cancel.svg has no shape")
	}
	if _, ok := icon.(*theme.ThemedResource); !ok {
		t.Errorf("account_cancel.svg is %T, want a *theme.ThemedResource so it takes the theme's colour", icon)
	}
	if icon.Name() == theme.AccountIcon().Name() {
		t.Error("the blocked-contact icon is the plain account icon")
	}
}

// The share icon is its own file, themed like the rest (#1475).
func TestShareIcon(t *testing.T) {
	icon := theme.ShareIcon()
	if icon == nil || !strings.HasSuffix(icon.Name(), "share.svg") {
		t.Fatalf("icon %v, want one named for share.svg", icon)
	}
	if !strings.Contains(string(icon.Content()), "<path") {
		t.Error("share.svg has no shape")
	}
	if _, ok := icon.(*theme.ThemedResource); !ok {
		t.Errorf("share.svg is %T, want a *theme.ThemedResource so it takes the theme's colour", icon)
	}
}

// The icons for navigation destinations about a place, people and a child
// are their own files, themed like the rest (#1155).
func TestNavigationDestinationIcons(t *testing.T) {
	bellui.CurrentApp().Settings().SetTheme(theme.LightTheme())
	r, g, b, _ := theme.LightTheme().Color(theme.ColorNameForeground, theme.VariantLight).RGBA()
	want := fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
	checked := map[string]int{}
	for file, icon := range map[string]bellui.Resource{
		"place.svg":  theme.PlaceIcon(),
		"people.svg": theme.PeopleIcon(),
		"child.svg":  theme.ChildIcon(),
	} {
		if icon == nil || !strings.HasSuffix(icon.Name(), file) {
			t.Errorf("icon %v, want one named for %s", icon, file)
			continue
		}
		if _, ok := icon.(*theme.ThemedResource); !ok {
			t.Errorf("%s is %T, want a *theme.ThemedResource so it takes the theme's colour", file, icon)
		}
		content := string(icon.Content())
		if !strings.Contains(content, "<path") {
			t.Errorf("%s has no path", file)
		}
		// Every shape takes the theme's colour, the child's eyes (circles) too.
		for _, shape := range []string{"<path", "<circle"} {
			for _, part := range strings.Split(content, shape)[1:] {
				el := part[:strings.Index(part, ">")]
				if strings.Contains(el, `fill="none"`) {
					continue
				}
				if !strings.Contains(strings.ToLower(el), want) {
					t.Errorf("%s: a %s> is not in the theme's colour %s: %s", file, shape, want, el)
				}
				checked[file+shape]++
			}
		}
	}
	assert.Equal(t, 2, checked["child.svg<circle"], "the child's two eyes were not checked")
	assert.Positive(t, checked["place.svg<path"])
	assert.Positive(t, checked["people.svg<path"])
}
