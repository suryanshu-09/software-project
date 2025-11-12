# Benchmarks for we-go-wayback vs waybackmachine-diff

This directory contains benchmarks comparing the performance of the Go implementation (we-go-wayback) against the original Python implementation (waybackmachine-diff).

## Structure

```
benchmarks/
├── simhash_bench_test.go     # Go SimHash benchmarks
├── webpage_bench_test.go     # Go webpage processing benchmarks
├── python_bench.py          # Python implementation benchmarks
├── run_benchmarks.sh        # Benchmark runner script
└── testdata/               # Test data for benchmarks
    └── large.txt           # Large text file for testing
```

## Requirements

- Go 1.16 or later
- Python 3.7 or later
- virtualenv or venv (usually comes with Python 3)

## Running the Benchmarks

Simply run the benchmark script which will:
1. Set up a Python virtual environment
2. Install all required dependencies
3. Run the benchmarks
4. Clean up

```bash
./run_benchmarks.sh
```

## Manual Setup (if needed)

If you prefer to set up the environment manually:

1. Create and activate Python virtual environment:
   ```bash
   python3 -m venv venv
   source venv/bin/activate  # On Windows: venv\Scripts\activate
   ```

2. Install Python dependencies:
   ```bash
   pip install -r requirements.txt
   ```

3. Run the benchmarks:
   ```bash
   # Run Go benchmarks
   go test -bench=. -benchmem

   # Run Python benchmarks
   python3 python_bench.py
   ```

## Benchmark Categories

1. SimHash Computation
   - Small text computation
   - Large text computation
   - Parallel computation

2. Webpage Processing
   - Single page processing
   - Batch processing
   - Concurrent processing

3. Memory Usage
   - Memory allocation tracking
   - Peak memory usage
   - GC impact

## Contributing

To add new benchmarks:
1. For Go benchmarks: Add test functions to `*_bench_test.go` files
2. For Python benchmarks: Add functions to `python_bench.py`
3. Update the runner script if needed

## Notes

- The benchmark runner automatically sets up a clean Python environment
- Memory usage is tracked for both implementations
- Each benchmark runs multiple iterations for accurate results
- Results include execution time and memory metrics