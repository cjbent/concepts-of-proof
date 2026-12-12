
package main

import (
	"fmt"
	"os"
	"path/filepath"

	leveldb "github.com/syndtr/goleveldb/leveldb"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println(`Usage: go run test.go "<path-to-LevelDB-directory>"`)
		os.Exit(1)
	}

	dbPath := os.Args[1]

	info, err := os.Stat(dbPath)
	if err != nil {
		fmt.Printf("ERROR: cannot access path: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Println("ERROR: supplied path is not a directory")
		os.Exit(1)
	}

	fmt.Println("LevelDB tester")
	fmt.Println("==============")
	fmt.Printf("Path: %s\n", dbPath)

	// Display database files for diagnosis.
	entries, err := os.ReadDir(dbPath)
	if err != nil {
		fmt.Printf("ERROR: cannot list directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nDirectory entries: %d\n", len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			fmt.Printf("  [DIR]  %s\n", entry.Name())
			continue
		}

		fileInfo, err := entry.Info()
		if err != nil {
			fmt.Printf("  [FILE] %s (stat error: %v)\n", entry.Name(), err)
			continue
		}
		fmt.Printf("  [FILE] %s (%d bytes)\n", entry.Name(), fileInfo.Size())
	}

	fmt.Println("\nAttempting to open LevelDB...")

	d, err := leveldb.OpenFile(dbPath, nil,)
	if err != nil {
		fmt.Printf("OPEN FAILED: %v\n", err)
		fmt.Println("No database entries were read.")
		os.Exit(1)
	}
	defer func() {
		if err := d.Close(); err != nil {
			fmt.Printf("WARNING: database close failed: %v\n", err)
		}
	}()

	fmt.Println("OPEN SUCCEEDED")

	fmt.Println("\nIterating entries...")

	iter := d.NewIterator(nil, nil)
	count := 0
	var totalKeyBytes, totalValueBytes int64

	for iter.Next() {
		count++

		key := iter.Key()
		value := iter.Value()

		totalKeyBytes += int64(len(key))
		totalValueBytes += int64(len(value))

		// Show only a few entries, without printing stored values.
		if count <= 10 {
			fmt.Printf(
				"  Entry %d: keyLen=%d valueLen=%d keyHex=%x\n",
				count, len(key), len(value), key,
			)
		}
	}

	iterErr := iter.Error()
	iter.Release()

	fmt.Println("\nResults")
	fmt.Println("-------")
	fmt.Printf("Entries read:     %d\n", count)
	fmt.Printf("Total key bytes:  %d\n", totalKeyBytes)
	fmt.Printf("Total value bytes: %d\n", totalValueBytes)

	if iterErr != nil {
		fmt.Printf("ITERATION FAILED: %v\n", iterErr)
		os.Exit(1)
	}

	fmt.Println("ITERATION SUCCEEDED")
	fmt.Println("\nTest completed.")
	_ = filepath.Separator // Not required; paths are handled by the OS.
}
