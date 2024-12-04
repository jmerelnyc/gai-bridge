package google_test

import (
	"testing"

	"maragu.dev/is"

	"maragu.dev/gai-bridge"
	"maragu.dev/gai-bridge/clients/google"
)

func TestEmbedder_Embed(t *testing.T) {
	t.Run("can embed a text", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding001,
			Dimensions: 768,
		})

		res, err := e.Embed(t.Context(), gai-bridge.NewTextEmbedRequest("Embed this, please."))
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("panics with no parts", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding001,
			Dimensions: 768,
		})

		defer func() {
			r := recover()
			is.Equal(t, "no parts", r)
		}()

		_, _ = e.Embed(t.Context(), gai-bridge.EmbedRequest{})
	})

	t.Run("panics with unsupported part type", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding001,
			Dimensions: 768,
		})

		defer func() {
			r := recover()
			is.Equal(t, "unsupported part type for embedding: tool_call", r)
		}()

		_, _ = e.Embed(t.Context(), gai-bridge.EmbedRequest{
			Parts: []gai-bridge.Part{gai-bridge.ToolCallPart("id", "name", nil)},
		})
	})

	t.Run("can embed an image", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding2,
			Dimensions: 768,
		})

		req := gai-bridge.EmbedRequest{
			Parts: []gai-bridge.Part{gai-bridge.DataPart("image/jpeg", image)},
		}

		res, err := e.Embed(t.Context(), req)
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed audio", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding2,
			Dimensions: 768,
		})

		req := gai-bridge.EmbedRequest{
			Parts: []gai-bridge.Part{gai-bridge.DataPart("audio/mp4", audio)},
		}

		res, err := e.Embed(t.Context(), req)
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed video", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding2,
			Dimensions: 768,
		})

		req := gai-bridge.EmbedRequest{
			Parts: []gai-bridge.Part{gai-bridge.DataPart("video/quicktime", video)},
		}

		res, err := e.Embed(t.Context(), req)
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed a text with Vertex AI backend and API key", func(t *testing.T) {
		c := newVertexAIClientWithKey(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding001,
			Dimensions: 768,
		})

		res, err := e.Embed(t.Context(), gai-bridge.NewTextEmbedRequest("Embed this, please."))
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed a text with Vertex AI backend and service account", func(t *testing.T) {
		c := newVertexAIClientWithCredentials(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding001,
			Dimensions: 768,
		})

		res, err := e.Embed(t.Context(), gai-bridge.NewTextEmbedRequest("Embed this, please."))
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed a text with Embedding 2 on Vertex AI backend", func(t *testing.T) {
		c := newVertexAIClientWithCredentials(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding2,
			Dimensions: 768,
		})

		res, err := e.Embed(t.Context(), gai-bridge.NewTextEmbedRequest("Embed this, please."))
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed with a symmetric task prefix", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding2,
			Dimensions: 768,
		})

		text := google.FormatEmbedTask(google.EmbedTaskClassification, "Paris is the capital of France.")
		res, err := e.Embed(t.Context(), gai-bridge.NewTextEmbedRequest(text))
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed with a task query prefix", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding2,
			Dimensions: 768,
		})

		text := google.FormatEmbedTaskQuery(google.EmbedTaskSearchResult, "what is the capital of France?")
		res, err := e.Embed(t.Context(), gai-bridge.NewTextEmbedRequest(text))
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed a document with a title", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding2,
			Dimensions: 768,
		})

		text := google.FormatEmbedTaskDocument(google.EmbedTaskSearchResult, "France", "Paris is the capital of France.")
		res, err := e.Embed(t.Context(), gai-bridge.NewTextEmbedRequest(text))
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})

	t.Run("can embed a mixture of text, image, audio, and video", func(t *testing.T) {
		c := newClient(t)

		e := c.NewEmbedder(google.NewEmbedderOptions{
			Model:      google.EmbedModelGeminiEmbedding2,
			Dimensions: 768,
		})

		req := gai-bridge.EmbedRequest{
			Parts: []gai-bridge.Part{
				gai-bridge.TextPart("A multimedia embedding test."),
				gai-bridge.DataPart("image/jpeg", image),
				gai-bridge.DataPart("audio/mp4", audio),
				gai-bridge.DataPart("video/quicktime", video),
			},
		}

		res, err := e.Embed(t.Context(), req)
		is.NotError(t, err)

		is.Equal(t, 768, len(res.Embedding))
	})
}

func TestFormatEmbedTask(t *testing.T) {
	t.Run("formats_v2 symmetric task with query prefix", func(t *testing.T) {
		is.Equal(t, "task: classification | query: hello", google.FormatEmbedTask(google.EmbedTaskClassification, "hello"))
	})
}

func TestFormatEmbedTaskQuery(t *testing.T) {
	t.Run("formats_v2 asymmetric task with query prefix", func(t *testing.T) {
		is.Equal(t, "task: search result | query: hello", google.FormatEmbedTaskQuery(google.EmbedTaskSearchResult, "hello"))
	})
}

func TestFormatEmbedTaskDocument(t *testing.T) {
	t.Run("formats_v2 with title and text", func(t *testing.T) {
		is.Equal(t, "title: France | text: Paris is the capital.", google.FormatEmbedTaskDocument(google.EmbedTaskSearchResult, "France", "Paris is the capital."))
	})

	t.Run("uses none when title is empty", func(t *testing.T) {
		is.Equal(t, "title: none | text: Paris is the capital.", google.FormatEmbedTaskDocument(google.EmbedTaskSearchResult, "", "Paris is the capital."))
	})
}
