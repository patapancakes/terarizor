package steamworks

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"io"
	"strings"
)

var (
	InvalidBlobMagic = errors.New("blob: invalid magic")
	InvalidBlobKey   = errors.New("blob: invalid key")
)

type Blob map[string][]byte

func (b Blob) Get[T any](key any) (T, error) {
	var value T

	k := make([]byte, binary.Size(key))
	_, err := binary.Encode(k, binary.LittleEndian, key)
	if err != nil {
		return value, err
	}

	data, exists := b[string(k)]
	if !exists {
		return value, InvalidBlobKey
	}

	r := bytes.NewReader(data)

	switch v := any(&value).(type) {
	case *Blob:
		*v, err = BlobFromReader(r)
	case *[]byte:
		*v = data
	case *string:
		*v, _, _ = strings.Cut(string(data), "\x00")
	default:
		err = binary.Read(r, binary.LittleEndian, v)
	}
	return value, err
}

type BlobHeader struct {
	Magic     uint16
	TotalSize uint32
	SlackSize uint32
}

const (
	blobMagic           = 0x5001
	blobCompressedMagic = 0x4301
)

func BlobFromReader(r io.Reader) (Blob, error) {
	br := bufio.NewReader(r)

	magicBytes, err := br.Peek(4)
	if err != nil {
		return Blob{}, err
	}
	magic := binary.LittleEndian.Uint16(magicBytes)
	if magic != blobCompressedMagic && magic != blobMagic {
		return Blob{}, InvalidBlobMagic
	}

	r = br

	if magic == blobCompressedMagic {
		r, err = compressedBlobReader(r)
		if err != nil {
			return Blob{}, err
		}
	}

	header, err := read[BlobHeader](r)
	if err != nil {
		return Blob{}, err
	}

	blob := make(Blob)
	for offset := 0; offset < int(header.TotalSize)-binary.Size(header); {
		type KVHeader struct {
			KeySize   uint16
			ValueSize uint32
		}

		header, err := read[KVHeader](r)
		if err != nil {
			return Blob{}, err
		}

		key := make([]byte, header.KeySize)
		_, err = io.ReadFull(r, key)
		if err != nil {
			return Blob{}, err
		}

		value := make([]byte, header.ValueSize)
		_, err = io.ReadFull(r, value)
		if err != nil {
			return Blob{}, err
		}

		blob[string(key)] = value

		offset += binary.Size(header) + int(header.KeySize) + int(header.ValueSize)
	}

	return blob, nil
}

func compressedBlobReader(r io.Reader) (io.ReadSeeker, error) {
	type CompressedHeader struct {
		Magic            uint16
		PackedSize       uint64
		UnpackedSize     uint64
		CompressionLevel uint16
	}

	_, err := read[CompressedHeader](r)
	if err != nil {
		return nil, err
	}

	zr, err := zlib.NewReader(r)
	if err != nil {
		return nil, err
	}

	defer zr.Close()

	b, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}

	return bytes.NewReader(b), nil
}
