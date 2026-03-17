package events //nolint:dupl // false positive

import (
	"encoding/json"
	"fmt"
)

type PacmanStageTrackingEvent struct {
	ID      string                       `json:"id"`
	Headers PacmanEventHeaders           `json:"headers"`
	Body    PacmanStageTrackingEventBody `json:"body"`
}

type PacmanStageTrackingEventBody struct {
	StageNumber string `json:"stageNumber"`
	Action      string `json:"action"`
	Actor       string `json:"actor"`
	Message     string `json:"message"`
	Url         string `json:"url"`
	Severity    string `json:"severity"`
	ErrorFlag   bool   `json:"errorFlag"`
}

func (event *PacmanStageTrackingEvent) Id() string {
	return event.ID
}

func (event *PacmanStageTrackingEvent) String() string {
	return fmt.Sprintf("PacmanStageTrackingEvent:%s", event.Id())
}

func (event *PacmanStageTrackingEvent) GetHeaders() (result PacmanEventHeaders) {
	result = event.Headers

	return
}

func (event *PacmanStageTrackingEvent) FromJson(body []byte) {
	json.Unmarshal(body, &event.Body)

	return
}

func (event *PacmanStageTrackingEvent) GetBody() (body PacmanStageTrackingEventBody) {
	body = event.Body

	return
}

type IPacmanStageTrackingEvent interface {
	IPacmanEvent[PacmanStageTrackingEventBody]
}

type IPacmanStageTrackingEventFabric interface {
	IPacmanMessageFabric[IPacmanStageTrackingEvent]
}

type PacmanStageTrackingEventFabric struct {
	PacmanMessageFabric
}

func (fabric *PacmanStageTrackingEventFabric) Create() (result IPacmanStageTrackingEvent) {
	result = &PacmanStageTrackingEvent{}

	return
}

func (fabric *PacmanStageTrackingEventFabric) FromJson(
	id string,
	headers PacmanEventHeaders,
	body []byte,
) (result IPacmanStageTrackingEvent) {
	event := PacmanStageTrackingEvent{
		ID:      id,
		Headers: headers,
	}
	event.FromJson(body)
	result = &event

	return
}
