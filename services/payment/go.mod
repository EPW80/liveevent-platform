module github.com/liveevent-platform/payment

go 1.21

require (
	github.com/google/uuid v1.5.0
	github.com/gorilla/mux v1.8.1
	github.com/liveevent-platform/shared v0.0.0
	go.uber.org/zap v1.26.0
)

require (
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/lib/pq v1.10.9 // indirect
	go.uber.org/multierr v1.11.0 // indirect
)

replace github.com/liveevent-platform/shared => ../../shared
