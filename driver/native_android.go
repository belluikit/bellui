//go:build android

package driver

import "github.com/belluikit/bellui/v2/internal/driver/mobile/app"

// RunNative provides a way to execute code within the platform-specific runtime context for various runtimes.
// On Android this provides the JVM pointers required to execute various NDK calls or use JNI APIs.
//
// Since: 1.0
func RunNative(fn func(any) error) error {
	return app.RunOnJVM(func(vm, env, ctx uintptr) error {
		data := &AndroidContext{VM: vm, Env: env, Ctx: ctx}
		return fn(data)
	})
}
