# Парсер товаров и цен (Go, kuper.ru)

Проект реализует headless-парсер на Go для сбора товаров и цен по категориям через API-подход.

## Возможности

- Язык: `Golang`.
- Сайт: `https://kuper.ru/`.
- Обязательный `proxy` в live-режиме (без него запуск завершается ошибкой).
- Выбор магазина/адреса: `merchant_store_id` и проверка адреса через API (`expected-store-address`).
- Сбор по категориям (`category-ids` / `category-names`).
- Выгрузка в `CSV` и `JSON` (наименование, цена, ссылка).
- Работа с JSON API, retry/backoff и устойчивый разбор ответов.

## Запуск demo

```powershell
go run ./cmd/kuper `
  -mode demo `
  -category-names "Молочная продукция,Хлебобулочные изделия" `
  -per-category-limit 3
```

Результат: `output/products.csv`, `output/products.json`.

## Запуск live

```powershell
go run ./cmd/kuper `
  -mode live `
  -proxy-url "http://user:pass@proxy-host:proxy-port" `
  -base-url "https://api.kuper.ru" `
  -auth-path "/api/v1/auth/token" `
  -retail-chain-slug "your-chain" `
  -merchant-store-id "4896" `
  -expected-store-address "Москва, Тверская" `
  -client-id "YOUR_CLIENT_ID" `
  -client-secret "YOUR_CLIENT_SECRET" `
  -category-names "Молочная продукция,Хлебобулочные изделия" `
  -per-category-limit 20
```

Шаблоны URL при необходимости: `-categories-url-template`, `-products-url-template`, `-stores-path-template`.

## Тесты

Тесты лежат только в `tests/` (пакеты `config_test`, `writer_test`, `kuper_test`).

```powershell
go test ./...
go test ./tests/...
go test ./... -v
go test ./... -coverprofile coverage.out
go tool cover -func coverage.out
```

Покрытие: валидация и `SplitCSV`, запись CSV/JSON, парсинг ответов API, выбор категорий, HTTP-клиент (`httptest`).
