
db-up: ## Se levanta la bd en docker-compose
	docker-compose up -d postgres

db-schema: ## Se aplica el schema.sql al contenedor de postgres
	docker exec -i notas_db psql -U dev -d notas < schema.sql
	@echo "lito: Se aplicó el schema.sql al contenedor de postgres"

db-stop: ## Se detiene el contenedor de postgres
	docker-compose stop postgres
	@echo "lito: Se detuvo el contenedor de postgres"

reset: ## Se resetea la bd (borra y crea la bd)
	docker-compose down -v
	docker-compose up -d postgres
	@echo "lito: Se reseteó la bd"

run: ## Levanta la API (lee .env)
	go run ./cmd/todo-api

tidy: ## Reordena go.mod/go.sum
	go mod tidy