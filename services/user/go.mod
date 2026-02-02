module github.com/liveevent-platform/user

go 1.21

require (
	github.com/google/uuid v1.5.0
	github.com/gorilla/mux v1.8.1
	github.com/liveevent-platform/shared v0.0.0
	github.com/stretchr/testify v1.8.1
	go.uber.org/zap v1.26.0
	golang.org/x/crypto v0.17.0
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/lib/pq v1.10.9 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/liveevent-platform/shared => ../../shared
