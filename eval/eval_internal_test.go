package eval

import (
	"testing"

	"maragu.dev/is"

	"maragu.dev/gai-bridge"
)

func TestSampleText(t *testing.T) {
	t.Run("returns empty string for nil parts", func(t *testing.T) {
		is.Equal(t, "", sampleText(nil))
	})

	t.Run("returns empty string for empty parts", func(t *testing.T) {
		is.Equal(t, "", sampleText([]gai-bridge.Part{}))
	})

	t.Run("returns text from a single text part", func(t *testing.T) {
		parts := []gai-bridge.Part{gai-bridge.TextPart("hello")}
		is.Equal(t, "hello", sampleText(parts))
	})

	t.Run("concatenates multiple text parts", func(t *testing.T) {
		parts := []gai-bridge.Part{gai-bridge.TextPart("hello"), gai-bridge.TextPart(" world")}
		is.Equal(t, "hello world", sampleText(parts))
	})

	t.Run("panics on data parts", func(t *testing.T) {
		defer func() {
			r := recover()
			is.Equal(t, "sampleText: all parts must be text, got data", r)
		}()

		sampleText([]gai-bridge.Part{
			gai-bridge.DataPart("image/jpeg", []byte("not real image data")),
		})
	})

	t.Run("panics on mixed parts", func(t *testing.T) {
		defer func() {
			r := recover()
			is.Equal(t, "sampleText: all parts must be text, got data", r)
		}()

		sampleText([]gai-bridge.Part{
			gai-bridge.TextPart("before"),
			gai-bridge.DataPart("image/jpeg", []byte("not real image data")),
		})
	})
}
