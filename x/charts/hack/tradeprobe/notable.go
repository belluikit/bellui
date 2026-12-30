//go:build notable

package main

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/widget"
)

// newTable stands in for the table, for when x/charts is on a version of the
// toolkit that x/tables has not been ported to (#2127).
func newTable() core.CanvasObject { return widget.NewLabel("built without the table") }

func refreshTable() {}
