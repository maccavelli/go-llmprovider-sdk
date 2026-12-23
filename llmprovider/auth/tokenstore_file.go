package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	iofs "io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/filelock"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/ownerperm"
)

// maxTokenFileBytes bounds a session file on Load (0016-MADR D3).
const maxTokenFileBytes = 64 << 10

// lockWait is how long a refresh waits for another holder's lock before it
// gives up with a retryable error (0016-MADR amendment A2). It outlasts the
// longest refresh a holder may make, 45.6 s, and its save (0068-MADR D3).
const lockWait = 60 * time.Second

// FileTokenStore persists one OAuth session per provider in a directory.
// Writes are durable (0016-MADR D3), and a refresh holds an OS file lock
// beside the session so two processes never spend the same refresh token
// (0016-MADR amendment A2; 0026-MADR F13). It keeps nothing in memory but
// Dir, so it is safe for concurrent use while Dir is unchanged: a save writes
// a new file and renames it into place, and the refresh lock excludes the
// process's other callers as it does other processes'.
type FileTokenStore struct {
	Dir string

	// wait bounds LockRefresh; zero is lockWait. Tests shorten it.
	wait time.Duration
}

// NewFileTokenStore creates the token directory when needed and makes it
// private to the current user with [ownerperm.EnsureDir], passing no option
// (0103-MADR D5): mode 0700 on Unix, every group and other bit removed and
// an owner bit restored; on Windows the user as owner and a protected DACL
// whose one entry, the user's, the directory's files inherit. A directory
// already private is not written. The directory itself is never followed if
// it is a link, and one another account owns is refused; on Windows one
// owned by Administrators is taken over only when no component of its path
// is a link.
//
// An empty dir is a plain error. Any other refusal is a "FileTokenStore
// mkdir:" error wrapping ownerperm's *fs.PathError, whose kind errors.Is and
// errors.As reach: [ownerperm.ErrLink] for a link, or for a linked parent of
// an Administrators-owned directory; [ownerperm.ErrWrongKind] for a file; a
// *[ownerperm.ForeignOwnerError] for another account's directory; and the
// operating system's error, such as one matching fs.ErrPermission, or a
// chmod refused on a read-only volume. A directory under a file gives, on
// Unix, ownerperm's own error wrapping ENOTDIR, and on Windows an error
// wrapping the filesystem's *fs.PathError.
//
// Upgrading from v1.35.2 (0103-MADR D7): a token directory with group or
// other bits becomes 0700; on Windows, a linked token directory, or one
// another account owns, is refused where it was followed or taken over
// before (point the store at the link's target, or take ownership with
// takeown); every process sharing one directory should be upgraded together.
func NewFileTokenStore(dir string) (*FileTokenStore, error) {
	if dir == "" {
		return nil, fmt.Errorf("FileTokenStore: empty dir")
	}
	if err := tokenStoreMkdir(dir); err != nil {
		return nil, fmt.Errorf("FileTokenStore mkdir: %w", err)
	}
	return &FileTokenStore{Dir: dir}, nil
}

func (fs *FileTokenStore) path(provider llmprovider.ProviderID) string {
	return filepath.Join(fs.Dir, string(provider)+".json")
}

// Load reads a provider session, returning nil when no token file exists. A
// file larger than 64 KiB is refused.
func (fs *FileTokenStore) Load(ctx context.Context, provider llmprovider.ProviderID) (*OAuthSession, error) {
	if err := validateProviderID(provider); err != nil {
		return nil, err
	}
	data, err := readBounded(fs.path(provider), maxTokenFileBytes)
	if err != nil {
		if errors.Is(err, iofs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("FileTokenStore read: %w", err)
	}
	var rec fileRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, fmt.Errorf("FileTokenStore decode: %w", err)
	}
	s := &OAuthSession{
		Provider:  rec.Provider,
		Access:    rec.Access,
		Refresh:   rec.Refresh,
		Expiry:    rec.Expiry,
		Issuer:    rec.Issuer,
		ClientID:  rec.ClientID,
		AccountID: rec.AccountID,
		FedRAMP:   rec.FedRAMP,
		TokenURL:  rec.TokenURL,
		Resource:  rec.Resource,
		Scope:     rec.Scope,
		IDToken:   rec.IDToken,
		HostID:    rec.HostID,
		Kind:      rec.Kind,
		Consents:  rec.Consents,
	}
	s.storedRefresh = rec.Refresh // what this store holds (0026-MADR F1)
	s.Store = fs
	return s, nil
}

