package eventConsumer

import (
	"context"
	"pacmanr/events"

	"log"

	"github.com/segmentio/kafka-go"
)

type ConsumerSettings[IPacmanEventType any] struct {
	Config		*ConsumerConfig
	Channel 	chan<- IPacmanEventType
	Fabrik		events.IPacmanMessageFabric[IPacmanEventType]
}

type ConsumerConfig struct {
	BootstrapServers string
	Topic			 string
	GroupId			 string
	StartOffset		 int64  // kafka.LastOffset
}

type IEventConsumer interface {
	Consume(ctx context.Context)
}

func NewConsumer[IPacmanEventType any](settings *ConsumerSettings[IPacmanEventType]) (consumer IEventConsumer) {
	 
	consumer = settings

	return
}

func (settings *ConsumerSettings[IPacmanEventType]) Consume(ctx context.Context) {
	log.Printf("Start consumer. Servers:%s Topic:%s .", settings.Config.BootstrapServers, settings.Config.Topic)

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{settings.Config.BootstrapServers},
		GroupID:   settings.Config.GroupId,
		Topic:     settings.Config.Topic,
		StartOffset: settings.Config.StartOffset,
	})

	defer r.Close()

	for {
		select {
		case <-ctx.Done():
			if err := ctx.Err(); err != nil {
				log.Printf("Consume: got Done: %s\n", err)
			}

			log.Printf("Consume: finished\n")
			return
		default:
			m, err := r.ReadMessage(ctx)
			if err != nil {
				ctx.Done()
				log.Printf("Error:%v",err)
				break
			}
			log.Printf("message at topic/partition/offset %v/%v/%v: %s = %s\n", m.Topic, m.Partition, m.Offset, string(m.Key), string(m.Value))
			settings.Channel <- settings.GetFrom(&m)
			
		}
		
	}
}

func (settings *ConsumerSettings[IPacmanEventType]) GetFrom(message *kafka.Message) (result IPacmanEventType) {

	result = settings.Fabrik.FromJson(
		string(message.Key),
		*settings.MapHeaders(message.Headers),
		message.Value,
	)

	return
}

func (settings *ConsumerSettings[IPacmanEventType]) MapHeaders(headers []kafka.Header) (*events.PacmanEventHeaders) {

	pacmanHeaders := events.PacmanEventHeaders {}
	
	for _, header := range headers {
		switch key := header.Key; key {
		case "p-trace-id":
			pacmanHeaders.TraceID = string(header.Value)
		}
	}
	return &pacmanHeaders
}