package steamworks

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	"github.com/mattn/go-sqlite3"
)

var (
	//go:embed data/metadata.db
	metadataBytes []byte

	metadataConn = getMetadataConn()
)

type FoundFileInfo struct {
	Blob bool

	App     int
	Version int
	CRC     []byte
	SHA256  []byte

	Date time.Time
}

func (f FoundFileInfo) Name() string {
	ext := ".dat"
	if f.Blob {
		ext = ".blob"
	}

	return fmt.Sprintf("%d_%d_%x_%x%s", f.App, f.Version, f.CRC, f.SHA256, ext)
}

func getMetadataConn() *sql.Conn {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}

	conn, _ := db.Conn(context.TODO())
	// TODO: never closed

	err = conn.Raw(func(conn any) error { return conn.(*sqlite3.SQLiteConn).Deserialize(metadataBytes, "") })
	if err != nil {
		panic(err)
	}

	return conn
}

func findFiles(app int, version int, blobs bool) ([]FoundFileInfo, error) {
	table := "dats"
	if blobs {
		table = "blobs"
	}

	rows, err := metadataConn.QueryContext(context.TODO(), `SELECT id, version, crc, sha256, date 
	FROM `+table+` WHERE id = ? AND version <= ? ORDER BY version ASC`, app, version)
	if err != nil {
		return nil, err
	}

	var files []FoundFileInfo
	for rows.Next() {
		file := FoundFileInfo{Blob: blobs}

		var date int
		err = rows.Scan(&file.App, &file.Version, &file.CRC, &file.SHA256, &date)
		if err != nil {
			return nil, err
		}

		file.Date = time.Unix(0, int64(date))

		files = append(files, file)
	}

	return files, rows.Err()
}
