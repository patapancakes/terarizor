package steamworks

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"maps"
)

var (
	SourceNotReaderAt = errors.New("source: does not satisfy ReaderAt")
)

func read[T any](r io.Reader) (T, error) {
	var value T

	err := binary.Read(r, binary.LittleEndian, &value)
	return value, err
}

func readN[T any](r io.Reader, n int) ([]T, error) {
	value := make([]T, n)

	err := binary.Read(r, binary.LittleEndian, &value)
	return value, err
}

func GetAppIndexManifest(fsys fs.FS, app int, version int) (Index, Manifest, error) {
	blobs, err := findFiles(app, version, true)
	if err != nil {
		return nil, Manifest{}, err
	}

	index := make(Index)
	var manifest Manifest
	for _, blobFile := range blobs {
		f, err := fsys.Open(blobFile.Name())
		if err != nil {
			return nil, Manifest{}, err
		}

		defer f.Close()

		blob, err := BlobFromReader(f)
		if err != nil {
			return nil, Manifest{}, err
		}

		i, err := GetBlobFileInfo(blob, blobFile.Version)
		if err != nil {
			return nil, Manifest{}, err
		}

		maps.Copy(index, i)

		// manifest only needed for selected version
		if blobFile.Version != version {
			continue
		}

		manifestBlob, err := blob.Get[Blob](uint32(3))
		if err != nil {
			return nil, Manifest{}, err
		}
		manifestBytes, err := manifestBlob.Get[[]byte](uint32(0))
		if err != nil {
			return nil, Manifest{}, err
		}
		manifest, err = ManifestFromReader(bytes.NewReader(manifestBytes))
		if err != nil {
			return nil, Manifest{}, err
		}
	}

	return index, manifest, err
}

type Sources struct {
	fsys    fs.FS
	mapping map[int]string
	cache   map[int]fs.File
}

func (s *Sources) Open(version int) (fs.File, error) {
	f, exists := s.cache[version]
	if exists {
		return f, nil
	}

	f, err := s.fsys.Open(s.mapping[version])
	if err != nil {
		return nil, err
	}

	s.cache[version] = f
	return f, nil
}

func GetAppSources(fsys fs.FS, app int, version int) (Sources, error) {
	dats, err := findFiles(app, version, false)
	if err != nil {
		return Sources{}, err
	}

	sources := Sources{fsys: fsys, mapping: make(map[int]string), cache: make(map[int]fs.File)}
	for _, dat := range dats {
		sources.mapping[dat.Version] = dat.Name()
	}

	return sources, nil
}
