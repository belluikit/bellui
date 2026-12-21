package app

import "C"

// EditMenuActionEvent reports that the user picked item Index of the edit menu
// that ShowEditMenu showed as menu Menu (#2034).
type EditMenuActionEvent struct {
	Menu, Index int
}

// EditMenuDismissedEvent reports that edit menu Menu closed, whether by a
// pick, a touch outside it, or HideEditMenu.
type EditMenuDismissedEvent struct {
	Menu int
}

//export editMenuAction
func editMenuAction(menu, index C.int) {
	theApp.events.In() <- EditMenuActionEvent{Menu: int(menu), Index: int(index)}
}

//export editMenuDismissed
func editMenuDismissed(menu C.int) {
	theApp.events.In() <- EditMenuDismissedEvent{Menu: int(menu)}
}
