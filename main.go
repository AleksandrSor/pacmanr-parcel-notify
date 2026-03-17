package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"pacmanr/eventConsumer"
	"pacmanr/events"
	"pacmanr/slackDeployEventFormatter"
	"pacmanr/slackNotify"
	"pacmanr/slackParcelTrackingFormatter"
	"sync"
	"syscall"
)

func main() {
	log.Printf("Program started")

	ctx, cancelCtx := context.WithCancel(context.Background())

	var wg sync.WaitGroup

	config := LoadConfig()

	deployChannel := make(chan events.IPacmanDeployEvent, 10)

	parcelTrackingChannel := make(chan events.IPacmanParcelTrackingEvent, 10)

	// DeployEventNotifier
	go func() {
		wg.Add(1)
		defer wg.Done()

		parcelTrackingNotifier := slackNotify.NewNotifier[events.IPacmanDeployEvent](
			&slackNotify.NotifyConfig[events.IPacmanDeployEvent]{
				Slack:   config.SlackSettings,
				Redis:   config.RedisSettings,
				Channel: deployChannel,
				FormatterFabrik: &slackDeployEventFormatter.FormatterFabrik[events.IPacmanDeployEvent]{
					MessageHeader: "Deploy Events",
				},
			},
		)

		parcelTrackingNotifier.Notify(ctx)
	}()

	// ParcelTrackingNotifier
	go func() {
		wg.Add(1)
		defer wg.Done()

		parcelTrackingNotifier := slackNotify.NewNotifier[events.IPacmanParcelTrackingEvent](
			&slackNotify.NotifyConfig[events.IPacmanParcelTrackingEvent]{
				Slack:   config.SlackSettings,
				Redis:   config.RedisSettings,
				Channel: parcelTrackingChannel,
				FormatterFabrik: &slackParcelTrackingFormatter.FormatterFabrik[events.IPacmanParcelTrackingEvent]{
					MessageHeader: "Parcel tracking",
				},
			},
		)

		parcelTrackingNotifier.Notify(ctx)
	}()

	// parcelTrackingConsumer
	go func() {
		wg.Add(1)
		defer wg.Done()

		parcelTrackingConsumer := eventConsumer.NewConsumer[events.IPacmanParcelTrackingEvent](
			&eventConsumer.ConsumerSettings[events.IPacmanParcelTrackingEvent]{
				Config:  &config.ParcelTrackingEventConsumerSettings,
				Channel: parcelTrackingChannel,
				Fabrik:  &events.PacmanParcelTrackingEventFabric{},
			},
		)

		parcelTrackingConsumer.Consume(ctx)
	}()

	// deployConsumer
	go func() {
		wg.Add(1)
		defer wg.Done()

		deployEventConsumer := eventConsumer.NewConsumer[events.IPacmanDeployEvent](
			&eventConsumer.ConsumerSettings[events.IPacmanDeployEvent]{
				Config:  &config.DeployEventConsumerSettings,
				Channel: deployChannel,
				Fabrik:  &events.PacmanDeployEventFabric{},
			},
		)

		deployEventConsumer.Consume(ctx)
	}()

	signalAwait(ctx, cancelCtx)

	wg.Wait()
}

func signalAwait(ctx context.Context, cancelCtx context.CancelFunc) {
	sigs := make(chan os.Signal, 1)

	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-ctx.Done():
			if err := ctx.Err(); err != nil {
				log.Printf("signalAwait: got Done: %s\n", err)
			}
			log.Print("signalAwait: finished\n") //nolint:wsl // have no idea what linter want

			return
		case sig := <-sigs:
			log.Printf("signalAwait: got SIGnal: %v", sig)
			cancelCtx()
		}
	}
}
