// Package repository provides primitives for working with storage repositories.
package repository

import (
	"fmt"
	"strings"
	"sync"

	"github.com/belluikit/bellui/v2"
)

// repositoryTable stores the mapping of schemes to Repository implementations.
// It should only ever be used by ForURI() and Register(), under
// repositoryLock: a background goroutine (a directory listing, say) can look a
// scheme up while a new app registers its repositories.
var (
	repositoryTable = map[string]Repository{}
	repositoryLock  sync.RWMutex
)

// Repository represents a storage repository, which is a set of methods which
// implement specific functions on a URI. Repositories are registered to handle
// specific URI schemes, and the higher-level functions that operate on URIs
// internally look up an appropriate method from the relevant Repository.
//
// The repository interface includes only methods which must be implemented at
// a minimum. Without implementing all of the methods in this interface, a URI
// would not be usable in a useful way. Additional functionality can be exposed
// by using interfaces which extend Repository.
//
// Repositories are registered to handle a specific URI scheme (or schemes)
// using the Register() method. When a higher-level URI function such as
// storage.Copy() is called, the storage package will internally look up
// the repository associated with the scheme of the URI, then it will use
// a type assertion to check if the repository implements CopyableRepository.
// If so, the Copy() function will be run from the repository, otherwise
// storage.Copy() will return NotSupportedError. This works similarly for
// all other methods in repository-related interfaces.
//
// Note that a repository can be registered for multiple URI schemes. In such
// cases, the repository must internally select and implement the correct
// behavior for each URI scheme.
//
// A repository will only ever need to handle URIs with schemes for which it
// was registered, with the exception that functions with more than 1 operand
// such as Copy() and Move(), in which cases only the first operand is
// guaranteed to match a scheme for which the repository is registered.
//
// NOTE: most developers who use Bellui should *not* generally attempt to
// call repository methods directly. You should use the methods in the storage
// package, which will automatically detect the scheme of a URI and call into
// the appropriate repository.
//
// Since: 1.0
type Repository interface {
	// Exists will be used to implement calls to storage.Exists() for the
	// registered scheme of this repository.
	//
	// Since: 1.0
	Exists(u bellui.URI) (bool, error)

	// Reader will be used to implement calls to storage.Reader()
	// for the registered scheme of this repository.
	//
	// Since: 1.0
	Reader(u bellui.URI) (bellui.URIReadCloser, error)

	// CanRead will be used to implement calls to storage.CanRead() for the
	// registered scheme of this repository.
	//
	// Since: 1.0
	CanRead(u bellui.URI) (bool, error)

	// Destroy is called when the repository is un-registered from a given
	// URI scheme.
	//
	// The string parameter will be the URI scheme that the repository was
	// registered for. This may be useful for repositories that need to
	// handle more than one URI scheme internally.
	//
	// Since: 1.0
	Destroy(string)
}

// WatchableRepository is an extension of the Repository interface for
// repositories that can notify about changes to the items their URIs
// reference. The file repository implements it using operating system file
// notifications; custom repositories may implement it to make widgets like
// FileTree refresh automatically when their backing store changes.
//
// Since: 1.0
type WatchableRepository interface {
	Repository

	// WatchURI registers fn to be called whenever the item the given URI
	// references changes; for a listable URI that includes its children
	// being created, removed or renamed. fn may be invoked from any
	// goroutine — use bellui.Do to touch UI state from it. The returned
	// cancel function releases the watch; it must be called exactly once.
	WatchURI(u bellui.URI, fn func()) (cancel func(), err error)
}

// CustomURIRepository is an extension of the repository interface which
// allows the behavior of storage.ParseURI to be overridden. This is only
// needed if you wish to generate custom URI types, rather than using Bellui's
// URI implementation and net/url based parsing.
//
// NOTE: even for URIs with non-RFC3986-compliant encoding, the URI MUST begin
// with 'scheme:', or storage.ParseURI() will not be able to determine which
// storage repository to delegate to for parsing.
//
// Since: 1.0
type CustomURIRepository interface {
	Repository

	// ParseURI will be used to implement calls to storage.ParseURI()
	// for the registered scheme of this repository.
	ParseURI(string) (bellui.URI, error)
}

// WritableRepository is an extension of the Repository interface which also
// supports obtaining a writer for URIs of the scheme it is registered to.
//
// Since: 1.0
type WritableRepository interface {
	Repository

	// Writer will be used to implement calls to storage.WriterTo() for
	// the registered scheme of this repository.
	//
	// Since: 1.0
	Writer(u bellui.URI) (bellui.URIWriteCloser, error)

	// CanWrite will be used to implement calls to storage.CanWrite() for
	// the registered scheme of this repository.
	//
	// Since: 1.0
	CanWrite(u bellui.URI) (bool, error)

	// Delete will be used to implement calls to storage.Delete() for the
	// registered scheme of this repository.
	//
	// Since: 1.0
	Delete(u bellui.URI) error
}

// AppendableRepository is an extension of the WritableRepository interface which also
// supports opening a writer for URIs in append mode, without truncating their contents
//
// Since: 1.0
type AppendableRepository interface {
	WritableRepository

	// Appender will be used to call a Writer without truncating the
	// file if it exists
	//
	// Since: 1.0
	Appender(u bellui.URI) (bellui.URIWriteCloser, error)
}

// ListableRepository is an extension of the Repository interface which also
// supports obtaining directory listings (generally analogous to a directory
// listing) for URIs of the scheme it is registered to.
//
// Since: 1.0
type ListableRepository interface {
	Repository

	// CanList will be used to implement calls to storage.Listable() for
	// the registered scheme of this repository.
	//
	// Since: 1.0
	CanList(u bellui.URI) (bool, error)

	// List will be used to implement calls to storage.List() for the
	// registered scheme of this repository.
	//
	// Since: 1.0
	List(u bellui.URI) ([]bellui.URI, error)

	// CreateListable will be used to implement calls to
	// storage.CreateListable() for the registered scheme of this
	// repository.
	//
	// Since: 1.0
	CreateListable(u bellui.URI) error
}

