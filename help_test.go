package aicommon

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type TimeAwareAITool struct{}

func (at TimeAwareAITool) Name() string {
	return "getTime"
}

func (at TimeAwareAITool) Description() string {
	return "Gets a real time by timezone"
}

func (at TimeAwareAITool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"timezone": map[string]any{
				"type":        "string",
				"description": "IANA timezone, e.g. Europe/Moscow",
			},
		},
		"required": []string{"timezone"},
	}
}

func (at TimeAwareAITool) Exec(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		Timezone string `json:"timezone"`
	}

	if err := json.Unmarshal(args, &params); err != nil {
		return "", err
	}

	loc, err := time.LoadLocation(params.Timezone)
	if err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	return time.Now().In(loc).Format(time.RFC3339), err
}

type AuthRequestProcessor string

func (a AuthRequestProcessor) ProcessRequest(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+string(a))
}

type registryTestTool struct {
	name string
}

func (t registryTestTool) Name() string        { return t.name }
func (t registryTestTool) Description() string { return "test tool" }
func (t registryTestTool) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}
func (t registryTestTool) Exec(context.Context, json.RawMessage) (string, error) {
	return "ok", nil
}

type registryTestProcessor string

func (p registryTestProcessor) ProcessRequest(req *http.Request) {
	req.Header.Set("X-Test-Processor", string(p))
}
