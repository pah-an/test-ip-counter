package main

import (
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <path-to-ip-file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  %s ip_addresses.txt\n", os.Args[0])
		os.Exit(1)
	}

	filePath := os.Args[1]

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		log.Fatalf("Error: file '%s' does not exist", filePath)
	}

	bitmapPath := "bitmap.bin"
	_ = os.Remove(bitmapPath)

	fmt.Printf("IP Address Counter\n")
	fmt.Printf("==================\n")
	fmt.Printf("Input file: %s\n\n", filePath)

	start := time.Now()

	unique, total, err := CountUniqueIPs(filePath, bitmapPath, 5_000_000)

	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	elapsed := time.Since(start)

	_ = os.Remove(bitmapPath)

	fmt.Printf("\nResults:\n")
	fmt.Printf("--------\n")
	fmt.Printf("Total lines processed: %d\n", total)
	fmt.Printf("Unique IPv4 addresses: %d\n", unique)
	fmt.Printf("Duplicates:           %d\n", total-unique)
	fmt.Printf("Execution time:       %s\n", elapsed)

	if total > 0 {
		fmt.Printf("Processing speed:     %.2f M lines/sec\n",
			float64(total)/elapsed.Seconds()/1_000_000)
	}
}
