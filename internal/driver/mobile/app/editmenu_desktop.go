//go:build !android && !ios

package app

// EditMenuAvailable reports whether the platform has its own edit menu for
// text. The host build, used for tests and vet, has none.
func EditMenuAvailable() bool { return false }

// ShowEditMenu does nothing on the host.
func ShowEditMenu(menu int, labels []string, x, y, w, h int) {}

// HideEditMenu does nothing on the host.
func HideEditMenu() {}
