package steamworks

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"database/sql"
	"errors"

	_ "embed"
)

var (
	KeyNotFound = errors.New("keys: key for depot not found")
)

func CipherBlockFromID(id int) (cipher.Block, error) {
	var key []byte
	err := metadataConn.QueryRowContext(context.TODO(), "SELECT key FROM keys WHERE id = ?", id).Scan(&key)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, KeyNotFound
		}

		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	return block, nil
}