// HierarchicalRepository is an extension of the Repository interface which
// also supports determining the parent and child items of a URI.
//
// Since: 1.0
type HierarchicalRepository interface {
	Repository

	// Parent will be used to implement calls to storage.Parent() for the
	// registered scheme of this repository.
	//
	// A generic implementation is provided in GenericParent(), which
	// is based on the RFC3986 definition of a URI parent.
	//
	// Since: 1.0
	Parent(bellui.URI) (bellui.URI, error)

	// Child will be used to implement calls to storage.Child() for
	// the registered scheme of this repository.
	//
	// A generic implementation is provided in GenericParent(), which
	// is based on RFC3986.
	//
	// Since: 1.0
	Child(bellui.URI, string) (bellui.URI, error)
}

// ChildCreatingRepository is an extension of the Repository interface for
// backends where a child's identity is assigned by the store rather than
// derived from its parent's path, so a child cannot be named before it exists.
//
// Android's Storage Access Framework is the case that forced it (#303): a
// document's ID is opaque and DocumentsContract hands the URI back only when
// the document is created, so Child() has nothing to return for a child that
// is not there yet and CreateListable() has no URI to be given. A repository
// implementing this interface answers both halves in one call.
//
// Repositories that can name a child by path arithmetic have no reason to
// implement it — storage.CreateChild falls back to Child() plus
// CreateListable() or Writer() for them.
//
// Since: 1.1
type ChildCreatingRepository interface {
	Repository

	// CreateChild will be used to implement calls to storage.CreateChild()
	// for the registered scheme of this repository. It creates a child of
	// parent named name — a listable resource (a directory) when listable
	// is true, otherwise an empty one — and returns the URI the store
	// assigned it.
	//
	// It should report an error if a child of that name already exists;
	// callers that want the existing one should ask Child() first.
	//
	// Since: 1.1
	CreateChild(parent bellui.URI, name string, listable bool) (bellui.URI, error)
}

// DeleteAllRepository is an extension of the WritableRepository interface which
// also supports deleting a URI and all its children.
//
// Since: 1.0
type DeleteAllRepository interface {
	WritableRepository

	// DeleteAll will be used to implement calls to storage.DeleteAll() for the
	// registered scheme of this repository.
	//
	// A generic implementation is provided by GenericDeleteAll().
	//
	// Since: 1.0
	DeleteAll(bellui.URI) error
}

// CopyableRepository is an extension of the Repository interface which also
// supports copying referenced resources from one URI to another.
//
// Since: 1.0
type CopyableRepository interface {
	Repository

	// Copy will be used to implement calls to storage.Copy() for the
	// registered scheme of this repository.
	//
	// A generic implementation is provided by GenericCopy().
	//
	// NOTE: the first parameter is the source, the second is the
	// destination.
	//
	// NOTE: if storage.Copy() is given two URIs of different schemes, it
	// is possible that only the source URI will be of the type this
	// repository is registered to handle. In such cases, implementations
	// are suggested to fail-over to GenericCopy().
	//
	// Since: 1.0
	Copy(bellui.URI, bellui.URI) error
}

// MovableRepository is an extension of the Repository interface which also
// supports moving referenced resources from one URI to another.
//
// Note: both Moveable and Movable are correct spellings, but Movable is newer
// and more accepted. Source: https://grammarist.com/spelling/movable-moveable/
//
// Since: 1.0
type MovableRepository interface {
	Repository

	// Move will be used to implement calls to storage.Move() for the
	// registered scheme of this repository.
	//
	// A generic implementation is provided by GenericMove().
	//
	// NOTE: the first parameter is the source, the second is the
	// destination.
	//
	// NOTE: if storage.Move() is given two URIs of different schemes, it
	// is possible that only the source URI will be of the type this
	// repository is registered to handle. In such cases, implementations
	// are suggested to fail-over to GenericMove().
	//
	// Since: 1.0
	Move(bellui.URI, bellui.URI) error
}

// Register registers a storage repository so that operations on URIs of the
// registered scheme will use methods implemented by the relevant repository
// implementation.
//
// Since: 1.0
func Register(scheme string, repository Repository) {
	scheme = strings.ToLower(scheme)

	repositoryLock.Lock()
	prev, ok := repositoryTable[scheme]
	repositoryTable[scheme] = repository
	repositoryLock.Unlock()

	if ok {
		prev.Destroy(scheme)
	}
}

// ForURI returns the Repository instance which is registered to handle URIs of
// the given scheme. This is a helper method that calls ForScheme() on the
// scheme of the given URI.
//
// NOTE: this function is intended to be used specifically by the storage
// package. It generally should not be used outside of the bellui package -
// instead you should use the methods in the storage package.
//
// Since: 1.0
func ForURI(u bellui.URI) (Repository, error) {
	return ForScheme(u.Scheme())
}

// ForScheme returns the Repository instance which is registered to handle URIs
// of the given scheme.
//
// NOTE: this function is intended to be used specifically by the storage
// package. It generally should not be used outside of the bellui package -
// instead you should use the methods in the storage package.
//
// Since: 1.0
func ForScheme(scheme string) (Repository, error) {
	repositoryLock.RLock()
	repo, ok := repositoryTable[scheme]
	repositoryLock.RUnlock()
	if !ok {
		return nil, fmt.Errorf("no repository registered for scheme '%s'", scheme)
	}

	return repo, nil
}
