package aicommon

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/grinway/aicommon/internal/llm"
	"github.com/grinway/aicommon/internal/reqprocessor"
	t "github.com/grinway/aicommon/internal/tool"
)

func (a *Agent) Run(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	if "" == userPrompt {
		return "", userPromptEmptyErr
	}
	conversationHistory := []llm.Message{}
	if "" != systemPrompt {
		conversationHistory = append(conversationHistory, llm.Message{
			Role:    "system",
			Content: systemPrompt,
		})
	}
	conversationHistory = append(conversationHistory, llm.Message{
		Role:    "user",
		Content: userPrompt,
	})

	for range a.Iterations {
		nextMessage, err := a.nextMessage(ctx, conversationHistory)
		if err != nil {
			return "", err
		}
		conversationHistory = append(conversationHistory, nextMessage)

		if 0 == len(nextMessage.ToolCalls) {
			return nextMessage.Content, nil
		}

		for _, toolCall := range nextMessage.ToolCalls {
			if err := ctx.Err(); err != nil {
				return "", err
			}

			var content string

			tool, ok := t.Tools[toolCall.Function.Name]
			if !ok {
				content = toolNotFoundErr.Error()
			} else {
				content, err = tool.Exec(
					ctx,
					json.RawMessage(toolCall.Function.Args),
				)
				if err != nil {
					content = fmt.Errorf("%w: %s", toolErr, err).Error()
				}
			}

			conversationHistory = append(conversationHistory, llm.Message{
				Role:       "tool",
				Content:    content,
				ToolCallID: toolCall.ID,
			})
		}
	}

	return "", agentIterationLimitExceeded
}

func (a *Agent) RegisterTools(tools ...t.Tool) {
	if nil == t.Tools {
		t.Tools = make(map[string]t.Tool)
	}
	for _, tool := range tools {
		if _, ok := t.Tools[tool.Name()]; ok {
			log.Fatalf("Tool '%s' is already registered", tool.Name())
		}

		t.Tools[tool.Name()] = tool
	}
}

func (a *Agent) RegisterRequestProcessors(processors ...reqprocessor.RequestProcessor) {
	reqprocessor.Register(processors...)
}
