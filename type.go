package aicommon

import "net/http"

type Agent struct {
	URL         string
	Model       string
	Client      *http.Client
	Iterations  int
	Temperature float32
	ToolChoice  string
	Stream      bool
}
