package steamworks

import (
	"bytes"
	"errors"
	"io"
	"path"
	"runtime"
	"slices"
	"strings"
)

var (
	NodeBadStringTableSize = errors.New("node: bad string table size")

	sanitize = strings.NewReplacer("\\", "", "/", "", ":", "", "*", "", "\"", "", "<", "", ">", "", "|", "").Replace
)

const nodeTerminator = 0xFFFFFFFF

type ManifestBin struct {
	Version              uint32
	DepotID              uint32
	DepotVersion         uint32
	NodeCount            uint32
	FileCount            uint32
	CompressionBlockSize uint32
	BinarySize           uint32
	StringTableSize      uint32
	HashBuckets          uint32
	MfpNodeCount         uint32 // what does Mfp mean?
	UserConfigNodeCount  uint32
	DepotInfo            uint32
	Fingerprint          uint32
	Checksum             uint32
}

type Manifest struct {
	ManifestBin

	Nodes []Node
}

type NodeBin struct {
	NameOffset uint32
	Size       uint32
	FileID     uint32
	Flags      uint32

	Parent      uint32
	NextSibling uint32
	FirstChild  uint32
}

func (n NodeBin) IsDirectory() bool {
	return n.Flags&0x4000 == 0
}
func (n NodeBin) IsReadOnly() bool {
	return n.Flags&0x200 != 0
}
func (n NodeBin) IsExecutable() bool {
	return n.Flags&0x800 != 0
}

type Node struct {
	NodeBin

	Name string
	Path string
}

func ManifestFromReader(r io.Reader) (Manifest, error) {
	var manifest Manifest
	var err error

	manifest.ManifestBin, err = read[ManifestBin](r)
	if err != nil {
		return Manifest{}, err
	}

	nodes, err := readN[NodeBin](r, int(manifest.NodeCount))
	if err != nil {
		return Manifest{}, err
	}

	// HACK: assumption string table index matches node index
	strTable := make([]byte, manifest.StringTableSize)
	_, err = io.ReadFull(r, strTable)
	if err != nil {
		return Manifest{}, err
	}
	names := bytes.Split(strTable, []byte{0x00})
	if len(names) < int(manifest.NodeCount) {
		return Manifest{}, NodeBadStringTableSize
	}

	manifest.Nodes = make([]Node, 0, manifest.NodeCount)

	for i, node := range nodes {
		// HACK: not great to do this here
		name := string(names[i])
		if runtime.GOOS == "windows" {
			name = sanitize(name)
		}

		manifest.Nodes = append(manifest.Nodes, Node{
			NodeBin: node,
			Name:    name,
		})
	}
	for i := range manifest.Nodes {
		var hierarchy []string

		for parent := i; parent != nodeTerminator; parent = int(manifest.Nodes[parent].Parent) {
			hierarchy = append(hierarchy, manifest.Nodes[parent].Name)
		}

		slices.Reverse(hierarchy)

		manifest.Nodes[i].Path = path.Join(hierarchy...)
	}

	return manifest, nil
}
