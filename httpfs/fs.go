package httpfs

import (
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"time"
)

func NewFS(base string) fs.FS {
	return FS{base: base}
}

type FS struct {
	base string
}

func (fsys FS) Open(name string) (fs.File, error) {
	url, err := url.JoinPath(fsys.base, name)
	if err != nil {
		return nil, err
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fs.ErrNotExist
	}

	return &File{ReaderAt: NewReaderAt(resp.Body), Closer: resp.Body, resp: resp}, nil
}

type ReaderAt interface {
	io.Reader
	io.ReaderAt
}

type File struct {
	ReaderAt
	io.Closer

	resp *http.Response
}

func (f File) Stat() (fs.FileInfo, error) {
	return FileInfo{resp: f.resp}, nil
}

type FileInfo struct {
	resp *http.Response
}

func (i FileInfo) Name() string {
	return path.Base(i.resp.Request.URL.Path)
}
func (i FileInfo) Size() int64 {
	return i.resp.ContentLength
}
func (i FileInfo) Mode() fs.FileMode {
	return fs.ModePerm
}
func (i FileInfo) ModTime() time.Time {
	time, _ := time.Parse(time.RFC1123, i.resp.Header.Get("Date"))
	return time
}
func (i FileInfo) IsDir() bool {
	return false
}
func (i FileInfo) Sys() any {
	return nil
}
