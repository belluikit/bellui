//go:build v2nolock

package v2mode

// CanvasLocks is off: one goroutine owns the tree.
const CanvasLocks = false
