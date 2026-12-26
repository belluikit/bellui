//go:build !ci && !legacy && !wasm && !tinygo && !noos && !tamago

package app

/*
#cgo LDFLAGS: -framework Foundation -framework UserNotifications
*/
import "C"
