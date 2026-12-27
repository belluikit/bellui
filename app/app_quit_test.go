package app

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/test"
)

// quitDriver counts Quit calls and, when keep is set, reports that the
// platform owns the app's lifecycle, as the mobile driver does.
type quitDriver struct {
	bellui.Driver
	keep  bool
	quits int
}

func (d *quitDriver) Quit()                  { d.quits++ }
func (d *quitDriver) QuitKeepsWindows() bool { return d.keep }

// On Android and iOS the process outlives Quit, so closing the windows left
// an app that showed nothing and looked crashed (#1537). A driver that keeps
// its windows gets Quit and nothing else.
func TestBelluiApp_QuitKeepsWindowsWhenTheDriverSaysSo(t *testing.T) {
	drv := &quitDriver{Driver: test.NewDriver(), keep: true}
	a := newAppWithDriver(drv, test.NewClipboard(), "io.bellui.test")
	w := a.NewWindow("kept")

	a.Quit()

	assert.Equal(t, 1, drv.quits)
	assert.Contains(t, drv.AllWindows(), w, "Quit closed a window the platform keeps")
}

// The desktop path is unchanged: windows close, then the driver quits.
func TestBelluiApp_QuitClosesWindowsOtherwise(t *testing.T) {
	drv := &quitDriver{Driver: test.NewDriver()}
	a := newAppWithDriver(drv, test.NewClipboard(), "io.bellui.test")
	w := a.NewWindow("closed")

	a.Quit()

	assert.Equal(t, 1, drv.quits)
	assert.NotContains(t, drv.AllWindows(), w)
}
