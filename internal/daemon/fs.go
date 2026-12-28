package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"kero/internal/git"
	"kero/internal/proto"
)

// The methods a client on another machine sees the host's files through:
// a folder to open a project in, a path a pane printed, an image to
// preview, a file pasted into a pane. They read and write what the user
// kerod runs as can, as the panes' programs do.

// maxEntries bounds a directory's listing.
const maxEntries = 5000

// hostPath makes a path of the host absolute: ~ and ~/… are the home's, a
// relative one is base's (the home's when base is "").
func hostPath(p, base string) string {
	p = strings.TrimSpace(p)
	switch {
	case p == "" || p == "~":
		return proto.Home()
	case strings.HasPrefix(p, "~/") || runtime.GOOS == "windows" && strings.HasPrefix(p, `~\`):
		return filepath.Join(proto.Home(), p[2:])
	case filepath.IsAbs(p):
		return filepath.Clean(p)
	}
	if base == "" {
		base = proto.Home()
	}
	return filepath.Join(hostPath(base, ""), p)
}

func fsList(p proto.FSListParams) (proto.FSList, error) {
	dir := hostPath(p.Dir, "")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return proto.FSList{}, err
	}
	out := proto.FSList{Dir: dir, Home: proto.Home(), Entries: []proto.FSEntry{}}
	if parent := filepath.Dir(dir); parent != dir {
		out.Parent = parent
	}
	repos := 0
	for _, e := range entries {
		name := e.Name()
		if !p.Hidden && strings.HasPrefix(name, ".") {
			continue
		}
		fe := proto.FSEntry{Name: name, Dir: e.IsDir()}
		if e.Type()&os.ModeSymlink != 0 {
			if st, err := os.Stat(filepath.Join(dir, name)); err == nil {
				fe.Dir = st.IsDir()
			}
		}
		if fe.Dir && repos < 500 {
			repos++
			if _, err := os.Stat(filepath.Join(dir, name, ".git")); err == nil {
				fe.Repo = true
			}
		}
		out.Entries = append(out.Entries, fe)
		if len(out.Entries) >= maxEntries {
			break
		}
	}
	if p.Ignored {
		names := make([]string, len(out.Entries))
		for i, e := range out.Entries {
			names[i] = e.Name
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		ignored := git.Ignored(ctx, dir, names)
		cancel()
		for i := range out.Entries {
			out.Entries[i].Ignored = ignored[out.Entries[i].Name]
		}
	}
	slices.SortFunc(out.Entries, func(a, b proto.FSEntry) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out, nil
}

// maxFiles bounds the files fs.files lists.
const maxFiles = 50000

// fsFiles lists the files in a directory and its folders, to find one by
// name: a worktree's as git has them, else those a walk finds.
func fsFiles(p proto.FSFilesParams) (proto.FSFiles, error) {
	dir := hostPath(p.Dir, "")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	names, err := git.Files(ctx, dir)
	if err != nil {
		if names, err = walkFiles(ctx, dir); err != nil {
			return proto.FSFiles{}, err
		}
	}
	out := proto.FSFiles{Files: []string{}}
	for _, name := range names {
		if len(out.Files) >= maxFiles || ctx.Err() != nil {
			break
		}
		// git lists files deleted since, submodules and links to folders too.
		if st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err == nil && !st.IsDir() {
			out.Files = append(out.Files, name)
		}
	}
	return out, nil
}

// walkFiles returns the files in dir and its folders, the nearest first,
// but for those in hidden folders and node_modules. It stays out of the
// folders of the home and of what holds it: macOS asks the user about some.
func walkFiles(ctx context.Context, dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	deep := !proto.Within(filepath.Clean(proto.Home()), dir)
	var files []string
	folders := []string{""}
	for len(folders) > 0 && len(files) < maxFiles && ctx.Err() == nil {
		rel := folders[0]
		folders = folders[1:]
		if rel != "" {
			entries, _ = os.ReadDir(filepath.Join(dir, filepath.FromSlash(rel)))
		}
		for _, e := range entries {
			name := path.Join(rel, e.Name())
			if !e.IsDir() {
				files = append(files, name)
			} else if deep && !strings.HasPrefix(e.Name(), ".") && e.Name() != "node_modules" {
				folders = append(folders, name)
			}
		}
	}
	return files, nil
}

func fsStat(p proto.FSStatParams) (proto.FSStat, error) {
	path := hostPath(p.Path, p.Base)
	st, err := os.Stat(path)
	if err != nil {
		// A path that is not there is "no such file"; one the daemon
		// could not read at all is a failure to say, not an answer
		// about the path.
		if os.IsNotExist(err) {
			return proto.FSStat{Path: path}, nil
		}
		return proto.FSStat{}, fmt.Errorf("%s: %w", p.Path, err)
	}
	return proto.FSStat{Path: path, Exists: true, Dir: st.IsDir(), Size: st.Size()}, nil
}

// maxRead bounds what fs.read reads: an image to preview.
const maxRead = 32 << 20

func fsRead(p proto.FSReadParams) (proto.FSRead, error) {
	limit := p.Max
	if limit <= 0 || limit > maxRead {
		limit = maxRead
	}
	f, err := os.Open(hostPath(p.Path, ""))
	if err != nil {
		return proto.FSRead{}, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || st.IsDir() {
		return proto.FSRead{}, fmt.Errorf("%s is no file", p.Path)
	} else if st.Size() > limit {
		return proto.FSRead{}, fmt.Errorf("%s is larger than %d bytes", p.Path, limit)
	}
	b, err := io.ReadAll(io.LimitReader(f, limit))
	return proto.FSRead{Data: b}, err
}

// fsWrite writes a file the user edited in the app, as it was read, or
// over whatever it is now, forced, as the user chose to.
func (d *Daemon) fsWrite(p proto.FSWriteParams) (string, error) {
	path := hostPath(p.Path, "")
	hash := p.Hash
	if p.Force {
		b, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		// A file that is not there is the empty content: forcing a
		// write over a file that was deleted writes it anew.
		hash = git.Hash(b)
	}
	if err := git.WriteFile(path, hash, p.Text); err != nil {
		return "", err
	}
	d.pokeAt(path)
	return git.Hash([]byte(p.Text)), nil
}

// pokeAt has the panes where a file is, its worktree else its directory,
// show their changes anew, as the user changed it.
func (d *Daemon) pokeAt(path string) {
	root := filepath.Dir(path)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	if r, err := git.Open(ctx, root); err == nil {
		root = r.Root
	}
	cancel()
	var dirs []string
	d.mu.Lock()
	for _, o := range d.panes {
		o.mu.Lock()
		if dir := o.info.WorkDir(); dir != "" && (proto.Within(dir, root) || proto.Within(path, dir)) {
			dirs = append(dirs, dir)
		}
		o.mu.Unlock()
	}
	d.mu.Unlock()
	for _, dir := range dirs {
		d.git.poke(dir)
	}
}

// changeable returns a path of the host the user may make, move or
// delete: absolute, and neither the root of its volume nor the home.
func changeable(p string) (string, error) {
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("%s is not an absolute path", p)
	}
	p = filepath.Clean(p)
	if filepath.Dir(p) == p {
		return "", fmt.Errorf("%s can't change", p)
	}
	if home := filepath.Clean(proto.Home()); home != "" {
		if rel, err := filepath.Rel(home, p); err == nil && rel == "." {
			return "", fmt.Errorf("%s can't change", p)
		}
	}
	return p, nil
}

// fsCreate makes a file, empty, or a folder, with the folders it is in.
func (d *Daemon) fsCreate(p proto.FSCreateParams) error {
	path, err := changeable(p.Path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if p.Dir {
		err = os.Mkdir(path, 0o755)
	} else {
		var f *os.File
		if f, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); err == nil {
			err = f.Close()
		}
	}
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s is there already", filepath.Base(path))
	}
	if err == nil {
		d.pokeAt(path)
	}
	return err
}

// fsRename moves a file or folder to a path that is free, or to another
// case of its own name.
func (d *Daemon) fsRename(p proto.FSRenameParams) error {
	from, err := changeable(p.From)
	if err != nil {
		return err
	}
	to, err := changeable(p.To)
	if err != nil {
		return err
	}
	if st, err := os.Lstat(to); err == nil {
		if fst, ferr := os.Lstat(from); ferr != nil || !os.SameFile(st, fst) {
			return fmt.Errorf("%s is there already", filepath.Base(to))
		}
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	if err := os.Rename(from, to); err != nil {
		return err
	}
	d.pokeAt(from)
	d.pokeAt(to)
	return nil
}

// fsDelete deletes a file or folder, and what is in it.
func (d *Daemon) fsDelete(p proto.FSDeleteParams) error {
	path, err := changeable(p.Path)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(path); err != nil {
		return err
	}
	if err := os.RemoveAll(path); err != nil {
		return err
	}
	d.pokeAt(path)
	return nil
}

// maxPaste bounds a pasted file, which comes in a request of a control
// connection, base64 (proto.MaxLine).
const maxPaste = 32 << 20

// pasteDir is where files pasted into panes go: a directory of the
// user's alone, in $XDG_RUNTIME_DIR, else in the temporary directory,
// which the system empties. Each level is made private, or checked to be:
// a directory of the shared temporary one that someone else made, or that
// others may write to, is refused.
func pasteDir() (string, error) {
	base := filepath.Join(os.TempDir(), "kero")
	if uid := os.Getuid(); uid >= 0 {
		base = filepath.Join(os.TempDir(), fmt.Sprintf("kero-%d", uid))
	}
	if rt := os.Getenv("XDG_RUNTIME_DIR"); rt != "" {
		if st, err := os.Stat(rt); err == nil && st.IsDir() {
			base = filepath.Join(rt, "kero")
		}
	}
	dir := filepath.Join(base, "paste")
	for _, d := range []string{base, dir} {
		if err := privateDir(d); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// privateDir makes a directory only its user reaches, or checks that one
// is: never through a link, never one of another user's.
func privateDir(dir string) error {
	st, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		st, err = os.Lstat(dir)
	}
	if err != nil {
		return err
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 || !ownedByUser(st) {
		return errors.New("the directory for pasted files is not yours alone: " + dir)
	}
	if runtime.GOOS != "windows" && st.Mode().Perm()&0o077 != 0 {
		return os.Chmod(dir, 0o700)
	}
	return nil
}

// pasteFile puts a file pasted into a pane on this machine, where its
// program reads it, under a name of its own, and lets go of those older
// than a week.
func pasteFile(p proto.PasteFileParams) (proto.PasteFile, error) {
	if len(p.Data) > maxPaste {
		return proto.PasteFile{}, fmt.Errorf("a pasted file is at most %d MB", maxPaste>>20)
	}
	// Its last element, of no directory, with nothing a shell or a system
	// would take otherwise.
	name := path.Base(path.Clean("/" + strings.ReplaceAll(p.Name, `\`, "/")))
	if name == "/" {
		name = "pasted"
	}
	name = strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, name)
	dir, err := pasteDir()
	if err != nil {
		return proto.PasteFile{}, err
	}
	now := time.Now()
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > 7*24*time.Hour {
				os.RemoveAll(filepath.Join(dir, e.Name()))
			}
		}
	}
	sub, err := os.MkdirTemp(dir, now.Format("20060102-150405-"))
	if err != nil {
		return proto.PasteFile{}, err
	}
	path := filepath.Join(sub, name)
	if err := os.WriteFile(path, p.Data, 0o600); err != nil {
		return proto.PasteFile{}, err
	}
	return proto.PasteFile{Path: path}, nil
}
