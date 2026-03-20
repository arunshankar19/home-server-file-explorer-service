migrate-up:
	@docker compose run --rm migrate up

migrate-down:
	@docker compose run --rm migrate down $(COUNT)

migrate-create:
	@docker compose run --rm migrate create -ext sql -dir /migrations -seq=false $(NAME)

run.app:
	@docker compose up -d file-explorer-app --build

app-log:
	@docker compose logs --follow --tail 100 file-explorer-app
