package steamfs

import (
	"io/fs"

	"github.com/patapancakes/terarizor/steamworks"

	"golang.org/x/sync/errgroup"
)

func NewFS(fsys fs.FS, app int, version int) (FS, error) {
	var steamfs FS
	var eg errgroup.Group
	eg.Go(func() error {
		var err error
		steamfs.Cipher, err = steamworks.CipherBlockFromID(app)
		if err != nil && err != steamworks.KeyNotFound {
			return err
		}

		return nil
	})
	eg.Go(func() error {
		fsys, err := fs.Sub(fsys, "blobs")
		if err != nil {
			return err
		}

		steamfs.Index, steamfs.Manifest, err = steamworks.GetAppIndexManifest(fsys, app, version)
		return err
	})
	eg.Go(func() error {
		fsys, err := fs.Sub(fsys, "dats")
		if err != nil {
			return err
		}

		steamfs.Sources, err = steamworks.GetAppSources(fsys, app, version)
		return err
	})
	return steamfs, eg.Wait()
}
