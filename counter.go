package main

import (
	"bufio"
	"fmt"
	"os"
)

// CountUniqueIPs counts unique IPv4 addresses in a file using a memory-mapped bitmap.
// Time: O(n), Space: O(1) - fixed 512 MB regardless of file size.
func CountUniqueIPs(filePath, bitmapPath string, progressInterval uint64) (unique, total uint64, err error) {
	const bitmapSize = 1 << 32

	bitmap, err := NewBitmap(bitmapPath, bitmapSize)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to create bitmap: %w", err)
	}
	defer func() {
		if closeErr := bitmap.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	f, err := os.Open(filePath)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to open file: %w", err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()

		if len(line) < 7 {
			continue
		}

		ip, valid := ParseIPv4(line)
		if !valid {
			continue
		}

		total++

		if bitmap.TestAndSet(ip) {
			unique++
		}

		if progressInterval > 0 && total%progressInterval == 0 {
			fmt.Printf("\rProcessed: %d   Unique: %d", total, unique)
		}
	}

	if progressInterval > 0 {
		fmt.Println()
	}

	if err = scanner.Err(); err != nil {
		return unique, total, fmt.Errorf("scanner error: %w", err)
	}

	return unique, total, nil
}
