package slackNotify

import (
	"context"
	"log"
	"time"

	"github.com/go-redis/redis"
	"github.com/slack-go/slack"
)

//"pacmanr/events"

type SlackConfig struct {
	AuthToken 			string
	ChannelID			string
	AppToken		 	string
}

type RedisConfig struct {
	Host 			string
	Pass			string
	DB			 	int
	TTL				time.Duration
}

type NotifyConfig[IPacmanEventType any] struct {
	Slack			SlackConfig
	Redis			RedisConfig
	Channel 		<-chan IPacmanEventType
	FormatterFabrik ISlackFormatterFabrik[IPacmanEventType]
}

type ISlackNotifier interface {
	Notify(ctx context.Context)
}

type ISlackFormatterFabrik[IPacmanEventType any] interface {
	String() 																							string
	NewFormatter(slack *slack.Client, channel string, redis *redis.Client, redisKeyTTL time.Duration) 	ISlackFormatter[IPacmanEventType]
}

type ISlackFormatter[IPacmanEventType any] interface {
	Send(m IPacmanEventType)
}

func NewNotifier[IPacmanEventType any](config *NotifyConfig[IPacmanEventType]) (notifier ISlackNotifier) {
	 
	notifier = config

	return
}

func (config *NotifyConfig[IPacmanEventType]) Notify(ctx context.Context){
	log.Printf("Start notifier. Fabrik: %v", config.FormatterFabrik)

	slackClient := slack.New(config.Slack.AuthToken, slack.OptionDebug(false), slack.OptionAppLevelToken(config.Slack.AppToken))

	redisClient := redis.NewClient(&redis.Options{
        Addr:     config.Redis.Host, 
        Password: config.Redis.Pass, 
        DB:       config.Redis.DB,   
    })

	defer redisClient.Close()

	formatter := config.FormatterFabrik.NewFormatter(slackClient, config.Slack.ChannelID, redisClient, config.Redis.TTL)

	for {
		select {
		case <-ctx.Done():
			if err := ctx.Err(); err != nil {
				log.Printf("Notify: got Done: %s\n", err)
			}

			log.Printf("Notify: finished by context\n")
			return
		case message, ok := <- config.Channel:
			if !ok {
				log.Printf("Notify: finished by channel closed\n")
				return
			}
			log.Printf("Notify: message: %v\n", message)
			formatter.Send(message)
		}
	}
}
