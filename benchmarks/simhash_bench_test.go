package benchmarks

import (
	"os"
	"runtime"
	"testing"
)

var (
	testStrings = []string{
		"This is a test string for simhash computation",
		"Another test string with different content",
		"A completely different string to test hash differences",
		"Yet another unique string for testing purposes",
	}

	// Load larger test data files during init()
	largeText string
)

func init() {
	// Load test data
	data, err := os.ReadFile("testdata/large.txt")
	if err == nil {
		largeText = string(data)
	}
}

// BenchmarkSimHashComputation benchmarks the basic simhash computation
func BenchmarkSimHashComputation(b *testing.B) {
	runtime.GC() // Run GC before benchmark

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, str := range testStrings {
			_ = ComputeSimHash(str)
		}
	}
}

// BenchmarkSimHashLargeText benchmarks simhash computation on large text
func BenchmarkSimHashLargeText(b *testing.B) {
	if largeText == "" {
		b.Skip("Large text file not loaded")
	}

	runtime.GC()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ComputeSimHash(largeText)
	}
}

// BenchmarkSimHashComparison benchmarks the comparison of two simhashes
func BenchmarkSimHashComparison(b *testing.B) {
	// Generate two simhashes to compare
	hash1 := ComputeSimHash(testStrings[0])
	hash2 := ComputeSimHash(testStrings[1])

	runtime.GC()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CompareSimHashes(hash1, hash2)
	}
}

// BenchmarkParallelSimHash benchmarks parallel simhash computation
func BenchmarkParallelSimHash(b *testing.B) {
	runtime.GC()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			for _, str := range testStrings {
				_ = ComputeSimHash(str)
			}
		}
	})
}

// Memory allocation benchmark
func BenchmarkSimHashMemoryAlloc(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = ComputeSimHash(testStrings[0])
	}
}
