package tree

import (
	"testing"
	"unsafe"
)

func TestNodeSize(t *testing.T) { t.Logf("a node is %d bytes", unsafe.Sizeof(Node{})) }
