package dialog

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	intrepo "github.com/belluikit/bellui/v2/internal/repository"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/storage/repository"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// stallingFileRepo is the file repository with one folder whose readability
// check never returns until released, as a cloud-drive shortcut did (#1889).
// The folder is matched by name: a URI's path uses forward slashes on
// Windows, where filepath.Join's do not.
type stallingFileRepo struct {
	*intrepo.FileRepository
	stall   string
	release chan struct{}
}

func (r *stallingFileRepo) CanList(u bellui.URI) (bool, error) {
	if u.Name() == r.stall {
		<-r.release
	}
	return r.FileRepository.CanList(u)
}

// Showing a folder must not open each of its subfolders first: one open that
// waits froze the dialog, and the app with it (#1889). The waiting folder is
// still listed as a folder; whether it can be read is checked on entering it.
func TestFileDialog_ShowDoesNotOpenEverySubfolder(t *testing.T) {
	test.NewTempApp(t)
	dir := t.TempDir()
	const stall = "cloud drive"
	require.NoError(t, os.Mkdir(filepath.Join(dir, stall), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "note.txt"), nil, 0o600))

	orig, err := repository.ForScheme("file")
	require.NoError(t, err)
	fileRepo, ok := orig.(*intrepo.FileRepository)
	require.True(t, ok, "the file scheme is served by FileRepository")
	release := make(chan struct{})
	var once sync.Once
	unstall := func() { once.Do(func() { close(release) }) }
	repository.Register("file", &stallingFileRepo{FileRepository: fileRepo, stall: stall, release: release})
	t.Cleanup(func() {
		unstall()
		repository.Register("file", orig)
	})

	w := test.NewWindow(widget.NewLabel("x"))
	defer w.Close()
	d := NewFileOpen(func(bellui.URIReadCloser, error) {}, w)
	start, err := storage.ListerForURI(storage.NewFileURI(dir))
	require.NoError(t, err)
	d.SetLocation(start)

	shown := make(chan struct{})
	go func() {
		bellui.DoAndWait(d.Show)
		close(shown)
	}()
	select {
	case <-shown:
	case <-time.After(10 * time.Second):
		unstall()
		<-shown
		t.Fatal("Show waited for a subfolder's readability check")
	}

	require.NotNil(t, d.dialog)
	var listed bellui.URI
	for _, u := range d.dialog.data {
		if u.Name() == stall {
			listed = u
		}
	}
	require.NotNil(t, listed, "the folder is listed")
	_, isFolder := listed.(bellui.ListableURI)
	assert.True(t, isFolder, "and listed as a folder")
}
