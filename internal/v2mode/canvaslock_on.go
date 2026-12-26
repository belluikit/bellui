//go:build !v2nolock

package v2mode

// CanvasLocks: canvas objects lock each read and write, as in v1.
const CanvasLocks = true
