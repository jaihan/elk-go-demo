.PHONY: up down app test-logs es-count clean

up:
	docker compose up -d

down:
	docker compose down

app:
	cd app && go run main.go

test-logs:
	curl -H "X-Request-ID: demo-register-001" http://localhost:8080/register
	curl -H "X-Request-ID: demo-login-001" http://localhost:8080/login
	curl -H "X-Request-ID: demo-checkout-001" http://localhost:8080/checkout || true

es-count:
	curl "http://localhost:9200/go-backend-logs-*/_count?pretty"

clean:
	rm -f app/logs/app.log
	docker compose down -v
