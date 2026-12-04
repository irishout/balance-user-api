# balance-user-api

Сервис балансов с HTTP и gRPC. Поддерживает начисление, списание, переводы, историю операций и просмотр баланса в RUB, USD или EUR. Денежные операции принимают суммы в копейках. [Тестовое задание Авито](docs/task.md)

Go 1.26.3 · net/http · pgx · PostgreSQL 18 · gRPC · Redis · Docker Compose

## Оглавление

- [Запуск](#запуск)
- [HTTP API](#http-api)
- [Конвертация валют](#конвертация-валют)
- [История операций](#история-операций)
- [gRPC](#grpc)
- [Решения по ТЗ](#решения-по-тз)
- [Тесты](#тесты)

Устройство слоёв, транзакции и генерация Protobuf описаны в [архитектуре](docs/architecture.md).

## Запуск

Для запуска нужен Docker Compose. Выполните команды из корня проекта.

```bash
cp .env.example .env
docker compose up --build
```

По умолчанию HTTP доступен на `localhost:8080`, PostgreSQL — на `localhost:5433`, Redis — на `localhost:6379`. Команда `curl localhost:8080/ping` возвращает `pong`.

При первом запуске с пустым томом Compose применяет обе миграциии. 

Для локального запуска приложения нужен Go 1.26.3 или новее. Создайте `.env` и освободите порт `8080`, если его занимает контейнер `app`.

```bash
docker compose up -d --wait db redis
set -a; source .env; set +a
go run ./cmd/app
```

Запуск с хранилищем в памяти.

```bash
STORAGE=memory TRANSPORT=http go run ./cmd/app
```

При локальном запуске укажите `STORAGE` и `TRANSPORT`. Для `STORAGE=postgres` нужен `DATABASE_URL`. Порт `PORT` по умолчанию равен `8080`. Клиент Redis берёт адрес из `REDIS_ADDR`, по умолчанию `localhost:6379`. [Пример настроек](.env.example)

## HTTP API

| Метод | Путь | Запрос |
|---|---|---|
| POST | `/accrual` | `{"user_id": 1, "amount": 100000}` |
| POST | `/debiting` | `{"user_id": 1, "amount": 30000}` |
| POST | `/transfer` | `{"user_from_id": 1, "user_to_id": 2, "amount": 20000}` |
| GET | `/balance/{user_id}` | Без тела, необязательный параметр `currency` |
| GET | `/operations/{user_id}` | Параметры истории в URL |

Пример для пустой базы. Создаём два счёта, списываем 30 000 копеек с первого и переводим ещё 20 000 копеек со счёта 1 на счёт 2.

```bash
curl -sS localhost:8080/accrual -H 'Content-Type: application/json' \
  -d '{"user_id":1,"amount":100000,"comment":"Пополнение картой"}'
curl -sS localhost:8080/accrual -H 'Content-Type: application/json' \
  -d '{"user_id":2,"amount":20000}'
curl -sS localhost:8080/debiting -H 'Content-Type: application/json' \
  -d '{"user_id":1,"amount":30000,"comment":"Оплата заказа"}'
curl -sS localhost:8080/transfer -H 'Content-Type: application/json' \
  -d '{"user_from_id":1,"user_to_id":2,"amount":20000,"comment":"Возврат долга"}'
curl -sS localhost:8080/balance/1
curl -sS 'http://localhost:8080/operations/2?sort=amount&page_size=5'
```

Начисление и списание возвращают новый остаток в поле `balance`. В этом примере перевод вернёт `{"balance_user_from":50000,"balance_user_to":40000}`, а чтение баланса первого счёта — `{"balance":50000,"currency":"RUB"}`. Ошибки API содержат поле `error`.

## Конвертация валют

Без параметра `currency` сервис возвращает баланс в копейках и код `RUB`. Чтобы увидеть сумму в центах, передайте `USD` или `EUR`.

```bash
curl -sS 'http://localhost:8080/balance/1?currency=USD'
```

При курсе `0,015` USD за рубль баланс `50 000` копеек отобразится как `{"balance":750,"currency":"USD"}`. Фактическая сумма зависит от курса Frankfurter. Сервис округляет результат до ближайшего цента, половину вверх, и кеширует курсы в Redis на 30 секунд. Пересчёт выполняется только при чтении, в базе остаются копейки.

Неподдерживаемая валюта возвращает HTTP `400` или gRPC `InvalidArgument`.

## История операций

Начисление, списание и перевод принимают необязательный `comment`. История доступна через HTTP и gRPC с хранилищем PostgreSQL. Перевод виден обоим участникам.

По умолчанию `page=1`, `page_size=20` и `sort=date`. `sort=date` показывает свежие операции первыми, `sort=amount` — операции с большей суммой первыми. HTTP возвращает массив в поле `operations`.

## gRPC

Для запуска gRPC на порту `8080` выполните команду.

```bash
TRANSPORT=grpc docker compose up --build
```

Сервис `balance.v1.BalanceService` предоставляет `GetBalance`, `Deposit`, `Withdraw`, `Transfer` и `Operations`. Для вызовов через `grpcurl` используйте `-plaintext` и локальный [balance.proto](api/balance/v1/balance.proto).

```bash
grpcurl -plaintext -import-path . -proto api/balance/v1/balance.proto \
  -d '{"user_id":3,"amount":1500,"comment":"Пополнение картой"}' \
  localhost:8080 balance.v1.BalanceService/Deposit

grpcurl -plaintext -import-path . -proto api/balance/v1/balance.proto \
  -d '{"user_id":3,"currency":"USD"}' \
  localhost:8080 balance.v1.BalanceService/GetBalance

grpcurl -plaintext -import-path . -proto api/balance/v1/balance.proto \
  -d '{"user_id":3,"page_size":5,"sort":"amount"}' \
  localhost:8080 balance.v1.BalanceService/Operations
```

`grpcurl` выводит значения `int64` строками. При курсе `0,015` USD за рубль `GetBalance` для нового счёта из примера вернёт `{"balance":"23","currency":"USD"}`.


## Тесты

Проверка сборки и запуск тестов.

```bash
go build ./...
go vet ./...
go test -race -count=1 -timeout=30s ./...
```

Без `TEST_DATABASE_URL` интеграционные тесты PostgreSQL пропускаются. Для их запуска подготовьте `balance_test` и примените обе миграции. Команды используют настройки из `.env.example`.

```bash
docker compose up -d --wait db
docker compose exec -T db psql -U balance -d balance -c 'CREATE DATABASE balance_test;'
docker compose exec -T db psql -v ON_ERROR_STOP=1 -U balance -d balance_test < migrations/001_init.sql
docker compose exec -T db psql -v ON_ERROR_STOP=1 -U balance -d balance_test < migrations/002_operations.sql
```

Если `balance_test` уже существует, пропустите `CREATE DATABASE`. Загрузите `.env` и запустите тесты повторно.

```bash
set -a; source .env; set +a
go test -race -count=1 -timeout=30s ./...
```

Интеграционные тесты очищают `user_balance` и `operations` в `balance_test` перед каждым сценарием. Запускайте их на этой базе по одному процессу.
