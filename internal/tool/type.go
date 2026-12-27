package tool

// ToolCall and FunctionCall represent tool-call data returned by the LLM API.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name string `json:"name"`
	Args string `json:"arguments"`
}
