#!/usr/bin/env python3
import timeit
import os
import statistics
from typing import List, Tuple
import resource
import time
import sys

# Add current directory to Python path to find simhash module
sys.path.append(os.path.dirname(__file__))

def measure_memory_usage() -> Tuple[float, float]:
    """Measure current and peak memory usage in MB."""
    usage = resource.getrusage(resource.RUSAGE_SELF)
    return usage.ru_maxrss / 1024.0, usage.ru_utime + usage.ru_stime

def run_simhash_benchmark(func, input_data: str, num_iterations: int = 1000) -> Tuple[float, float, float]:
    """Run a benchmark for SimHash computation."""
    times = []
    start_mem, start_time = measure_memory_usage()
    
    for _ in range(num_iterations):
        start = time.perf_counter()
        func(input_data)
        end = time.perf_counter()
        times.append(end - start)
    
    end_mem, end_time = measure_memory_usage()
    
    return (
        statistics.mean(times),  # average time
        statistics.stdev(times),  # standard deviation
        end_mem - start_mem  # memory usage
    )

def run_comparison_benchmark(func, hash1, hash2, num_iterations: int = 1000) -> Tuple[float, float]:
    """Run a benchmark for SimHash comparison."""
    times = []
    
    for _ in range(num_iterations):
        start = time.perf_counter()
        func(hash1, hash2)
        end = time.perf_counter()
        times.append(end - start)
    
    return statistics.mean(times), statistics.stdev(times)

def load_test_data() -> str:
    """Load test data from file."""
    with open("testdata/large.txt", "r") as f:
        return f.read()

def main():
    """Run all benchmarks."""
    # Import the SimHash implementation
    from simhash import Simhash
    
    # Load test data
    test_data = load_test_data()
    small_data = "This is a test string for simhash computation"
    
    # Create simhash function
    def compute_simhash(text):
        return Simhash(text).value
    
    # Run benchmarks
    print("\nRunning Python SimHash Benchmarks")
    print("-" * 50)
    
    # Small text benchmark
    print("\nSmall Text Benchmark:")
    avg_time, std_dev, mem_usage = run_simhash_benchmark(compute_simhash, small_data)
    print(f"Average Time: {avg_time*1000:.4f}ms")
    print(f"Std Dev: {std_dev*1000:.4f}ms")
    print(f"Memory Usage: {mem_usage:.2f}MB")
    
    # Large text benchmark
    print("\nLarge Text Benchmark:")
    avg_time, std_dev, mem_usage = run_simhash_benchmark(compute_simhash, test_data)
    print(f"Average Time: {avg_time*1000:.4f}ms")
    print(f"Std Dev: {std_dev*1000:.4f}ms")
    print(f"Memory Usage: {mem_usage:.2f}MB")
    
    # Hash comparison benchmark
    hash1 = compute_simhash(small_data)
    hash2 = compute_simhash(test_data)
    
    print("\nHash Comparison Benchmark:")
    avg_time, std_dev = run_comparison_benchmark(
        lambda h1, h2: bin(h1 ^ h2).count('1'),
        hash1, hash2
    )
    print(f"Average Time: {avg_time*1000:.4f}ms")
    print(f"Std Dev: {std_dev*1000:.4f}ms")

if __name__ == "__main__":
    main()