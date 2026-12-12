package db

import (
	"fmt"
	"os"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/opt"
)

// OpenLevelDB opens an existing LevelDB directory in read-only mode.
// The browser may need to be closed if it holds the database lock.
func OpenLevelDB(dbPath string, pids []uint32) (*leveldb.DB, error) {
	info, err := os.Stat(dbPath)
	if err != nil {
		return nil, fmt.Errorf("stat LevelDB directory %s: %w", dbPath, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("LevelDB path is not a directory: %s", dbPath)
	}

	opts := &opt.Options{
		ReadOnly:      true,
		ErrorIfMissing: true,
	}

	d, err := leveldb.OpenFile(dbPath, opts)
	if err != nil {
		return nil, fmt.Errorf("open LevelDB %s: %w", dbPath, err)
	}

	return d, nil
}