package steamfs

import (
	"crypto/cipher"
	"io"
	"io/fs"
	"slices"
	"time"

	"github.com/patapancakes/terarizor/steamworks"
)

type FS struct {
	Index    steamworks.Index
	Manifest steamworks.Manifest
	Sources  steamworks.Sources
	Cipher   cipher.Block
}

func (fsys FS) Open(name string) (fs.File, error) {
	if name == "." {
		name = ""
	}

	i := slices.IndexFunc(fsys.Manifest.Nodes, func(n steamworks.Node) bool { return n.Path == name })
	if i == -1 {
		return nil, fs.ErrNotExist
	}

	node := fsys.Manifest.Nodes[i]

	var f fs.File
	if node.IsDirectory() {
		children := make([]steamworks.Node, 0, node.Size)
		for i := node.FirstChild; i != 0; i = fsys.Manifest.Nodes[i].NextSibling {
			children = append(children, fsys.Manifest.Nodes[i])
		}

		f = &ReadDirFile{node: node, children: children}
	} else {
		i := fsys.Index[node.FileID]
		src, err := fsys.Sources.Open(i.Version)
		if err != nil {
			return nil, err
		}
		file, err := FileFromInfoCipherSource(i, fsys.Cipher, src.(io.ReaderAt))
		if err != nil {
			return nil, err
		}

		sf := &File{file, node}
		err = sf.prepare()
		if err != nil {
			return nil, err
		}

		f = sf
	}

	return f, nil
}

type File struct {
	SteamFile
	node steamworks.Node
}

func (f File) Stat() (fs.FileInfo, error) {
	return FileInfo{f.node}, nil
}

type FileInfo struct {
	node steamworks.Node
}

func (i FileInfo) Name() string {
	return i.node.Name
}
func (i FileInfo) Size() int64 {
	return int64(i.node.Size)
}
func (i FileInfo) Mode() fs.FileMode {
	mode := fs.ModePerm

	if !i.node.IsExecutable() {
		mode &^= 0111
	}
	if i.node.IsReadOnly() {
		mode &^= 0222
	}

	if i.node.IsDirectory() {
		mode |= fs.ModeDir
	}

	return mode
}
func (i FileInfo) ModTime() time.Time {
	return time.Time{}
}
func (i FileInfo) IsDir() bool {
	return i.node.IsDirectory()
}
func (i FileInfo) Sys() any {
	return nil
}

type ReadDirFile struct {
	File
	children []steamworks.Node
	offset   int
}

func (f ReadDirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	length := int(f.node.Size - uint32(f.offset))
	if n > 0 {
		length = min(length, n)
	}

	entries := make([]fs.DirEntry, 0, length)
	for _, i := range f.children[f.offset : f.offset+length] {
		entries = append(entries, DirEntry{File{node: i}})
	}

	f.offset += length

	if n > 0 && f.offset >= len(f.children) {
		return entries, io.EOF
	}

	return entries, nil
}

type DirEntry struct {
	File
}

func (e DirEntry) Name() string {
	return e.node.Name
}
func (e DirEntry) IsDir() bool {
	return e.node.IsDirectory()
}
func (e DirEntry) Type() fs.FileMode {
	s, _ := e.Stat()
	return s.Mode().Type()
}
func (e DirEntry) Info() (fs.FileInfo, error) {
	return e.Stat()
}
