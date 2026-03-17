module pacmanr-parcel-notify

go 1.21.0

replace pacmanr/eventConsumer => ./pacmanr-event-consumer

replace pacmanr/events => ./pacmanr-events

replace pacmanr/slackNotify => ./pacmanr-slack-notify

replace pacmanr/slackParcelTrackingFormatter => ./pacmanr-slack-parcelTracking-formatter

replace pacmanr/slackDeployEventFormatter => ./pacmanr-slack-deployEvent-formatter

require (
	github.com/joho/godotenv v1.5.1
	pacmanr/eventConsumer v0.0.0
	pacmanr/events v0.0.0
	pacmanr/slackDeployEventFormatter v0.0.0
	pacmanr/slackNotify v0.0.0
	pacmanr/slackParcelTrackingFormatter v0.0.0
)

require (
	github.com/asaskevich/govalidator v0.0.0-20230301143203-a9d515a09cc2 // indirect
	github.com/go-openapi/errors v0.20.3 // indirect
	github.com/go-openapi/strfmt v0.21.7 // indirect
	github.com/go-redis/redis v6.15.9+incompatible // indirect
	github.com/gorilla/websocket v1.5.0 // indirect
	github.com/jedib0t/go-pretty v4.3.0+incompatible // indirect
	github.com/klauspost/compress v1.15.9 // indirect
	github.com/mattn/go-runewidth v0.0.13 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/nxadm/tail v1.4.8 // indirect
	github.com/oklog/ulid v1.3.1 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	github.com/rivo/uniseg v0.2.0 // indirect
	github.com/segmentio/kafka-go v0.4.42 // indirect
	github.com/slack-go/slack v0.12.3 // indirect
	go.mongodb.org/mongo-driver v1.11.3 // indirect
	golang.org/x/sys v0.10.0 // indirect
)
