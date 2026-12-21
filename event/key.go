package event

// KeyName represents the name of a key that has been pressed.
type KeyName string

const (
	KeyEscape       KeyName = "Escape"
	KeyReturn       KeyName = "Return"
	KeyTab          KeyName = "Tab"
	KeyBackspace    KeyName = "BackSpace"
	KeyInsert       KeyName = "Insert"
	KeyDelete       KeyName = "Delete"
	KeyRight        KeyName = "Right"
	KeyLeft         KeyName = "Left"
	KeyDown         KeyName = "Down"
	KeyUp           KeyName = "Up"
	KeyPageUp       KeyName = "Prior"
	KeyPageDown     KeyName = "Next"
	KeyHome         KeyName = "Home"
	KeyEnd          KeyName = "End"
	KeyF1           KeyName = "F1"
	KeyF2           KeyName = "F2"
	KeyF3           KeyName = "F3"
	KeyF4           KeyName = "F4"
	KeyF5           KeyName = "F5"
	KeyF6           KeyName = "F6"
	KeyF7           KeyName = "F7"
	KeyF8           KeyName = "F8"
	KeyF9           KeyName = "F9"
	KeyF10          KeyName = "F10"
	KeyF11          KeyName = "F11"
	KeyF12          KeyName = "F12"
	KeyEnter        KeyName = "KP_Enter"
	Key0            KeyName = "0"
	Key1            KeyName = "1"
	Key2            KeyName = "2"
	Key3            KeyName = "3"
	Key4            KeyName = "4"
	Key5            KeyName = "5"
	Key6            KeyName = "6"
	Key7            KeyName = "7"
	Key8            KeyName = "8"
	Key9            KeyName = "9"
	KeyA            KeyName = "A"
	KeyB            KeyName = "B"
	KeyC            KeyName = "C"
	KeyD            KeyName = "D"
	KeyE            KeyName = "E"
	KeyF            KeyName = "F"
	KeyG            KeyName = "G"
	KeyH            KeyName = "H"
	KeyI            KeyName = "I"
	KeyJ            KeyName = "J"
	KeyK            KeyName = "K"
	KeyL            KeyName = "L"
	KeyM            KeyName = "M"
	KeyN            KeyName = "N"
	KeyO            KeyName = "O"
	KeyP            KeyName = "P"
	KeyQ            KeyName = "Q"
	KeyR            KeyName = "R"
	KeyS            KeyName = "S"
	KeyT            KeyName = "T"
	KeyU            KeyName = "U"
	KeyV            KeyName = "V"
	KeyW            KeyName = "W"
	KeyX            KeyName = "X"
	KeyY            KeyName = "Y"
	KeyZ            KeyName = "Z"
	KeySpace        KeyName = "Space"
	KeyApostrophe   KeyName = "'"
	KeyComma        KeyName = ","
	KeyMinus        KeyName = "-"
	KeyPeriod       KeyName = "."
	KeySlash        KeyName = "/"
	KeyBackslash    KeyName = "\\"
	KeyLeftBracket  KeyName = "["
	KeyRightBracket KeyName = "]"
	KeySemicolon    KeyName = ";"
	KeyEqual        KeyName = "="
	KeyAsterisk     KeyName = "*"
	KeyPlus         KeyName = "+"
	KeyBackTick     KeyName = "`"
	KeyUnknown      KeyName = ""
)

// KeyModifier represents any modifier key (shift etc.) being pressed with a key.
type KeyModifier int

const (
	KeyModifierShift KeyModifier = 1 << iota
	KeyModifierControl
	KeyModifierAlt
	// KeyModifierSuper is the Command key on Apple devices and the Windows key
	// on a PC keyboard. Android keeps that key's combinations for itself, so no
	// key event or shortcut with this modifier reaches an app there.
	KeyModifierSuper
)
