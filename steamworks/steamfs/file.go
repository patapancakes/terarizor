package steamfs

import (
	"crypto/cipher"
	"io"

	"github.com/patapancakes/terarizor/steamworks"
)

type SteamFile struct {
	blocks []Block
	cipher cipher.Block
	mode   steamworks.Mode

	r io.Reader
}

func (f *SteamFile) prepare() error {
	readers := make([]io.Reader, 0, len(f.blocks))
	for _, block := range f.blocks {
		err := block.prepare(f.cipher, f.mode)
		if err != nil {
			return err
		}

		readers = append(readers, &block)
	}

	f.r = io.MultiReader(readers...)
	return nil
}

func (f *SteamFile) Read(p []byte) (int, error) {
	return f.r.Read(p)
}

func (f *SteamFile) Close() error {
	for _, block := range f.blocks {
		err := block.Close()
		if err != nil {
			return err
		}
	}

	return nil
}

func FileFromInfoCipherSource(i steamworks.FileInfo, ciph cipher.Block, src io.ReaderAt) (SteamFile, error) {
	file := SteamFile{
		blocks: make([]Block, 0, i.GetBlockCount()),
		cipher: ciph,
		mode:   i.GetMode(),
	}

	offset := i.GetOffset()
	for _, block := range i.Blocks {
		if block.CompressedSize == 0 {
			continue
		}

		file.blocks = append(file.blocks, Block{
			src: io.NewSectionReader(src, int64(offset), int64(block.CompressedSize)),
		})

		offset += uint64(block.CompressedSize)
	}

	return file, nil
}
