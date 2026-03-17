package main

import (
	"fmt"
	"log"
	"os"
	"pacmanr/eventConsumer"
	"pacmanr/slackNotify"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Env                                 string
	DeployEventConsumerSettings         eventConsumer.ConsumerConfig
	ParcelTrackingEventConsumerSettings eventConsumer.ConsumerConfig
	SlackSettings                       slackNotify.SlackConfig
	RedisSettings                       slackNotify.RedisConfig
}

func LoadConfig() (config Config) {
	config.Env = os.Getenv("PACMAN_ENVIRONMENT")

	envFile := fmt.Sprintf("settings/.env%s", config.Env)
	log.Printf("Loading config: %s", envFile)

	godotenv.Load(envFile)

	config.SlackSettings = slackNotify.SlackConfig{
		AppToken:  os.Getenv("SLACK_APP_TOKEN"),
		AuthToken: os.Getenv("SLACK_AUTH_TOKEN"),
		ChannelID: os.Getenv("SLACK_CHANNEL_ID"),
	}

	redisDb, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	redisTTL, _ := time.ParseDuration(os.Getenv("REDIS_TTL"))

	config.RedisSettings = slackNotify.RedisConfig{
		Host: os.Getenv("REDIS_HOST"),
		Pass: os.Getenv("REDIS_PASS"),
		DB:   redisDb,
		TTL:  redisTTL,
	}

	deployStartOffset, _ := strconv.ParseInt(os.Getenv("DEPLOY_EVENT_STARTOFFSET"), 10, 64)
	config.DeployEventConsumerSettings = eventConsumer.ConsumerConfig{
		BootstrapServers: os.Getenv("DEPLOY_EVENT_SERVERS"),
		Topic:            os.Getenv("DEPLOY_EVENT_TOPIC"),
		GroupId:          os.Getenv("DEPLOY_EVENT_GROUPID"),
		StartOffset:      deployStartOffset,
	}

	trackingStartOffset, _ := strconv.ParseInt(os.Getenv("PARCEL_TRACKING_EVENT_STARTOFFSET"), 10, 64)
	config.ParcelTrackingEventConsumerSettings = eventConsumer.ConsumerConfig{
		BootstrapServers: os.Getenv("PARCEL_TRACKING_EVENT_SERVERS"),
		Topic:            os.Getenv("PARCEL_TRACKING_EVENT_TOPIC"),
		GroupId:          os.Getenv("PARCEL_TRACKING_EVENT_GROUPID"),
		StartOffset:      trackingStartOffset,
	}

	return //nolint:nakedret
}
