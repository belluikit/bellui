package dialog

import (
	"testing"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// A dialog without a title reserves no title row: its content starts at the
// top padding, and its minimum height doesn't count an empty line (#1700). A
// titled one keeps the row, and the icon is as tall either way.
func TestDialogWithoutTitleHasNoTitleRow(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, container.NewStack())
	content := widget.NewLabel("A subscription brings a new song every day.")

	untitled := NewCustomWithoutButtons("", content, w)
	untitled.Show()
	defer untitled.Hide()
	body := untitled.dialog.body
	body.Refresh()
	untitledMin := body.MinSize()
	body.Resize(untitledMin)
	untitledTop := content.Position().Y
	untitledIcon := body.Objects()[0].Size().Height
	untitled.Hide()

	titledContent := widget.NewLabel("A subscription brings a new song every day.")
	titled := NewCustomWithoutButtons("Subscription", titledContent, w)
	titled.Show()
	defer titled.Hide()
	tbody := titled.dialog.body
	titledMin := tbody.MinSize()
	tbody.Resize(titledMin)
	titledTop := titledContent.Position().Y
	titleRow := tbody.Objects()[4].MinSize().Height

	if untitledTop != padHeight {
		t.Errorf("untitled: content at y %v, want the top padding %v", untitledTop, float32(padHeight))
	}
	if titledTop != titleRow+padHeight {
		t.Errorf("titled: content at y %v, want below the title row, %v", titledTop, titleRow+padHeight)
	}
	if d := titledMin.Height - untitledMin.Height; d != titleRow {
		t.Errorf("titled is %v taller than untitled, want the title row's %v", d, titleRow)
	}
	if icon := tbody.Objects()[0].Size().Height; icon != untitledIcon {
		t.Errorf("icon %v tall with a title, %v without: want the same", icon, untitledIcon)
	}
	if titleRow <= 0 {
		t.Fatalf("the title row measured %v: the test measured nothing", titleRow)
	}
	t.Logf("title row %v; content at y %v untitled, %v titled", titleRow, untitledTop, titledTop)
}
