package aicommon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/grinway/aicommon/internal/llm"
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
		"stream":      false,
	}

	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return llm.Message{}, fmt.Errorf("%w: %w", MarshalLLMRequestErr, err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		a.URL,
		bytes.NewReader(rawPayload),
	)
	if err != nil {
		return llm.Message{}, fmt.Errorf("%w: %w", CreateLLMRequestErr, err)
	}

	req.Header.Set("Content-Type", "application/json")

	for _, requestProcessor := range a.requestProcessorsSnapshot() {
		requestProcessor.ProcessRequest(req)
	}

	response, err := a.Client.Do(req)
	if err != nil {
		return llm.Message{}, fmt.Errorf("%w: %w", SendLLMRequestErr, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		responseBody, readErr := io.ReadAll(response.Body)
		if readErr != nil {
			return llm.Message{}, fmt.Errorf(
				"%w: HTTP status %q",
				LLMErr,
				response.Status,
			)
		}
		return llm.Message{}, fmt.Errorf(
			"%w: HTTP status %q | %s",
			LLMErr,
			response.Status,
			responseBody,
		)
	}

	var choicesList llm.Choices
	if err := json.NewDecoder(response.Body).Decode(&choicesList); err != nil {
		return llm.Message{}, fmt.Errorf("%w: %w", DecodeLLMResponseErr, err)
	}
	if 0 == len(choicesList.Choices) {
		return llm.Message{}, EmptyLLMResponseErr
	}

	return choicesList.Choices[0].Message, nil
}

type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}
