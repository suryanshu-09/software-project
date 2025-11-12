package benchmarks

import (
	"os"
	"runtime"
	"testing"
)

var (
	testPages = []string{
		"http://example.com/page1",
		"http://example.com/page2",
		"http://example.com/page3",
	}
)

// BenchmarkSinglePageProcessing benchmarks processing a single webpage
func BenchmarkSinglePageProcessing(b *testing.B) {
	content, err := os.ReadFile("testdata/large.txt")
	if err != nil {
		b.Skip("Test data not available")
	}

	runtime.GC()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ProcessWebPage(string(content))
	}
}

// BenchmarkParallelPageProcessing benchmarks parallel webpage processing
func BenchmarkParallelPageProcessing(b *testing.B) {
	content, err := os.ReadFile("testdata/large.txt")
	if err != nil {
		b.Skip("Test data not available")
	}

	runtime.GC()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = ProcessWebPage(string(content))
		}
	})
}

// BenchmarkBatchProcessing benchmarks processing multiple pages in batch
func BenchmarkBatchProcessing(b *testing.B) {
	content, err := os.ReadFile("testdata/large.txt")
	if err != nil {
		b.Skip("Test data not available")
	}

	pages := []string{
		string(content),
		string(content),
		string(content),
	}

	runtime.GC()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ProcessPages(pages)
	}
}

// Memory allocation benchmark for page processing
func BenchmarkPageProcessingMemory(b *testing.B) {
	content, err := os.ReadFile("testdata/large.txt")
	if err != nil {
		b.Skip("Test data not available")
	}

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = ProcessWebPage(string(content))
	}
}
