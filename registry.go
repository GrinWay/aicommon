package aicommon

import (
	"fmt"
	"reflect"
	"sort"
)

// RegisterTools registers tools on this Agent only.
//
// Registration is atomic: if any tool is invalid or its name is already
// registered, none of the tools in this call are added.
func (a *Agent) RegisterTools(tools ...Tool) error {
	if a == nil {
		return NilAgentErr
	}

	if len(tools) == 0 {
		return nil
	}

	pending := make(map[string]Tool, len(tools))
	for _, t := range tools {
		if isNil(t) {
			return NilToolErr
		}

		name := t.Name()
		if "" == name {
			return EmptyToolNameErr
		}

		if _, toolAlreadyExists := pending[name]; toolAlreadyExists {
			return fmt.Errorf("%w: %q", ToolAlreadyRegisteredErr, name)
		}
		pending[name] = t
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	for name := range pending {
		if _, toolAlreadyExists := a.tools[name]; toolAlreadyExists {
			return fmt.Errorf("%w: %q", ToolAlreadyRegisteredErr, name)
		}
	}

	if a.tools == nil {
		a.tools = make(map[string]Tool, len(pending))
	}
	for name, t := range pending {
		a.tools[name] = t
	}

	return nil
}

// RegisterRequestProcessors registers request processors on this Agent only.
// Processors are executed in the order in which they are registered.
func (a *Agent) RegisterRequestProcessors(processors ...RequestProcessor) error {
	if a == nil {
		return NilAgentErr
	}

	for _, processor := range processors {
		if isNil(processor) {
			return NilRequestProcessorErr
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.requestProcessors = append(a.requestProcessors, processors...)

	return nil
}

func (a *Agent) toolByName(name string) (Tool, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	current, ok := a.tools[name]
	return current, ok
}

// requestProcessorsSnapshot returns copy of slice with another underlying array
func (a *Agent) requestProcessorsSnapshot() []RequestProcessor {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return append([]RequestProcessor(nil), a.requestProcessors...)
}

func (a *Agent) toolDefinitions() []map[string]any {
	// Copy the registry under the lock, then call user-defined Tool methods
	// without holding the Agent mutex.
	a.mu.RLock()
	registeredTools := make(map[string]Tool, len(a.tools))
	for name, t := range a.tools {
		registeredTools[name] = t
	}
	a.mu.RUnlock()

	// Keep the request payload deterministic, which makes logs and tests easier
	// to compare and avoids relying on Go map iteration order.
	names := make([]string, 0, len(registeredTools))
	for name := range registeredTools {
		names = append(names, name)
	}
	sort.Strings(names)

	definitions := make([]map[string]any, 0, len(names))
	for _, name := range names {
		t := registeredTools[name]
		definitions = append(definitions, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        name,
				"description": t.Description(),
				"parameters":  t.Parameters(),
			},
		})
	}

	return definitions
}

// isNil also detects typed nil pointers stored inside interfaces.
func isNil(v any) bool {
	if nil == v {
		return true
	}

	rV := reflect.ValueOf(v)
	switch rV.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan, reflect.Interface:
		return rV.IsNil()
	default:
		return false
	}
}
