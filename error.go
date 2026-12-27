package aicommon

import (
	"errors"
)

var (
	UserPromptEmptyErr          = errors.New("user prompt is empty")
	AgentIterationLimitExceeded = errors.New("agent iteration limit exceeded")
	LLMErr                      = errors.New("LLM error")
	EmptyLLMResponseErr         = errors.New("empty LLM response")
	ToolNotFoundErr             = errors.New("tool not found")
	ToolErr                     = errors.New("tool error")
	NilAgentErr                 = errors.New("agent is nil")
	NilToolErr                  = errors.New("tool is nil")
	EmptyToolNameErr            = errors.New("tool name is empty")
	ToolAlreadyRegisteredErr    = errors.New("tool already registered")
	NilRequestProcessorErr      = errors.New("request processor is nil")
	NilCtxErr                   = errors.New("context must not be nil")
	NilHttpClientErr            = errors.New("HTTP client must not be nil")
	MarshalLLMRequestErr        = errors.New("marshal LLM request")
	CreateLLMRequestErr         = errors.New("create LLM request")
	SendLLMRequestErr           = errors.New("send LLM request")
	DecodeLLMResponseErr        = errors.New("decode LLM response")
)
