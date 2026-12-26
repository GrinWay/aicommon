package reqprocessor

import "net/http"

type RequestProcessor interface {
	ProcessRequest(req *http.Request)
}
