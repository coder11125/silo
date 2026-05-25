package rag

import (
	"math"
	"sort"
)

type SearchResult struct {
	DocumentID string  `json:"document_id"`
	ChunkIndex int     `json:"chunk_index"`
	Content    string  `json:"content"`
	Score      float32 `json:"score"`
}

func (e *Embedder) Search(query []float32, chunks [][]float32, contents []string, docIDs []string, topK int) []SearchResult {
	if len(chunks) == 0 {
		return nil
	}

	type scored struct {
		idx    int
		score  float32
	}

	results := make([]scored, len(chunks))
	for i, chunk := range chunks {
		score := CosineSimilarity(query, chunk)
		results[i] = scored{idx: i, score: score}
		if math.IsNaN(float64(score)) {
			results[i].score = 0
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if topK <= 0 || topK > len(results) {
		topK = len(results)
	}

	searchResults := make([]SearchResult, topK)
	for i := 0; i < topK; i++ {
		r := results[i]
		searchResults[i] = SearchResult{
			DocumentID: docIDs[r.idx],
			Content:    contents[r.idx],
			Score:      r.score,
		}
	}

	return searchResults
}
