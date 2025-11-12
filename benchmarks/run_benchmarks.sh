#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}Setting up Benchmark Environment${NC}"
echo "============================="

# Clean up any existing virtual environment
if [ -d ".venv" ]; then
    echo -e "${GREEN}Removing existing virtual environment${NC}"
    rm -rf .venv
fi

# Setup Python virtual environment
echo -e "${GREEN}Creating Python virtual environment${NC}"
python3 -m venv .venv || {
    echo "Error: Failed to create virtual environment"
    exit 1
}

# Activate virtual environment
echo -e "${GREEN}Activating virtual environment${NC}"
source .venv/bin/activate

# Upgrade pip
echo -e "${GREEN}Upgrading pip${NC}"
pip install --upgrade pip

# Install dependencies
echo -e "${GREEN}Installing Python dependencies${NC}"
pip install -r requirements.txt

echo -e "\n${BLUE}Starting Benchmark Suite${NC}"
echo "=========================="

# Run Go benchmarks
echo -e "\n${GREEN}Running Go Benchmarks${NC}"
echo "--------------------"
go test -bench=. -benchmem

# Run Python benchmarks
echo -e "\n${GREEN}Running Python Benchmarks${NC}"
echo "----------------------"
python3 python_bench.py

# Deactivate virtual environment
deactivate

echo -e "\n${BLUE}Benchmark Suite Complete${NC}"
echo "========================="