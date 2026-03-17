package events //nolint:dupl // false positive

import (
	"encoding/json"
	"fmt"
)

type PacmanParcelTrackingEvent struct {
	ID      string                        `json:"id"`
	Headers PacmanEventHeaders            `json:"headers"`
	Body    PacmanParcelTrackingEventBody `json:"body"`
}

type PacmanParcelTrackingEventBody struct {
	Parcel      string `json:"parcel"`
	StageNumber string `json:"stageNumber"`
	Product     string `json:"product"`
	Component   string `json:"component"`
	Version     string `json:"version"`
	Type        string `json:"type"`
	Commiter    string `json:"comitter"`
	Author      string `json:"author"`
	Publisher   string `json:"publisher"`
	Passport    string `json:"passport"`
	Message     string `json:"message"`
	Url         string `json:"url"`
	Severity    string `json:"severity"`
	ErrorFlag   bool   `json:"errorFlag"`
}

func (event *PacmanParcelTrackingEvent) Id() string {
	return event.ID
}

func (event *PacmanParcelTrackingEvent) String() string {
	return fmt.Sprintf("PacmanParcelTrackingEvent:%s", event.Id())
}

func (event *PacmanParcelTrackingEvent) GetHeaders() (result PacmanEventHeaders) {
	result = event.Headers

	return
}

func (event *PacmanParcelTrackingEvent) FromJson(body []byte) {
	json.Unmarshal(body, &event.Body)

	return
}

func (event *PacmanParcelTrackingEvent) GetBody() (body PacmanParcelTrackingEventBody) {
	body = event.Body

	return
}

type IPacmanParcelTrackingEvent interface {
	IPacmanEvent[PacmanParcelTrackingEventBody]
}

type IPacmanParcelTrackingEventFabric interface {
	IPacmanMessageFabric[IPacmanParcelTrackingEvent]
}

type PacmanParcelTrackingEventFabric struct {
	PacmanMessageFabric
}

func (fabric *PacmanParcelTrackingEventFabric) Create() (result IPacmanParcelTrackingEvent) {
	result = &PacmanParcelTrackingEvent{}

	return
}

func (fabric *PacmanParcelTrackingEventFabric) FromJson(
	id string,
	headers PacmanEventHeaders,
	body []byte,
) (result IPacmanParcelTrackingEvent) {
	event := PacmanParcelTrackingEvent{
		ID:      id,
		Headers: headers,
	}
	event.FromJson(body)
	result = &event

	return
}
