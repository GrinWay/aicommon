package aicommon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/grinway/aicommon/internal/llm"
	"github.com/grinway/aicommon/internal/reqprocessor"
	t "github.com/grinway/aicommon/internal/tool"
)

func (a *Agent) nextMessage(ctx context.Context, conversationHistory []llm.Message) (llm.Message, error) {
	toolChoice := a.ToolChoice
	if "" == toolChoice {
		toolChoice = "auto"
	}

	payload := map[string]any{
		"model":       a.Model,
		"messages":    conversationHistory,
		"tools":       a.toolDefinitions(),
		"tool_choice": toolChoice,
		"temperature": a.Temperature,
		"stream":      a.Stream,
	}

	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return llm.Message{}, err
	}
	body := bytes.NewReader(rawPayload)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		a.URL,
		body,
	)
	if nil != err {
		return llm.Message{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	for _, requestProcessor := range reqprocessor.GetRequestProcessors() {
		requestProcessor.ProcessRequest(req)
	}

	response, err := a.Client.Do(req)
	if err != nil {
		return llm.Message{}, err
	}
	defer response.Body.Close()

	if http.StatusOK != response.StatusCode {
		body, err := io.ReadAll(response.Body)
		if nil != err {
			return llm.Message{}, fmt.Errorf("%w: http response status code '%s'", llmErr, response.Status)
		}
		return llm.Message{}, fmt.Errorf("%w: http response status code '%s' | %s", llmErr, response.Status, body)
	}

	choicesList := llm.Choices{}
	if err = json.NewDecoder(response.Body).Decode(&choicesList); nil != err {
		return llm.Message{}, err
	}
	choices := choicesList.Choices

	if 0 == len(choices) {
		return llm.Message{}, emptyLLMResponseErr
	}

	return choices[0].Message, nil
}

func (a *Agent) toolDefinitions() []map[string]any {
	definitions := make([]map[string]any, 0, len(t.Tools))

	for _, tool := range t.Tools {
		definitions = append(definitions, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        tool.Name(),
				"description": tool.Description(),
				"parameters":  tool.Parameters(),
			},
		})
	}

	return definitions
}
