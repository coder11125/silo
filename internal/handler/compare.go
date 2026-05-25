package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"silo/internal/ollama"
)

type compareRequest struct {
	Models   []string         `json:"models"`
	Messages []ollama.Message `json:"messages"`
}

type compareChunk struct {
	Model   string `json:"model"`
	Content string `json:"content"`
	Done    bool   `json:"done"`
	Error   string `json:"error,omitempty"`
}

func (h *Handler) CompareModels(w http.ResponseWriter, r *http.Request) {
	var req compareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if len(req.Models) < 2 {
		http.Error(w, "at least 2 models required", http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	type streamResult struct {
		Model   string
		Chunks  []ollama.ChatChunk
		Error   string
	}

	results := make(chan streamResult, len(req.Models))

	for _, model := range req.Models {
		go func(m string) {
			ch, err := h.ollama.Chat(m, req.Messages, nil)
			if err != nil {
				results <- streamResult{Model: m, Error: err.Error()}
				return
			}
			var chunks []ollama.ChatChunk
			for chunk := range ch {
				chunks = append(chunks, chunk)
			}
			results <- streamResult{Model: m, Chunks: chunks}
		}(model)
	}

	allResults := make(map[string]streamResult)
	for i := 0; i < len(req.Models); i++ {
		res := <-results
		allResults[res.Model] = res
	}

	for _, model := range req.Models {
		res := allResults[model]
		if res.Error != "" {
			data, _ := json.Marshal(compareChunk{Model: model, Error: res.Error})
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", string(data))
			flusher.Flush()
			continue
		}
		for _, chunk := range res.Chunks {
			content := ""
			if chunk.Message.Content != "" {
				content = chunk.Message.Content
			}
			data, _ := json.Marshal(compareChunk{
				Model:   model,
				Content: content,
				Done:    chunk.Done,
			})
			event := "delta"
			if chunk.Done {
				event = "done"
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(data))
			flusher.Flush()
		}
	}
}
