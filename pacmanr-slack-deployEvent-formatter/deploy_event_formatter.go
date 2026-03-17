package slackDeployEventFormatter

import (
	"fmt"
	"log"
	"pacmanr/events"
	"pacmanr/slackNotify"
	"time"

	"github.com/go-redis/redis"
	"github.com/jedib0t/go-pretty/table"
	"github.com/slack-go/slack"
)

type FormatterFabrik[IPacmanEventType events.IPacmanDeployEvent] struct {
	MessageHeader string
}

func (config *FormatterFabrik[IPacmanEventType]) String() string {
	return fmt.Sprintf("DeployFormatterFabrik: Header:%s", config.MessageHeader)
}

func (config *FormatterFabrik[IPacmanEventType]) NewFormatter(
	slack *slack.Client,
	channel string,
	redis *redis.Client,
	redisKeyTTL time.Duration,
) (formatter slackNotify.ISlackFormatter[IPacmanEventType]) {
	formatter = &Formatter[IPacmanEventType]{
		Slack:         slack,
		Redis:         redis,
		redisKeyTTL:   redisKeyTTL,
		Channel:       channel,
		MessageHeader: config.MessageHeader,
	}
	return
}

type Formatter[IPacmanEventType events.IPacmanDeployEvent] struct {
	Slack         *slack.Client
	Channel       string
	Redis         *redis.Client
	redisKeyTTL   time.Duration
	MessageHeader string
}

func (config *Formatter[IPacmanEventType]) Send(m IPacmanEventType) {
	log.Printf("Formatter: message: %v\n", m)

	msgOptions := append(
		config.formatMessage(m),
		config.returnThread(m),
	)

	_, _, err := config.Slack.PostMessage(
		config.Channel,
		msgOptions...,
	)
	if err != nil {
		log.Printf("Formatter: error: %v\n", err)
	}

	return
}

func (config *Formatter[IPacmanEventType]) getUserByEmail(userEmail string) (user string) {
	if userEmail == "" {
		return ""
	}

	slackUser, err := config.Slack.GetUserByEmail(userEmail)

	if err == nil {
		user = fmt.Sprintf("<@%s>", slackUser.ID)
	} else {
		log.Printf("Fromatter: %s . getUserByEmail: %s", config.MessageHeader, err.Error())
		user = userEmail
	}
	return
}

func (config *Formatter[IPacmanEventType]) formatMessage(m events.IPacmanDeployEvent) (options []slack.MsgOption) {

	body := m.GetBody()

	publisher := config.getUserByEmail(body.DeployStatus.Publisher)
	author := config.getUserByEmail(body.Parcel.Owner)

	parcelTable := table.NewWriter()
	parcelTable.AppendRows([]table.Row{
		{"Publisher", publisher},
		{"Author", author},
	})

	parcelTableRendered := parcelTable.RenderMarkdown()
	log.Print(parcelTableRendered)

	compTable := table.NewWriter()

	compTable.AppendHeader(table.Row{"Component", "Version", "OldVersion", "Type"})

	var rows []table.Row
	for _, component := range body.Components {
		rows = append(rows, table.Row{component.Name, component.Version, component.OldVersion, component.Type})
	}
	compTable.AppendRows(rows)

	compTableRendered := compTable.RenderMarkdown()
	log.Print(compTableRendered)

	messageText := ""

	if body.DeployStatus.Rollback {
		messageText = fmt.Sprintf("%s\n\n%s", parcelTableRendered, "Rollback!")
	} else {
		messageText = fmt.Sprintf("%s\n\n%s", parcelTableRendered, compTableRendered)
	}

	slackMessage := [...]slack.MsgOption{
		slack.MsgOptionText(
			messageText,
			false,
		),
	}

	options = slackMessage[:]
	return
}

func attachColor(severity string) (color string) {
	colorMap := map[string]string{
		"INFO":    "#2377fc",
		"SUCCESS": "#4af030",
		"WARN":    "#fcee23",
		"ERROR":   "#d91a1a",
	}

	color = colorMap[severity]
	if color == "" {
		color = colorMap["INFO"]
	}
	return
}

func (config *Formatter[IPacmanEventType]) returnThread(m IPacmanEventType) slack.MsgOption {
	thread := ""

	mbody := m.GetBody()
	mkey := fmt.Sprintf("%v:%v", mbody.Parcel.Id, mbody.Stage.Number)

	existTS := config.Redis.Get(mkey)

	if existTS.Err() != nil {
		_, ts, err := config.Slack.PostMessage(
			config.Channel,
			threadFormat(
				m,
			)...,
		)
		if err != nil {
			log.Printf("Formatter: error: %v\n", err)
		} else {
			config.Redis.Set(mkey, ts, config.redisKeyTTL)
			thread = ts
		}
	} else {
		thread = existTS.Val()
	}

	return slack.MsgOptionTS(thread)
}

func threadFormat(m events.IPacmanDeployEvent) (options []slack.MsgOption) {

	body := m.GetBody()

	slackMessage := [...]slack.MsgOption{
		slack.MsgOptionText(
			fmt.Sprintf("<https://pacman.dev.dating/patch/?id=%s|%s> | %s\n%s", body.Parcel.Id, body.Parcel.Id, body.Parcel.Name, body.Stage.Number),
			false,
		),
	}

	options = slackMessage[:]
	return
}
