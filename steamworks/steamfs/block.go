package steamfs

import (
	"compress/zlib"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"io"

	"github.com/patapancakes/terarizor/steamworks"
)

var (
	BlockMissingKey = errors.New("block: missing key")
	BlockNotReady   = errors.New("block: not ready")
)

type Block struct {
	src io.Reader

	r io.Reader
}

func (b *Block) Read(p []byte) (int, error) {
	if b.r == nil {
		return 0, BlockNotReady
	}

	return b.r.Read(p)
}

func (b *Block) Close() error {
	closer, ok := b.r.(io.Closer)
	if !ok {
		return nil
	}

	return closer.Close()
}

func (b *Block) prepare(ciph cipher.Block, mode steamworks.Mode) error {
	b.r = b.src

	// zlib buffer sizes if encrypted and compressed
	if mode.IsCompressed() && mode.IsEncrypted() {
		type EncryptedCompressedHeader struct {
			EncryptedSize uint32
			Size          uint32
		}

		// value not used
		_, err := io.Copy(io.Discard, io.LimitReader(b.r, int64(binary.Size(EncryptedCompressedHeader{}))))
		if err != nil {
			return err
		}
	}

	// decrypt
	if mode.IsEncrypted() {
		if ciph == nil {
			return BlockMissingKey
		}

		b.r = &cipher.StreamReader{S: cipher.NewCFBDecrypter(ciph, make([]byte, 0x10)), R: b.r}
	}

	// decompress
	if mode.IsCompressed() {
		zr, err := zlib.NewReader(b.r)
		if err != nil {
			return err
		}

		b.r = zr
	}

	return nil
}
