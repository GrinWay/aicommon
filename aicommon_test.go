package aicommon

import (
	"errors"
	"testing"
)

func TestAgentRegistriesAreIsolated(t *testing.T) {
	t.Parallel()

	first := &Agent{}
	second := &Agent{}

	if err := first.RegisterTools(registryTestTool{name: "first-tool"}); err != nil {
		t.Fatalf("register first tool: %v", err)
	}
	if err := first.RegisterRequestProcessors(registryTestProcessor("first")); err != nil {
		t.Fatalf("register first request processor: %v", err)
	}

	if _, ok := first.toolByName("first-tool"); !ok {
		t.Fatal("first agent should have its registered tool")
	}
	if _, ok := second.toolByName("first-tool"); ok {
		t.Fatal("second agent must not inherit the first agent's tool")
	}

	if got := len(first.requestProcessorsSnapshot()); got != 1 {
		t.Fatalf("first agent has %d processors, want 1", got)
	}
	if got := len(second.requestProcessorsSnapshot()); got != 0 {
		t.Fatalf("second agent has %d processors, want 0", got)
	}
}

func TestRegisterToolsIsAtomicOnDuplicate(t *testing.T) {
	t.Parallel()

	agent := &Agent{}
	if err := agent.RegisterTools(registryTestTool{name: "existing"}); err != nil {
		t.Fatalf("register existing tool: %v", err)
	}

	err := agent.RegisterTools(
		registryTestTool{name: "new"},
		registryTestTool{name: "existing"},
	)
	if !errors.Is(err, ToolAlreadyRegisteredErr) {
		t.Fatalf("RegisterTools() error = %v, want ErrToolAlreadyRegistered", err)
	}

	if _, ok := agent.toolByName("new"); ok {
		t.Fatal("registration must be atomic; 'new' must not have been added")
	}
}

func TestNilToolErr(t *testing.T) {
	t.Parallel()

	agent := &Agent{}

	err := agent.RegisterTools(
		(*registryTestTool)(nil),
	)
	if !errors.Is(err, NilToolErr) {
		t.Fatalf("expected %q error, got no error", NilToolErr)
	}
}

func TestRegisterToolsRejectsEmptyName(t *testing.T) {
	t.Parallel()

	agent := &Agent{}
	err := agent.RegisterTools(registryTestTool{name: "  "})
	if !errors.Is(err, EmptyToolNameErr) {
		t.Fatalf("RegisterTools() error = %v, want ErrEmptyToolName", err)
	}
}

func TestToolDefinitionsAreSorted(t *testing.T) {
	t.Parallel()

	agent := &Agent{}
	if err := agent.RegisterTools(
		registryTestTool{name: "z-tool"},
		registryTestTool{name: "a-tool"},
	); err != nil {
		t.Fatalf("register tools: %v", err)
	}

	definitions := agent.toolDefinitions()
	if 2 != len(definitions) {
		t.Fatalf("got %d definitions, want 2", len(definitions))
	}

	firstFunction := definitions[0]["function"].(map[string]any)
	secondFunction := definitions[1]["function"].(map[string]any)
	if firstFunction["name"] != "a-tool" || secondFunction["name"] != "z-tool" {
		t.Fatalf("tool definitions are not sorted: %v, %v", firstFunction["name"], secondFunction["name"])
	}
}
