package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkParseIPv4(b *testing.B) {
	ips := [][]byte{
		[]byte("192.168.1.1"),
		[]byte("8.8.8.8"),
		[]byte("255.255.255.255"),
		[]byte("10.0.0.1"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ParseIPv4(ips[i%len(ips)])
	}
}

func BenchmarkBitmapTestAndSet(b *testing.B) {
	tmpFile := filepath.Join(b.TempDir(), "bench_bitmap.bin")
	bitmap, err := NewBitmap(tmpFile, 1<<32)
	if err != nil {
		b.Fatalf("NewBitmap failed: %v", err)
	}
	defer func() {
		_ = bitmap.Close()
	}()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bitmap.TestAndSet(uint32(i))
	}
}

func BenchmarkCountUniqueIPs_SmallFile(b *testing.B) {
	tmpDir := b.TempDir()
	inputFile := filepath.Join(tmpDir, "bench_ips.txt")

	file, err := os.Create(inputFile)
	if err != nil {
		b.Fatalf("Failed to create test file: %v", err)
	}

	for i := 0; i < 10000; i++ {
		_, _ = fmt.Fprintf(file, "192.168.%d.%d\n", i/256, i%256)
	}
	_ = file.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bitmapFile := filepath.Join(tmpDir, fmt.Sprintf("bitmap_%d.bin", i))
		_, _, err := CountUniqueIPs(inputFile, bitmapFile, 0)
		if err != nil {
			b.Fatalf("CountUniqueIPs failed: %v", err)
		}
		_ = os.Remove(bitmapFile)
	}
}

func BenchmarkCountUniqueIPs_LargeFile(b *testing.B) {
	tmpDir := b.TempDir()
	inputFile := filepath.Join(tmpDir, "bench_large_ips.txt")

	file, err := os.Create(inputFile)
	if err != nil {
		b.Fatalf("Failed to create test file: %v", err)
	}

	for i := 0; i < 1000000; i++ {
		a := (i >> 16) & 0xFF
		bb := (i >> 8) & 0xFF
		c := i & 0xFF
		_, _ = fmt.Fprintf(file, "10.%d.%d.%d\n", a, bb, c)
	}
	_ = file.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bitmapFile := filepath.Join(tmpDir, fmt.Sprintf("bitmap_large_%d.bin", i))
		_, _, err := CountUniqueIPs(inputFile, bitmapFile, 0)
		if err != nil {
			b.Fatalf("CountUniqueIPs failed: %v", err)
		}
		_ = os.Remove(bitmapFile)
	}
}
