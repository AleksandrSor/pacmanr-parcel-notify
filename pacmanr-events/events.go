package events

type PacmanEvent struct {
	ID      string             `json:"id"`
	Headers PacmanEventHeaders `json:"headers"`
	Body    PacmanEventBody    `json:"body"`
}

type PacmanEventHeaders struct {
	TraceID string `json:"traceId"`
}

type PacmanEventBody struct{}

type IPacmanEvent[T any] interface {
	Id() string
	String() string
	GetHeaders() PacmanEventHeaders
	FromJson(body []byte)
	GetBody() T
}

type PacmanMessageFabric struct{}

type IPacmanMessageFabric[IPacmanEventType any] interface {
	Create() IPacmanEventType
	FromJson(id string, headers PacmanEventHeaders, body []byte) IPacmanEventType
}
