tidy:
	go mod tidy

cd_gateway:
	cd services/api-gateway

cd_ingestion:
	cd services/ingestion

cd_moderation:
	cd services/moderation

cd_transcoding:
	cd services/transcoding

run_gateway:
	cd services/api-gateway && go run ./cmd/server/main.go

run_ingestion:
	cd services/ingestion && go run main.go

run_moderation:
	cd services/moderation && go run main.go

run_transcoding:
	cd services/transcoding && go run main.go

tidy_all:
	cd services/api-gateway && go mod tidy
	cd services/ingestion && go mod tidy
	cd services/moderation && go mod tidy
	cd services/transcoding && go mod tidy