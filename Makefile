PROJECT_ROOT := $(shell pwd)

# STRIPE_* keys live in .env (see .env.example). They are exported instead of being
# written into recipes, because make prints recipes.
-include .env
export STRIPE_SECRET_KEY STRIPE_WEBHOOK_SECRET

DB_URL ?= postgres://bbs_root:bbs_root_password@localhost:5432/bbs_main_db?sslmode=disable
CATALOG_DB_URL ?= postgres://user_catalog:catalog-user-password@localhost:5432/bbs_main_db?sslmode=disable
ORDER_DB_URL ?= postgres://user_orders:orders-user-password@localhost:5432/bbs_main_db?sslmode=disable
PRODUCTS_API_URL ?= http://localhost:8081/api/v1
STOREFRONT_URL ?= http://localhost:8080
ORDERS_API_URL ?= http://localhost:8082/api/v1
REDIS_URL ?= redis://localhost:6379/0
RABBITMQ_URL ?= amqp://guest:guest@localhost:5672/
VERSION ?= dev

migrate_create:
	@test -n "$(NAME)" || (echo "Usage: make migrate_create NAME=<name>"; exit 1)
	migrate create \
		-ext sql \
		-dir $(PROJECT_ROOT)/resources/migrations \
		-format "20060102150405" \
		"$(NAME)"

migrate_up:
	migrate \
		-path $(PROJECT_ROOT)/resources/migrations \
		-database "$(DB_URL)" \
		-verbose up

infra_start:
	docker compose \
		-f docker/docker-compose.base.yaml \
		-f docker/docker-compose.observability.yaml \
		-f docker/docker-compose.services.yaml \
		up -d --build

infra_clear:
	docker compose \
		-f docker/docker-compose.base.yaml \
		-f docker/docker-compose.observability.yaml \
		-f docker/docker-compose.services.yaml \
		down -v

infra_stop:
	docker compose \
		-f docker/docker-compose.base.yaml \
		-f docker/docker-compose.observability.yaml \
		-f docker/docker-compose.services.yaml \
		stop

# ---------- go ----------

test:
	go test ./...

lint:
	go vet ./...

templ_generate:
	go tool templ generate -path $(PROJECT_ROOT)/applications/storefront

# ---------- catalog ----------

catalog_run:
	DATABASE_URL="$(CATALOG_DB_URL)" \
	HTTP_ADDR=:8081 \
	ADMIN_ADDR=:9091 \
	go run ./applications/catalog/app serve

catalog_test:
	go test ./applications/catalog/...

CATALOG_DOCS_PORT ?= 8090
catalog_docs:
	@echo "Catalog API docs: http://localhost:$(CATALOG_DOCS_PORT)"
	python3 -m http.server $(CATALOG_DOCS_PORT) --bind 127.0.0.1 \
		--directory $(PROJECT_ROOT)/applications/catalog/docs

catalog_image:
	docker build \
		-f applications/catalog/Dockerfile \
		--build-arg VERSION=$(VERSION) \
		-t shanart/catalog:$(VERSION) \
		.

# ---------- order ----------

order_run:
	DATABASE_URL="$(ORDER_DB_URL)" \
	CATALOG_API_URL="$(PRODUCTS_API_URL)" \
	STOREFRONT_URL="$(STOREFRONT_URL)" \
	RABBITMQ_URL="$(RABBITMQ_URL)" \
	HTTP_ADDR=:8082 \
	ADMIN_ADDR=:9093 \
	go run ./applications/order/app serve

stripe_listen:
	stripe listen \
		--events checkout.session.completed,checkout.session.expired \
		--forward-to $(ORDERS_API_URL)/payments/stripe/webhook

order_test:
	go test ./applications/order/...

ORDER_DOCS_PORT ?= 8091
order_docs:
	@echo "Order API docs: http://localhost:$(ORDER_DOCS_PORT)"
	python3 -m http.server $(ORDER_DOCS_PORT) --bind 127.0.0.1 \
		--directory $(PROJECT_ROOT)/applications/order/docs

order_image:
	docker build \
		-f applications/order/Dockerfile \
		--build-arg VERSION=$(VERSION) \
		-t shanart/order:$(VERSION) \
		.

# ---------- storefront ----------
#http://localhost:8081/api/v1
storefront_run:
	PRODUCTS_API_URL="$(PRODUCTS_API_URL)" \
	ORDERS_API_URL="$(ORDERS_API_URL)" \
	REDIS_URL="$(REDIS_URL)" \
	ADMIN_ADDR=:9092\
		go run ./applications/storefront/app serve

storefront_test:
	go test ./applications/storefront/...

storefront_image:
	docker build \
		-f applications/storefront/Dockerfile \
		--build-arg VERSION=$(VERSION) \
		-t shanart/storefront:$(VERSION) \
		.

# ---------- k8s ----------

K8S_NS ?= buybikeshop

k8s_apply:
	kubectl -n $(K8S_NS) delete job catalog-migrate --ignore-not-found
	kubectl kustomize --load-restrictor LoadRestrictionsNone k8s | kubectl apply -f -

k8s_delete:
	kubectl kustomize --load-restrictor LoadRestrictionsNone k8s | kubectl delete --ignore-not-found -f -

k8s_storefront:
	kubectl -n $(K8S_NS) port-forward svc/storefront 8080:8080

.PHONY: migrate_create migrate_up infra_start infra_clear infra_stop \
	test lint templ_generate \
	catalog_run catalog_test catalog_docs catalog_image \
	order_run stripe_listen order_test order_docs order_image \
	storefront_run storefront_test storefront_image \
	k8s_apply k8s_delete k8s_storefront
