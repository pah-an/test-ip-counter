package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseIPv4(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected uint32
		isValid  bool
	}{
		{"Valid IP 1", "192.168.1.1", 3232235777, true},
		{"Valid IP 2", "8.8.8.8", 134744072, true},
		{"Valid IP 3", "0.0.0.0", 0, true},
		{"Valid IP 4", "255.255.255.255", 4294967295, true},
		{"Valid IP 5", "10.0.0.1", 167772161, true},
		{"Invalid - too many octets", "192.168.1.1.1", 0, false},
		{"Invalid - too few octets", "192.168.1", 0, false},
		{"Invalid - octet > 255", "256.168.1.1", 0, false},
		{"Invalid - letters", "192.168.a.1", 0, false},
		{"Invalid - empty", "", 0, false},
		{"Invalid - spaces", "192.168. 1.1", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, valid := ParseIPv4([]byte(tt.input))
			if valid != tt.isValid {
				t.Errorf("ParseIPv4(%q) validity = %v, want %v", tt.input, valid, tt.isValid)
			}
			if valid && result != tt.expected {
				t.Errorf("ParseIPv4(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestBitmap(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "test_bitmap.bin")

	bitmap, err := NewBitmap(tmpFile, 1024)
	if err != nil {
		t.Fatalf("NewBitmap failed: %v", err)
	}
	defer func() {
		_ = bitmap.Close()
	}()

	testIPs := []uint32{0, 1, 100, 127}

	for _, ip := range testIPs {
		if !bitmap.TestAndSet(ip) {
			t.Errorf("TestAndSet(%d) should return true for first set", ip)
		}
	}

	for _, ip := range testIPs {
		if bitmap.TestAndSet(ip) {
			t.Errorf("TestAndSet(%d) should return false for duplicate", ip)
		}
	}
}

func TestCountUniqueIPs(t *testing.T) {
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "test_ips.txt")
	bitmapFile := filepath.Join(tmpDir, "test_bitmap.bin")

	testData := `192.168.1.1
8.8.8.8
192.168.1.1
10.0.0.1
8.8.8.8
255.255.255.255
invalid.ip.address
192.168.1.1
`

	if err := os.WriteFile(inputFile, []byte(testData), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	unique, total, err := CountUniqueIPs(inputFile, bitmapFile, 0)
	if err != nil {
		t.Fatalf("CountUniqueIPs failed: %v", err)
	}

	expectedUnique := uint64(4)
	expectedTotal := uint64(7)

	if unique != expectedUnique {
		t.Errorf("Expected %d unique IPs, got %d", expectedUnique, unique)
	}

	if total != expectedTotal {
		t.Errorf("Expected %d total lines, got %d", expectedTotal, total)
	}

	_ = os.Remove(bitmapFile)
}

func TestCountUniqueIPs_EmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	inputFile := filepath.Join(tmpDir, "empty.txt")
	bitmapFile := filepath.Join(tmpDir, "bitmap.bin")

	if err := os.WriteFile(inputFile, []byte(""), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	unique, total, err := CountUniqueIPs(inputFile, bitmapFile, 0)
	if err != nil {
		t.Fatalf("CountUniqueIPs failed: %v", err)
	}

	if unique != 0 || total != 0 {
		t.Errorf("Expected 0 unique and 0 total for empty file, got %d and %d", unique, total)
	}
}

func TestCountUniqueIPs_NonExistentFile(t *testing.T) {
	_, _, err := CountUniqueIPs("nonexistent.txt", "bitmap.bin", 0)
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}
