package evals_test

import (
	"context"
	"math/rand/v2"
	"testing"

	"maragu.dev/gai-bridge"
	"maragu.dev/gai-bridge/eval"
)

// TestEvalPing evaluates pinging the model.
// All evals must be prefixed with "TestEval".
func TestEvalPing(t *testing.T) {
	// Evals only run if "go test" is being run with "-test.run=TestEval", e.g.: "go test -test.run=TestEval ./..."
	eval.Run(t, "answers with a pong", func(t *testing.T, e *eval.E) {
		// Initialize our intensely powerful in-memory foundation model,
		// which can do both chat completion and embedding.
		model := &powerfulModel{response: "plong", dimensions: 3}

		// Send our input message to the model and get a streaming output back.
		input := "ping"
		res, err := model.ChatComplete(t.Context(), gai-bridge.ChatCompleteRequest{
			Messages: []gai-bridge.Message{
				gai-bridge.NewUserTextMessage(input),
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		// The output is streamed and accessible through an iterator via the Parts() method.
		var output string
		for part, err := range res.Parts() {
			if err != nil {
				t.Fatal(err)
			}
			output += part.Text()
		}

		// Create a sample to pass to the scorer.
		sample := eval.NewTextSample(input, "pong", output)

		// Score the sample using a lexical similarity scorer with the Levenshtein distance.
		lexicalSimilarityResult := e.Score(sample, eval.LexicalSimilarityScorer(eval.LevenshteinDistance))

		// Also score with a semantic similarity scorer based on embedding vectors and cosine similarity.
		semanticSimilarityResult := e.Score(sample, eval.SemanticSimilarityScorer(t, model, eval.CosineSimilarity))

		// Log the sample, results, and timing information.
		e.Log(sample, lexicalSimilarityResult, semanticSimilarityResult)
	})
}

type powerfulModel struct {
	dimensions int
	response   string
}

// ChatComplete satisfies [gai-bridge.ChatCompleter].
func (m *powerfulModel) ChatComplete(ctx context.Context, req gai-bridge.ChatCompleteRequest) (gai-bridge.ChatCompleteResponse, error) {
	return gai-bridge.NewChatCompleteResponse(func(yield func(gai-bridge.Part, error) bool) {
		if !yield(gai-bridge.TextPart(m.response), nil) {
			return
		}
	}), nil
}

var _ gai-bridge.ChatCompleter = (*powerfulModel)(nil)

// Embed satisfies [gai-bridge.Embedder].
func (m *powerfulModel) Embed(ctx context.Context, req gai-bridge.EmbedRequest) (gai-bridge.EmbedResponse[float64], error) {
	var embedding []float64
	for range m.dimensions {
		embedding = append(embedding, rand.Float64())
	}
	return gai-bridge.EmbedResponse[float64]{Embedding: embedding}, nil
}

var _ gai-bridge.Embedder[float64] = (*powerfulModel)(nil)
