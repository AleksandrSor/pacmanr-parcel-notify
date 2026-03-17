package events

import (
	"encoding/json"
	"fmt"
	"time"
)

type PacmanStageEvent struct {
	ID      string               `json:"id"`
	Headers PacmanEventHeaders   `json:"headers"`
	Body    PacmanStageEventBody `json:"body"`
}

type PacmanStageEventBody struct {
	Number       string    `json:"number"`
	LastModified time.Time `json:"lastModified"`
	Name         string    `json:"name"`
	Product      string    `json:"product"`
	Blocking     bool      `json:"blocking"`
	Owner        string    `json:"owner"`
}

func (event *PacmanStageEvent) Id() string {
	return event.ID
}

func (event *PacmanStageEvent) String() string {
	return fmt.Sprintf("pacmanStageEvent:%s", event.Id())
}

func (event *PacmanStageEvent) GetHeaders() (result PacmanEventHeaders) {
	result = event.Headers

	return
}

func (event *PacmanStageEvent) FromJson(body []byte) {
	json.Unmarshal(body, &event.Body)

	return
}

func (event *PacmanStageEvent) GetBody() (body PacmanStageEventBody) {
	body = event.Body

	return
}

type IPacmanStageEvent interface {
	IPacmanEvent[PacmanStageEventBody]
}

type IPacmanStageEventFabric interface {
	IPacmanMessageFabric[IPacmanStageEvent]
}

type PacmanStageMessageFabric struct {
	PacmanMessageFabric
}

func (fabric *PacmanStageMessageFabric) Create() (result IPacmanStageEvent) {
	result = &PacmanStageEvent{}

	return
}

func (fabric *PacmanStageMessageFabric) FromJson(
	id string,
	headers PacmanEventHeaders,
	body []byte,
) (result IPacmanStageEvent) {
	event := PacmanStageEvent{
		ID:      id,
		Headers: headers,
	}
	event.FromJson(body)
	result = &event

	return
}
