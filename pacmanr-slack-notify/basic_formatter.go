package slackNotify

import (
	"fmt"
	"log"
	"time"

	//"pacmanr/events"

	"github.com/go-redis/redis"
	"github.com/slack-go/slack"
)


type BasicFormatterFabrik[IPacmanEventType any] struct{}

func (config *BasicFormatterFabrik[IPacmanEventType]) String() string {
	return "BasicFormatterFabrik"
}

func (config *BasicFormatterFabrik[IPacmanEventType]) NewFormatter(
	slack *slack.Client,
	channel string,
	redis *redis.Client,
	redisKeyTTL time.Duration,
	) (formatter ISlackFormatter[IPacmanEventType]) {
	formatter = &BasicFormatter[IPacmanEventType]{
		Slack: slack,
		Redis: redis,
		Channel: channel,
		redisKeyTTL: redisKeyTTL,
	}
	return
}

type BasicFormatter[IPacmanEventType any] struct{
	Slack 		*slack.Client
	Channel		string
	Redis 		*redis.Client
	redisKeyTTL time.Duration
}

func (config *BasicFormatter[IPacmanEventType]) Send(m IPacmanEventType) {
	log.Printf("Formatter: message: %v\n", m)
	channel, ts, err := config.Slack.PostMessage(
		config.Channel,
		slack.MsgOptionText(
			fmt.Sprintf("%v",m),
			true,
		),
	)
	if err != nil {
		log.Printf("Formatter: error: %v\n", err)
	}
	log.Printf("Formatter: a: %s b: %s", channel, ts)
	return
}