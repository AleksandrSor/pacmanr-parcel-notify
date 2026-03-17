package events //nolint:dupl // false positive

import (
	"encoding/json"
	"fmt"
	"time"
)

type PacmanDeployEvent struct {
	ID      string                `json:"id"`
	Headers PacmanEventHeaders    `json:"headers"`
	Body    PacmanDeployEventBody `json:"body"`
}

type PacmanDeployEventBody struct {
	Stage        PacmanDeployEventStage       `json:"stage"`
	Parcel       PacmanDeployEventParcel      `json:"parcel"`
	DeployStatus PacmanDeployEventStatus      `json:"deployStatus"`
	Components   []PacmanDeployEventComponent `json:"components"`
}

type PacmanDeployEventStatus struct {
	Publisher      string    `json:"publisher"`
	PublisherEmail string    `json:"publisherEmail"`
	Deployed       time.Time `json:"deployed"`
	Rollback       bool      `json:"rollback"`
	SkipDeploy     bool      `json:"skipDeploy"`
	DeployId       string    `json:"deployId"`
}

type PacmanDeployEventComponent struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	OldVersion string `json:"oldVersion"`
	Master     bool   `json:"master"`
	Downgrade  bool   `json:"downgrade"`
	Type       string `json:"type"`
	Revision   string `json:"revision"`
	Repository string `json:"repository"`
}

type PacmanDeployEventStage struct {
	Number    string `json:"number"`
	Name      string `json:"name"`
	Product   string `json:"product"`
	Protected bool   `json:"protected"`
	Blocking  bool   `json:"blocking"`
}

type PacmanDeployEventParcel struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	Jira       string `json:"jira"`
	Product    string `json:"product"`
	Owner      string `json:"owner"`
	OwnerEmail string `json:"ownerEmail"`
	Approved   bool   `json:"approved"`
	Passport   string `json:"passport"`
	Blocked    bool   `json:"blocked"`
}

func (event *PacmanDeployEvent) Id() string {
	return event.ID
}

func (event *PacmanDeployEvent) String() string {
	return fmt.Sprintf("PacmanDeployEvent:%s", event.Id())
}

func (event *PacmanDeployEvent) GetHeaders() (result PacmanEventHeaders) {
	result = event.Headers

	return
}

func (event *PacmanDeployEvent) FromJson(body []byte) {
	json.Unmarshal(body, &event.Body)

	return
}

func (event *PacmanDeployEvent) GetBody() (body PacmanDeployEventBody) {
	body = event.Body

	return
}

type IPacmanDeployEvent interface {
	IPacmanEvent[PacmanDeployEventBody]
}

type IPacmanDeployEventFabric interface {
	IPacmanMessageFabric[IPacmanDeployEvent]
}

type PacmanDeployEventFabric struct {
	PacmanMessageFabric
}

func (fabric *PacmanDeployEventFabric) Create() (result IPacmanDeployEvent) {
	result = &PacmanDeployEvent{}

	return
}

func (fabric *PacmanDeployEventFabric) FromJson(
	id string,
	headers PacmanEventHeaders,
	body []byte,
) (result IPacmanDeployEvent) {
	event := PacmanDeployEvent{
		ID:      id,
		Headers: headers,
	}
	event.FromJson(body)
	result = &event

	return
}
