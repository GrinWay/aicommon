package reqprocessor

var requestProcessors []RequestProcessor

func GetRequestProcessors() []RequestProcessor {
	return requestProcessors
}

func Register(processors ...RequestProcessor) {
	requestProcessors = append(requestProcessors, processors...)
}
