package aicommon

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/grinway/aicommon/internal/llm"
)

// Run sends a conversation to the LLM and executes any tools requested by it.
// A configured Agent may be used by multiple goroutines concurrently.
func (a *Agent) Run(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	if a == nil {
		return "", NilAgentErr
	}
	if ctx == nil {
		return "", NilCtxErr
	}
	if userPrompt == "" {
		return "", UserPromptEmptyErr
	}
	if a.Client == nil {
		return "", NilHttpClientErr
	}
	if 0 >= a.Iterations {
		return "", AgentIterationLimitExceeded
	}

	conversationHistory := make([]llm.Message, 0, 2)
	if systemPrompt != "" {
		conversationHistory = append(conversationHistory, llm.Message{
			Role:    SYS_PROMPT_ROLE,
			Content: systemPrompt,
		})
	}
	conversationHistory = append(conversationHistory, llm.Message{
		Role:    USER_PROMPT_ROLE,
		Content: userPrompt,
	})

	for range a.Iterations {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		nextMessage, err := a.nextMessage(ctx, conversationHistory)
		if err != nil {
			return "", err
		}
		conversationHistory = append(conversationHistory, nextMessage)

		if len(nextMessage.ToolCalls) == 0 {
			return nextMessage.Content, nil
		}

		for _, toolCall := range nextMessage.ToolCalls {
			if err := ctx.Err(); err != nil {
				return "", err
			}

			var content string
			currentTool, ok := a.toolByName(toolCall.Function.Name)
			if !ok {
				content = ToolNotFoundErr.Error()
			} else {
				content, err = currentTool.Exec(
					ctx,
					json.RawMessage(toolCall.Function.Args),
				)
				if err != nil {
					content = fmt.Errorf("%w: %w", ToolErr, err).Error()
				}
			}

			conversationHistory = append(conversationHistory, llm.Message{
				Role:       TOOL_PROMPT_ROLE,
				Content:    content,
				ToolCallID: toolCall.ID,
			})
		}
	}

	return "", AgentIterationLimitExceeded
}
