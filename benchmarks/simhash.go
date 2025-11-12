package benchmarks

import (
	"crypto/md5"
	"encoding/binary"
	"regexp"
	"strings"
)

const (
	defaultHashBits = 64
	batchSize       = 200
)

var (
	// Default word tokenizer pattern
	defaultTokenPattern = regexp.MustCompile(`[\w\p{Han}]+`)
)

// SimHash represents a simhash value
type SimHash uint64

// HashFeature represents a feature and its weight
type HashFeature struct {
	Feature string
	Weight  int
}

// ComputeSimHash generates a simhash from input text using default settings
func ComputeSimHash(text string) SimHash {
	s := NewSimHasher(defaultHashBits)
	return s.ComputeText(text)
}

// CompareSimHashes compares two simhashes and returns their Hamming distance
func CompareSimHashes(hash1, hash2 SimHash) float64 {
	x := uint64(hash1 ^ hash2)
	distance := 0
	for x != 0 {
		distance++
		x &= x - 1
	}
	return float64(distance)
}

// SimHasher holds configuration for computing simhashes
type SimHasher struct {
	bits int
}

// NewSimHasher creates a new SimHasher with the specified number of bits
func NewSimHasher(bits int) *SimHasher {
	if bits%8 != 0 {
		bits = 64 // Default to 64 bits if not multiple of 8
	}
	return &SimHasher{bits: bits}
}

// ComputeText generates a simhash from input text
func (s *SimHasher) ComputeText(text string) SimHash {
	// Tokenize text into features
	features := s.tokenize(text)

	// Convert features to weighted hash features
	weighted := make([]HashFeature, len(features))
	for i, f := range features {
		weighted[i] = HashFeature{Feature: f, Weight: 1}
	}

	return s.ComputeWeighted(weighted)
}

// ComputeWeighted generates a simhash from weighted features
func (s *SimHasher) ComputeWeighted(features []HashFeature) SimHash {
	if len(features) == 0 {
		return 0
	}

	// Initialize vector array
	vectors := make([]int, s.bits)

	// Process features in batches
	totalWeight := 0
	for _, feature := range features {
		if feature.Weight <= 0 {
			continue
		}

		// Hash the feature
		h := s.hashFeature(feature.Feature)

		// Update vector array
		for i := 0; i < s.bits; i++ {
			bit := (h >> uint(i)) & 1
			if bit == 1 {
				vectors[i] += feature.Weight
			} else {
				vectors[i] -= feature.Weight
			}
		}
		totalWeight += feature.Weight
	}

	// Build fingerprint from vectors
	var fingerprint uint64
	for i := 0; i < s.bits; i++ {
		if vectors[i] > 0 {
			fingerprint |= 1 << uint(i)
		}
	}

	return SimHash(fingerprint)
}

// hashFeature generates a hash value for a feature
func (s *SimHasher) hashFeature(feature string) uint64 {
	hasher := md5.New()
	hasher.Write([]byte(feature))
	hash := hasher.Sum(nil)
	return binary.BigEndian.Uint64(hash)
}

// tokenize breaks text into features (using word-based sliding window)
func (s *SimHasher) tokenize(text string) []string {
	// Convert to lowercase
	text = strings.ToLower(text)

	// Extract words using regexp
	words := defaultTokenPattern.FindAllString(text, -1)

	// Create sliding windows
	windowSize := 4
	if len(words) < windowSize {
		return words
	}

	features := make([]string, 0, len(words)-windowSize+1)
	for i := 0; i <= len(words)-windowSize; i++ {
		window := strings.Join(words[i:i+windowSize], " ")
		features = append(features, window)
	}

	return features
}
