package aicommon

import (
	"context"
	"encoding/json"
)

// Tool describes a function the agent can execute when requested by the LLM.
// Implementations must be safe for concurrent use.
// Agent may call their methods from multiple goroutines.
type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]any

	Exec(ctx context.Context, args json.RawMessage) (string, error)
}