// tooLargeError is readBounded's refusal of a file over its bound. Its text is
// what readBounded has always said; the type lets a caller tell it from any
// other read error. A session file's Load returns it as a read error, as it
// always has; a client record's LoadClient, which R-14 treats as corruption,
// marks it undecodable (0082-MADR, fifth amendment).
type tooLargeError struct {
	name  string
	limit int64
}

func (e *tooLargeError) Error() string {
	return fmt.Sprintf("%s is larger than %d bytes", e.name, e.limit)
}

// readBounded reads path, failing when it holds more than limit bytes, with a
// *tooLargeError. It
// opens the file shared, so a save's rename is never refused while it reads
// (0026-MADR F42).
func readBounded(path string, limit int64) (data []byte, err error) {
	f, err := openShared(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	data, err = io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, &tooLargeError{name: filepath.Base(path), limit: limit}
	}
	return data, nil
}

// tokenStoreBeforeWrite and tokenStoreRename are seams for tests: the first
// observes the temp file before its first byte, the second plants a rename
// failure. tokenStoreMkdir and tokenStoreRestrict keep the directory and each
// temp file or .oslock private to the current user through
// llmprovider/ownerperm's EnsureDir and SecureFile, with no option: mode
// 0o700 and 0o600 on Unix, the user as owner and a protected DACL on
// Windows (0103-MADR D5); tests observe them.
var (
	tokenStoreBeforeWrite = func(string) {}
	tokenStoreRename      = renameInDir
	tokenStoreMkdir       = func(dir string) error { return ownerperm.EnsureDir(dir) }
	tokenStoreRestrict    = func(f *os.File) error { return ownerperm.SecureFile(f) }
)

// renameInDir renames oldPath to newPath, both in one directory, through an
// os.Root on it. On Windows that is a POSIX-semantics rename, which replaces a
// file another process holds open for reading, as long as the reader shares
// delete access, as openShared does; os.Rename is refused there with "Access
// is denied" (0026-MADR F42, deviation D3). On Unix it is renameat.
func renameInDir(oldPath, newPath string) error {
	root, err := os.OpenRoot(filepath.Dir(newPath))
	if err != nil {
		return err
	}
	defer func() { ignoreOAuthError(root.Close()) }()
	return root.Rename(filepath.Base(oldPath), filepath.Base(newPath))
}

// Save durably replaces a provider session file: a temp file in the store
// directory, made private to the current user with [ownerperm.SecureFile]
// before any byte is written (mode 0600 on Unix; on Windows the user as
// owner and a protected DACL; 0103-MADR D5), then write, fsync, close,
// rename, and an fsync of the directory where the platform allows it
// (0016-MADR D3). On any failure the previous file is intact and the temp
// file is removed.
func (fs *FileTokenStore) Save(ctx context.Context, provider llmprovider.ProviderID, s *OAuthSession) (err error) {
	if err := validateProviderID(provider); err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("FileTokenStore Save: nil session")
	}
	// s may be a live session that a refresh is adopting into: read a copy
	// taken under its lock (0074-PLAN Phase 7 step 6).
	s = s.snapshot()
	rec := fileRecord{
		Provider:  provider,
		Access:    s.Access,
		Refresh:   s.Refresh,
		Expiry:    s.Expiry,
		Issuer:    s.Issuer,
		ClientID:  s.ClientID,
		AccountID: s.AccountID,
		FedRAMP:   s.FedRAMP,
		TokenURL:  s.TokenURL,
		Resource:  s.Resource,
		Scope:     s.Scope,
		IDToken:   s.IDToken,
		HostID:    s.HostID,
		Kind:      s.Kind,
		Consents:  s.Consents,
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return fmt.Errorf("FileTokenStore encode: %w", err)
	}
	return fs.writeDurable(fs.path(provider), data)
}

// writeDurable replaces the file final with data, as Save's doc says: a temp
// file restricted before its first byte, then write, fsync, close, rename and
// an fsync of the directory. On any failure the previous file is intact and
// the temp file is removed.
func (fs *FileTokenStore) writeDurable(final string, data []byte) (err error) {
	tmp, err := os.CreateTemp(fs.Dir, ".tok-*.json")
	if err != nil {
		return fmt.Errorf("FileTokenStore temp: %w", err)
	}
	tmpName := tmp.Name()
	closed := false
	defer func() {
		if !closed {
			err = errors.Join(err, tmp.Close())
		}
		cleanupErr := os.Remove(tmpName)
		if cleanupErr != nil && !errors.Is(cleanupErr, iofs.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("FileTokenStore cleanup: %w", cleanupErr))
		}
	}()
	if err := tokenStoreRestrict(tmp); err != nil {
		return fmt.Errorf("FileTokenStore restrict: %w", err)
	}
	tokenStoreBeforeWrite(tmpName)
	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("FileTokenStore write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("FileTokenStore sync: %w", err)
	}
	closed = true
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("FileTokenStore close: %w", err)
	}
	if err := tokenStoreRename(tmpName, final); err != nil {
		return fmt.Errorf("FileTokenStore rename: %w", err)
	}
	if err := syncDir(fs.Dir); err != nil {
		return fmt.Errorf("FileTokenStore sync dir: %w", err)
	}
	return nil
}

