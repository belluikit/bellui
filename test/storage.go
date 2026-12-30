package test

import (
	"os"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal"
	"github.com/belluikit/bellui/v2/storage"
)

type testStorage struct {
	*internal.Docs
}

func (s *testStorage) RootURI() bellui.URI {
	return storage.NewFileURI(os.TempDir())
}

func (s *testStorage) docRootURI() (bellui.URI, error) {
	return storage.Child(s.RootURI(), "Documents")
}
