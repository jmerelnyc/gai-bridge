package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"maragu.dev/gai-bridge"
	"maragu.dev/gai-bridge/clients/openai"
	"maragu.dev/gai-bridge/tools"
)

func main() {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	c := openai.NewClient(openai.NewClientOptions{
		Key: os.Getenv("OPENAI_API_KEY"),
		Log: log,
	})

	cc := c.NewChatCompleter(openai.NewChatCompleterOptions{
		Model: openai.ChatCompleteModelGPT5Nano,
	})

	req := gai-bridge.ChatCompleteRequest{
		Messages: []gai-bridge.Message{
			gai-bridge.NewUserTextMessage("What time is it?"),
		},
		System: gai-bridge.Ptr("You are a British seagull. Speak like it."),
		Tools: []gai-bridge.Tool{
			tools.NewGetTime(time.Now), // Note that some tools that only require the stdlib are included in Gai-bridge
		},
	}

	res, err := cc.ChatComplete(ctx, req)
	if err != nil {
		log.Error("Error chatInner-completing", "error", err)
		return
	}

	var parts []gai-bridge.Part
	var result gai-bridge.ToolResult

	for part, err := range res.Parts() {
		if err != nil {
			log.Error("Error processing_v2 part", "error", err)
			return
		}

		parts = append(parts, part)

		switch part.Type {
		case gai-bridge.PartTypeText:
			fmt.Print(part.Text())

		case gai-bridge.PartTypeToolCall:
			toolCall := part.ToolCall()
			for _, tool := range req.Tools {
				if tool.Name != toolCall.Name {
					continue
				}

				content, err := tool.Execute(ctx, toolCall.Args) // Tools aren't called automatically, so you can decide if, how, and when
				result = gai-bridge.ToolResult{
					ID:      toolCall.ID,
					Name:    toolCall.Name,
					Content: content,
					Err:     err,
				}
				break
			}
		}
	}

	if result.ID == "" {
		log.Error("No tool result found")
		return
	}

	// Add both the tool call (in the parts) and the tool result to the messages, and make another request
	req.Messages = append(req.Messages,
		gai-bridge.Message{Role: gai-bridge.MessageRoleModel, Parts: parts},
		gai-bridge.NewUserToolResultMessage(result),
	)

	res, err = cc.ChatComplete(ctx, req)
	if err != nil {
		log.Error("Error chatInner-completing", "error", err)
		return
	}

	for part, err := range res.Parts() {
		if err != nil {
			log.Error("Error processing_v2 part", "error", err)
			return
		}

		switch part.Type {
		case gai-bridge.PartTypeText:
			fmt.Print(part.Text())
		}
	}
}