// Delete removes a provider session and succeeds when it is already absent.
// An invalid provider id gives an error matching
// llmprovider.ErrInvalidProvider, and a file it cannot remove the
// *fs.PathError os.Remove gives.
func (fs *FileTokenStore) Delete(ctx context.Context, provider llmprovider.ProviderID) error {
	if err := validateProviderID(provider); err != nil {
		return err
	}
	err := os.Remove(fs.path(provider))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// LockRefresh takes the provider's refresh lock: an exclusive OS file lock,
// flock on Unix and LockFileEx on Windows, on <provider>.oslock beside the
// session. The operating system releases it when its holder unlocks, closes
// or dies, so nothing stale is left to judge and nothing is taken over. The
// file is never deleted, so no process can lock an unlinked one (0026-MADR
// F13, Q1 a and its amendment of 2026-10-06). A waiter gives up after 60 s
// with an error matching ErrProviderUnavailable, which callers may retry; it
// never refreshes unlocked (0016-MADR amendment A2; 0068-MADR D3). A context
// already done tries once and does not wait. A ctx that ends while it waits
// gives one of two kinds (0076-MADR D5): seen ended between attempts, an
// error matching both ErrProviderUnavailable and ctx's error; ended during
// the pause between attempts, ctx's error alone, which does not match
// ErrProviderUnavailable. The returned func releases the lock.
//
// Before locking, the .oslock is made private with [ownerperm.SecureFile]
// (0103-MADR D5, T17, T28, T31). A refusal is an error matching
// ErrProviderUnavailable that wraps ownerperm's *fs.PathError: a
// *[ownerperm.ForeignOwnerError] for a file another account owns,
// [ownerperm.ErrLink] for a symbolic link, or for a hard-linked file owned
// by Administrators on Windows. Retrying does not help until the file is
// removed: it holds no state and is created again. Accepted risk
// (0103-MADR W4g): the .oslock is opened without exclusive create in Dir,
// which only NewFileTokenStore checked; a Dir replaced with a junction after
// that check could lead an elevated call to take over an existing
// Administrators-owned file there.
func (fs *FileTokenStore) LockRefresh(ctx context.Context, provider llmprovider.ProviderID) (unlock func(), err error) {
	if err := validateProviderID(provider); err != nil {
		return nil, err
	}
	wait := lockWait
	if fs.wait > 0 {
		wait = fs.wait
	}
	path := filepath.Join(fs.Dir, string(provider)+".oslock")
	f, err := os.OpenFile(filepath.Clean(path), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("%w: FileTokenStore lock: %w", llmprovider.ErrProviderUnavailable, err)
	}
	release := func() { ignoreOAuthError(f.Close()) }
	if err := tokenStoreRestrict(f); err != nil {
		release()
		return nil, fmt.Errorf("%w: FileTokenStore lock: %w", llmprovider.ErrProviderUnavailable, err)
	}
	deadline := time.Now().Add(wait)
	for {
		err := filelock.TryLock(f)
		if err == nil {
			return func() {
				ignoreOAuthError(filelock.Unlock(f))
				release()
			}, nil
		}
		if !errors.Is(err, filelock.ErrLocked) {
			release()
			return nil, fmt.Errorf("%w: FileTokenStore lock: %w", llmprovider.ErrProviderUnavailable, err)
		}
		if ctx.Err() != nil {
			release()
			return nil, fmt.Errorf("%w: oauth: another process is refreshing the %s session: %w",
				llmprovider.ErrProviderUnavailable, provider, ctx.Err())
		}
		if time.Now().After(deadline) {
			release()
			return nil, fmt.Errorf("%w: oauth: another process is refreshing the %s session", llmprovider.ErrProviderUnavailable, provider)
		}
		//nolint:gosec // G404: non-crypto jitter between lock attempts
		pause := 50*time.Millisecond + rand.N(100*time.Millisecond)
		select {
		case <-ctx.Done():
			release()
			return nil, ctx.Err()
		case <-time.After(pause):
		}
	}
}
