package steamworks

import (
	"bytes"
	"errors"
)

var (
	InvalidFileMagic = errors.New("file: invalid magic")
)

const (
	fileMagic      = 0x34457234
	blockCountMask = 0x00FFFFFF
)

type Mode uint8

const (
	Raw Mode = iota
	Compressed
	EncryptedCompressed
	Encrypted
)

func (m Mode) IsCompressed() bool {
	return m == Compressed || m == EncryptedCompressed
}
func (m Mode) IsEncrypted() bool {
	return m == Encrypted || m == EncryptedCompressed
}

type Index map[uint32]FileInfo

type FileIDTable struct {
	Magic          uint32
	Version        uint32
	FileBlockCount uint32
	ItemCount      uint32
	Offset1        uint32
	Offset2        uint32
	BlockSize      uint32
	MaxBlockCount  uint32
}

type FileIDTableEntry struct {
	FileIDStart uint32
	FileCount   uint32
	Offset      uint32
	Unknown4    uint32
}

type FileIDTableMappingEntry interface {
	GetFileSize() uint64
	GetOffset() uint64
	GetMode() Mode
	GetBlockCount() uint32
}

type FileIDTableMappingEntryV1 struct {
	FileSize   uint32
	Offset     uint32
	BlockCount uint32
}

func (e FileIDTableMappingEntryV1) GetFileSize() uint64 {
	return uint64(e.FileSize)
}
func (e FileIDTableMappingEntryV1) GetOffset() uint64 {
	return uint64(e.Offset)
}
func (e FileIDTableMappingEntryV1) GetMode() Mode {
	return Mode(e.BlockCount >> 24)
}
func (e FileIDTableMappingEntryV1) GetBlockCount() uint32 {
	return e.BlockCount & blockCountMask
}

type FileIDTableMappingEntryV2 struct {
	FileSize   uint64
	Offset     uint64
	BlockCount uint32
}

func (e FileIDTableMappingEntryV2) GetFileSize() uint64 {
	return e.FileSize
}
func (e FileIDTableMappingEntryV2) GetOffset() uint64 {
	return e.Offset
}
func (e FileIDTableMappingEntryV2) GetMode() Mode {
	return Mode(e.BlockCount >> 24)
}
func (e FileIDTableMappingEntryV2) GetBlockCount() uint32 {
	return e.BlockCount & blockCountMask
}

// TODO: looks block related? maybe should be renamed
type FileIDEntry struct {
	CompressedSize uint32
	Checksum       uint32
}

type FileInfo struct {
	FileIDTableMappingEntry
	Blocks  []FileIDEntry
	Version int
}

func GetBlobFileInfo(blob Blob, version int) (Index, error) {
	b, err := blob.Get[[]byte](uint32(4))
	if err != nil {
		return nil, err
	}

	r := bytes.NewReader(b)

	header, err := read[FileIDTable](r)
	if err != nil {
		return nil, err
	}
	if header.Magic != fileMagic {
		return nil, InvalidFileMagic
	}

	fileTableEntries, err := readN[FileIDTableEntry](r, int(header.FileBlockCount))
	if err != nil {
		return nil, err
	}

	info := make(Index)
	for _, entry := range fileTableEntries {
		for i := range entry.FileCount {
			var mapping FileIDTableMappingEntry
			if header.Version == 0 {
				mapping, err = read[FileIDTableMappingEntryV1](r)
			} else {
				mapping, err = read[FileIDTableMappingEntryV2](r)
			}
			if err != nil {
				return nil, err
			}

			blockEntries, err := readN[FileIDEntry](r, int(mapping.GetBlockCount()))
			if err != nil {
				return nil, err
			}

			info[entry.FileIDStart+i] = FileInfo{mapping, blockEntries, version}
		}
	}

	return info, nil
}
