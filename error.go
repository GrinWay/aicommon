package aicommon

import "errors"

var userPromptEmptyErr = errors.New("user prompt is empty")
var agentIterationLimitExceeded = errors.New("agent iteration limit exceeded")
var llmErr = errors.New("LLM error")
var emptyLLMResponseErr = errors.New("empty LLM response")
var toolNotFoundErr = errors.New("tool not found")
var toolErr = errors.New("tool error")
