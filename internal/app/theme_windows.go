//go:build !android && !ios && !wasm

package app

import (
	"errors"
	"sync"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/theme"
)

const themeRegKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Themes\Personalize`

// DefaultVariant returns the systems default bellui.ThemeVariant.
// Normally, you should not need this. It is extracted out of the root app package to give the
// settings app access to it.
func DefaultVariant() bellui.ThemeVariant {
	if isDark() {
		return theme.VariantDark
	}
	return theme.VariantLight
}

func isDark() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, themeRegKey, registry.QUERY_VALUE)
	if err != nil { // older version of Windows will not have this key
		return false
	}
	defer k.Close()

	useLight, _, err := k.GetIntegerValue("AppsUseLightTheme")
	if err != nil { // older version of Windows will not have this value
		return false
	}

	return useLight == 0
}

// WatchTheme calls onChanged when the Windows dark/light theme changes, until
// stop is called. It returns a no-op stop if the theme key cannot be watched.
func WatchTheme(onChanged func()) (stop func()) {
	k, err := registry.OpenKey(registry.CURRENT_USER, themeRegKey, windows.KEY_NOTIFY|registry.QUERY_VALUE)
	if err != nil {
		return func() {} // on older versions of windows the key may not exist
	}
	stop, _, err = watchKey(k, onChanged)
	if err != nil {
		k.Close()
		bellui.LogError("Unable to watch the Windows theme", err)
		return func() {}
	}
	return stop
}

// watchKey calls onChanged each time a value of k changes, from a goroutine
// of its own, until stop is called or the key can no longer be watched (it
// was deleted, say). The goroutine closes k when it ends, and done closes.
//
// It waits on an event rather than in a blocking RegNotifyChangeKeyValue, so
// that stop can end the wait, and it ends on a registration error. It
// ignored that error before, so a deleted key failed every call at once and
// the loop spun, flooding onChanged (#1820).
func watchKey(k registry.Key, onChanged func()) (stop func(), done <-chan struct{}, err error) {
	changed, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return nil, nil, err
	}
	// Registered before watchKey returns, so no change after that is missed;
	// re-registered before each onChanged, so neither is a change made while
	// onChanged reads the key.
	register := func() error {
		const filter = windows.REG_NOTIFY_CHANGE_NAME | windows.REG_NOTIFY_CHANGE_LAST_SET |
			windows.REG_NOTIFY_THREAD_AGNOSTIC // a goroutine can change threads
		return windows.RegNotifyChangeKeyValue(windows.Handle(k), false, filter, changed, true)
	}
	if err := register(); err != nil {
		windows.CloseHandle(changed)
		return nil, nil, err
	}
	stopEv, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		windows.CloseHandle(changed)
		return nil, nil, err
	}

	// stopEv is closed by the goroutine as it ends; mu keeps stop from
	// setting it after that.
	var mu sync.Mutex
	ended := false
	stop = func() {
		mu.Lock()
		defer mu.Unlock()
		if !ended {
			windows.SetEvent(stopEv)
		}
	}

	finished := make(chan struct{})
	go func() {
		defer close(finished)
		defer func() {
			mu.Lock()
			ended = true
			windows.CloseHandle(stopEv)
			mu.Unlock()
			windows.CloseHandle(changed)
			k.Close()
		}()
		for {
			ev, err := windows.WaitForMultipleObjects([]windows.Handle{stopEv, changed}, false, windows.INFINITE)
			if err != nil || ev != windows.WAIT_OBJECT_0+1 {
				return
			}
			if err := register(); err != nil {
				if !errors.Is(err, windows.ERROR_KEY_DELETED) {
					bellui.LogError("Stopped watching the Windows theme", err)
				}
				return
			}
			onChanged()
		}
	}()
	return stop, finished, nil
}
