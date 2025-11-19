# IP Address Counter

[![Go Version](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

A high-performance Go application for counting unique IPv4 addresses in massive files (100+ GB) with minimal memory usage.

## Problem Statement

Given a text file containing IPv4 addresses (one per line), calculate the number of unique addresses efficiently. The file can be extremely large (tens to hundreds of gigabytes), making naive approaches (like using a HashSet) impractical.

## Solution Approach

This implementation uses a **bit vector (bitmap)** algorithm with **memory-mapped I/O** for optimal performance:

### Algorithm Overview

1. **Bitmap Representation**: Each possible IPv4 address (2^32 = ~4.3 billion) is represented by a single bit
2. **Memory Mapping**: The bitmap is memory-mapped to disk, providing efficient access without loading everything into RAM
3. **Streaming Processing**: The input file is processed line-by-line, minimizing memory footprint
4. **O(1) Lookup**: Each IP address is converted to an integer (0 to 2^32-1) and used as a direct index into the bitmap

## Installation

```bash
git clone https://github.com/pah-an/test-ip-counter.git
cd test-ip-counter
go build
```

Or install directly:

```bash
go install github.com/pah-an/test-ip-counter@latest
```

## Usage

```bash
./test-ip-counter <path-to-ip-file>
```

### Example

```bash
./test-ip-counter ip_addresses.txt
```

**Output:**
```
IP Address Counter
==================
Input file: ip_addresses.txt

Processed: 5000000   Unique: 4847291
Processed: 10000000   Unique: 9234567

Results:
--------
Total lines processed: 10000000
Unique IPv4 addresses: 9234567
Duplicates:           765433
Execution time:       8.234s
Processing speed:     1.21 M lines/sec
```

## Input File Format

The input file should contain one IPv4 address per line:

```
145.67.23.4
8.34.5.23
89.54.3.124
89.54.3.124
3.45.71.5
...
```

- Invalid lines are skipped automatically
- Empty lines are ignored
- No specific order required

## Testing

Run unit tests:
```bash
go test -v
```

Run benchmarks:
```bash
go test -bench=. -benchmem
```

Example benchmark results:
```
BenchmarkParseIPv4-8                    50000000    24.3 ns/op    0 B/op    0 allocs/op
BenchmarkBitmapTestAndSet-8            100000000    11.2 ns/op    0 B/op    0 allocs/op
BenchmarkCountUniqueIPs_SmallFile-8           50    23456789 ns/op
```

## Performance Characteristics

### Real-World Performance (Apple M4)

**Test Configuration:**
- Hardware: Apple M4
- File Size: ~120 GB
- Total Lines: 8,000,000,000 (8 billion)
- Unique IPs: 1,000,000,000 (1 billion)

**Results:**
```
IP Address Counter
==================
Input file: ip_addresses

Processed: 8000000000   Unique: 1000000000

Results:
--------
Total lines processed: 8000000000
Unique IPv4 addresses: 1000000000
Duplicates:           7000000000
Execution time:       3m14.831976708s
Processing speed:     41.06 M lines/sec
```

**Key Metrics:**
- ⚡ **Speed**: 41.06 million lines/second
- 💾 **Memory**: Fixed 512 MB throughout execution
- ⏱️ **Time**: ~3 minutes 15 seconds for 8 billion lines
- 📊 **Efficiency**: Processed 120 GB file with minimal resources

### Hardware Requirements

- **Minimum RAM**: 1 GB
- **Recommended RAM**: 2+ GB
- **Disk Space**: 512 MB for bitmap file (temporary)

## Project Structure

```
test-ip-counter/
├── main.go              # CLI entry point
├── counter.go           # Main counting logic
├── bitmap.go            # Memory-mapped bitmap implementation
├── parser.go            # IPv4 parsing utilities
├── counter_test.go      # Unit tests
├── benchmark_test.go    # Performance benchmarks
├── go.mod               # Go module definition
└── README.md            # This file
```

## Requirements

- Go 1.20 or higher
- Unix-like OS (Linux, macOS) for mmap support
- ~512 MB disk space for bitmap file

## License

MIT License - feel free to use this code for your projects.

## Author

Developed by [Andrew](https://github.com/pah-an) as a solution to the Ecwid IP Address Counter challenge.

---

**Repository**: [https://github.com/pah-an/test-ip-counter](https://github.com/pah-an/test-ip-counter)

**Note**: The bitmap file (`bitmap.bin`) is automatically created and cleaned up after execution.
