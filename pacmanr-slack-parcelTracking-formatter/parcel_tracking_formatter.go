package slackParcelTrackingFormatter

import (
	"fmt"
	"log"
	"pacmanr/events"
	"pacmanr/slackNotify"
	"time"

	"github.com/go-redis/redis"
	"github.com/slack-go/slack"
)

type FormatterFabrik[IPacmanEventType events.IPacmanParcelTrackingEvent] struct {
	MessageHeader string
}

func (config *FormatterFabrik[IPacmanEventType]) String() string {
	return fmt.Sprintf("ParcelTrackingFormatterFabrik: Header:%s", config.MessageHeader)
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

type Formatter[IPacmanEventType events.IPacmanParcelTrackingEvent] struct {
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

func (config *Formatter[IPacmanEventType]) formatMessage(m events.IPacmanParcelTrackingEvent) (options []slack.MsgOption) {

	body := m.GetBody()

	publisher := config.getUserByEmail(body.Publisher)
	author := config.getUserByEmail(body.Author)

	attach := slack.Attachment{
		Color: attachColor(body.Severity),
		Text: fmt.Sprintf(
			"Message: %s\nUrl: %s\nPublisher: %s\nAuthor: %s\nComitter: %s\n\nProduct: %s\nType: %s",
			body.Message,
			body.Url,
			publisher,
			author,
			body.Commiter,
			body.Product,
			body.Type,
		),
	}

	slackMessage := [...]slack.MsgOption{
		slack.MsgOptionText(
			fmt.Sprintf(
				"Component: %s\nVersion: %s",
				body.Component,
				body.Version,
			),
			false,
		),
		slack.MsgOptionAttachments(attach),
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
	mkey := fmt.Sprintf("%v:%v", m.Id(), mbody.StageNumber)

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
		log.Printf("Formatter: found key: %v\n", thread)
	}

	return slack.MsgOptionTS(thread)
}

func threadFormat(m events.IPacmanParcelTrackingEvent) (options []slack.MsgOption) {

	body := m.GetBody()

	slackMessage := [...]slack.MsgOption{
		slack.MsgOptionText(
			fmt.Sprintf("<https://pacman.dev.dating/patch/?id=%s|%s>\n%s", m.Id(), m.Id(), body.StageNumber),
			false,
		),
	}

	options = slackMessage[:]
	return
}
