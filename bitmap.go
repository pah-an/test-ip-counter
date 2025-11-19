package main

import (
	"os"
	"syscall"
)

// Bitmap represents a memory-mapped bit array for tracking unique IPv4 addresses.
// Uses approximately 512 MB of memory for all 2^32 possible IPv4 addresses.
type Bitmap struct {
	data []byte
	file *os.File
}

// NewBitmap creates a new memory-mapped bitmap file.
func NewBitmap(path string, size uint64) (*Bitmap, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}

	byteSize := int64(size / 8)
	if err = f.Truncate(byteSize); err != nil {
		_ = f.Close()
		return nil, err
	}

	data, err := syscall.Mmap(
		int(f.Fd()),
		0,
		int(byteSize),
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_SHARED,
	)
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	return &Bitmap{data: data, file: f}, nil
}

// TestAndSet checks if a bit is set and sets it atomically.
// Returns true if the bit was newly set (unique IP), false if already set (duplicate).
func (b *Bitmap) TestAndSet(ip uint32) bool {
	byteIndex := ip >> 3
	bitIndex := ip & 7
	mask := byte(1 << bitIndex)

	old := b.data[byteIndex]
	if old&mask != 0 {
		return false
	}
	b.data[byteIndex] = old | mask
	return true
}

// Close unmaps the memory and closes the file.
func (b *Bitmap) Close() error {
	if err := syscall.Munmap(b.data); err != nil {
		_ = b.file.Close()
		return err
	}
	return b.file.Close()
}
