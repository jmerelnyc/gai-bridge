# gai-bridge

Go library for unified access to foundational AI models

## motivation

Working with multiple AI providers means dealing with different APIs, authentication schemes, and request formats. When you want to switch from OpenAI to Anthropic or add a local model, you end up rewriting integration code. gai-bridge solves this by providing a single interface for LLM interactions. Write your code once, swap providers through configuration. It handles the translation layer so you can focus on your application logic instead of API peculiarities.

## architecture

```mermaid
graph TD
    A[Your Application] --> B[gai-bridge Client]
    B --> C{Provider Router}
    C --> D[OpenAI Adapter]
    C --> E[Anthropic Adapter]
    C --> F[Gemini Adapter]
    C --> G[Ollama Adapter]
    D --> H[OpenAI API]
    E --> I[Anthropic API]
    F --> J[Google AI API]
    G --> K[Ollama Local]
    
    style B fill:#e1f5ff
    style C fill:#fff4e1
```

## getting started

### install

```
go get github.com/yourusername/gai-bridge
```

### quickstart

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/yourusername/gai-bridge/pkg/client"
    "github.com/yourusername/gai-bridge/pkg/provider"
)

func main() {
    cfg := &client.Config{
        Provider: provider.OpenAI,
        APIKey:   "sk-your-api-key",
        Model:    "gpt-4",
    }
    
    c, err := client.New(cfg)
    if err != nil {
        log.Fatal(err)
    }
    
    resp, err := c.Complete(context.Background(), &client.Request{
        Messages: []client.Message{
            {Role: "user", Content: "What is the capital of France?"},
        },
        MaxTokens: 100,
    })
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println(resp.Content)
}
```

## how it works

gai-bridge uses an adapter pattern. Each provider (OpenAI, Anthropic, etc.) implements a common interface that handles request translation, authentication, and response normalization. When you make a request, the client routes it to the appropriate adapter based on your configuration. The adapter transforms your generic request into provider-specific format, makes the HTTP call, then translates the response back to a standard structure. This means you write against one API surface regardless of the underlying provider. Streaming responses, function calling, and multimodal inputs are all abstracted the same way.

## configuration

### basic config

```go
cfg := &client.Config{
    Provider:  provider.Anthropic,
    APIKey:    os.Getenv("ANTHROPIC_API_KEY"),
    Model:     "claude-3-opus-20240229",
    Timeout:   30 * time.Second,
}
```

### provider-specific options

```go
cfg := &client.Config{
    Provider: provider.OpenAI,
    APIKey:   os.Getenv("OPENAI_API_KEY"),
    Model:    "gpt-4-turbo-preview",
    Options: map[string]interface{}{
        "organization": "org-123",
        "base_url":     "https://custom-endpoint.com/v1",
    },
}
```

### supported providers

- `provider.OpenAI` - OpenAI GPT models
- `provider.Anthropic` - Claude models
- `provider.Gemini` - Google Gemini models
- `provider.Ollama` - Local Ollama instances
- `provider.AzureOpenAI` - Azure OpenAI Service

### environment variables

```bash
export GAI_PROVIDER=openai
export GAI_API_KEY=sk-your-key
export GAI_MODEL=gpt-4
```

Load from environment:

```go
cfg, err := client.NewConfigFromEnv()
```

## faq

**Can I use multiple providers in the same application?**

Yes. Create separate client instances with different configs. Each client maintains its own provider connection.

**Does this support streaming?**

Yes. Use `client.Stream()` which returns a channel of response chunks. Works across all providers that support streaming.

**What about function calling?**

Supported through the `Tools` field in requests. The library translates between different function calling formats (OpenAI vs Anthropic schemas).

**How are errors handled across providers?**

Provider-specific errors are wrapped into standard error types (`ErrRateLimit`, `ErrInvalidRequest`, `ErrModelNotFound`, etc.) so you can handle them uniformly.

**Can I add custom providers?**

Yes. Implement the `provider.Provider` interface and register it with `client.RegisterProvider()`.

**What about context and timeouts?**

All requests accept `context.Context`. Use context deadlines for timeouts, or set `Config.Timeout` for a default per-request timeout.

## license

MIT
