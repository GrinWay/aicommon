package aicommon

import (
	"net/http"
	"sync"
)

// Agent is an LLM agent instance. It must not be copied after first use.
//
// Its tools and request processors belong to this Agent instance; separate
// agents do not share registrations. An Agent can be used by multiple
// goroutines after its configuration fields have been initialized. Do not
// mutate the exported configuration fields while Run is executing.
type Agent struct {
	_ noCopy

	URL         string
	Model       string
	Client      *http.Client
	Iterations  int
	Temperature float32
	ToolChoice  string

	mu                sync.RWMutex
	tools             map[string]Tool
	requestProcessors []RequestProcessor
}
