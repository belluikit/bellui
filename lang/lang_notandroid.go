//go:build !android

package lang

func initRuntime() {}

// systemLocalesReady: the system can be asked at any time off Android. A
// variable so the tests can take the Android path.
var systemLocalesReady = func() bool { return true }

// systemForcesRTL: only Android has a switch that forces every app
// right-to-left (#1912). A variable so the tests can turn it on.
var systemForcesRTL = func() bool { return false }
