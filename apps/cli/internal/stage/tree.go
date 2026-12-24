package stage

import (
	"bytes"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"
)

// Tree returns the staged project as a read-only file system. Links are
// followed inside the project only, as os.Root does.
func (s *Stage) Tree() fs.FS { return tree{s} }

type tree struct{ s *Stage }

var (
	_ fs.ReadFileFS = tree{}
	_ fs.ReadDirFS  = tree{}
	_ fs.StatFS     = tree{}
	_ fs.ReadLinkFS = tree{}
)

// at resolves name for op and returns its type in the staged project.
func (t tree) at(op, name string, follow bool) (string, fs.FileMode, error) {
	p, err := t.s.resolve(name, follow)
	var mode fs.FileMode
	if err == nil {
		mode, err = t.s.lstat(p)
	}
	if err != nil {
		return "", 0, &fs.PathError{Op: op, Path: name, Err: err}
	}
	return p, mode, nil
}

func (t tree) Lstat(name string) (fs.FileInfo, error) { return t.info("lstat", name, false) }

func (t tree) Stat(name string) (fs.FileInfo, error) { return t.info("stat", name, true) }

func (t tree) info(op, name string, follow bool) (fs.FileInfo, error) {
	p, mode, err := t.at(op, name, follow)
	if err != nil {
		return nil, err
	}
	return t.s.info(path.Base(name), p, mode), nil
}

func (s *Stage) info(name, p string, mode fs.FileMode) info {
	i := info{name: name, mode: mode}
	if e, ok := s.put[p]; ok {
		i.size = int64(len(e.data) + len(e.link))
	} else if st, err := fs.Lstat(s.base, p); err == nil {
		i.size, i.mod = st.Size(), st.ModTime()
	}
	return i
}

func (t tree) ReadLink(name string) (string, error) {
	p, mode, err := t.at("readlink", name, false)
	if err != nil {
		return "", err
	}
	if mode&fs.ModeSymlink == 0 {
		return "", &fs.PathError{Op: "readlink", Path: name, Err: fs.ErrInvalid}
	}
	return t.s.readlink(p)
}

func (t tree) ReadFile(name string) ([]byte, error) {
	p, _, err := t.at("open", name, true)
	if err != nil {
		return nil, err
	}
	if e, ok := t.s.put[p]; ok {
		return bytes.Clone(e.data), nil
	}
	return fs.ReadFile(t.s.base, p)
}

func (t tree) ReadDir(name string) ([]fs.DirEntry, error) {
	p, mode, err := t.at("readdir", name, true)
	if err != nil {
		return nil, err
	}
	if !mode.IsDir() {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrInvalid}
	}
	names := map[string]bool{}
	if !t.s.removed(p) {
		if st, err := fs.Lstat(t.s.base, p); err == nil && st.IsDir() {
			list, err := fs.ReadDir(t.s.base, p)
			if err != nil {
				return nil, err
			}
			for _, e := range list {
				names[e.Name()] = true
			}
		}
	}
	for q := range t.s.put {
		if rest, ok := strings.CutPrefix(q, p+"/"); ok || p == "." {
			if p == "." {
				rest = q
			}
			first, _, _ := strings.Cut(rest, "/")
			names[first] = true
		}
	}
	var out []fs.DirEntry
	for n := range names {
		q := path.Join(p, n)
		mode, err := t.s.lstat(q)
		if err != nil {
			continue // removed by this run
		}
		out = append(out, fs.FileInfoToDirEntry(t.s.info(n, q, mode)))
	}
	slices.SortFunc(out, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return out, nil
}

func (t tree) Open(name string) (fs.File, error) {
	i, err := t.info("open", name, true)
	if err != nil {
		return nil, err
	}
	f := &file{info: i}
	if i.IsDir() {
		f.list, err = t.ReadDir(name)
		return f, err
	}
	data, err := t.ReadFile(name)
	if err != nil {
		return nil, err
	}
	f.Reader = bytes.NewReader(data)
	return f, nil
}

// file is an open file or folder of the staged project.
type file struct {
	*bytes.Reader
	info fs.FileInfo
	list []fs.DirEntry
}

func (f *file) Stat() (fs.FileInfo, error) { return f.info, nil }

func (f *file) Close() error { return nil }

func (f *file) Read(b []byte) (int, error) {
	if f.Reader == nil {
		return 0, &fs.PathError{Op: "read", Path: f.info.Name(), Err: fs.ErrInvalid}
	}
	return f.Reader.Read(b)
}

func (f *file) ReadDir(n int) ([]fs.DirEntry, error) {
	if n <= 0 || n > len(f.list) {
		if n > 0 && len(f.list) == 0 {
			return nil, io.EOF
		}
		n = len(f.list)
	}
	out := f.list[:n]
	f.list = f.list[n:]
	return out, nil
}

// info describes one path of the staged project.
type info struct {
	name string
	mode fs.FileMode
	size int64
	mod  time.Time
}

func (i info) Name() string       { return i.name }
func (i info) Size() int64        { return i.size }
func (i info) Mode() fs.FileMode  { return i.mode }
func (i info) ModTime() time.Time { return i.mod }
func (i info) IsDir() bool        { return i.mode.IsDir() }
func (i info) Sys() any           { return nil }
