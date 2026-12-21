package aicommon

import (
	"context"
	"encoding/json"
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
