package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/patapancakes/terarizor/httpfs"
	"github.com/patapancakes/terarizor/steamworks/steamfs"

	_ "embed"
)

func main() {
	depot := flag.Int("depot", 0, "depot id")
	version := flag.Int("version", 0, "version")
	data := flag.String("data", `steam2`, "data directory")
	mirror := flag.String("mirror", "", "http mirror url")
	out := flag.String("out", "", "output directory")
	flag.Parse()

	if *out == "" {
		*out = fmt.Sprintf("%d_%d", *depot, *version)
	}

	srcFS := os.DirFS(*data)
	if *mirror != "" {
		srcFS = httpfs.NewFS(*mirror)
	}

	steamFS, err := steamfs.NewFS(srcFS, *depot, *version)
	if err != nil {
		panic(err)
	}

	err = os.CopyFS(*out, steamFS)
	if err != nil {
		panic(err)
	}
}
