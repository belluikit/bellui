//go:build !ios

package main

// screenScales has no UIScreen to read off iOS.
func screenScales() (scale, native float64) { return 0, 0 }
