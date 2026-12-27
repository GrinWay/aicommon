package aicommon

import (
	"net/http"
)

// RequestProcessor can modify an outgoing HTTP request before it is sent.
type RequestProcessor interface {
	ProcessRequest(req *http.Request)
}
