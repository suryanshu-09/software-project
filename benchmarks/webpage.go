package benchmarks

// webProcessor provides webpage processing capabilities
type webProcessor struct {
	hasher *SimHasher
}

// newWebProcessor creates a new webProcessor
func newWebProcessor() *webProcessor {
	return &webProcessor{
		hasher: NewSimHasher(defaultHashBits),
	}
}

// process processes a single webpage and returns its simhash
func (w *webProcessor) process(content string) SimHash {
	return w.hasher.ComputeText(content)
}

// processBatch processes multiple pages in batch and returns their simhashes
func (w *webProcessor) processBatch(pages []string) []SimHash {
	results := make([]SimHash, len(pages))
	for i, page := range pages {
		results[i] = w.process(page)
	}
	return results
}

var defaultProcessor = newWebProcessor()

// ProcessWebPage processes a single webpage and returns its simhash
func ProcessWebPage(content string) SimHash {
	return defaultProcessor.process(content)
}

// ProcessPages processes multiple pages in batch and returns their simhashes
func ProcessPages(pages []string) []SimHash {
	return defaultProcessor.processBatch(pages)
}
