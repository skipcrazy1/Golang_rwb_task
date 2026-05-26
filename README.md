# Real-time Search Trends Service

## 📌 Overview

Сервис для обработки потоковых поисковых запросов и формирования **топа популярных запросов за последние 5 минут**.

Используется для виджета "Сейчас ищут" на главной странице маркетплейса.

---

## 🧠 Problem Statement

Сервис решает задачу:
- обработка потока поисковых событий в реальном времени
- агрегация популярности запросов
- выдача Top-N запросов за последние 5 минут
- фильтрация нежелательных запросов (stop words)
- защита от аномальных всплесков (rate aggregation через sliding window)

---

## ⚙️ Architecture

Система построена по схеме:
Search events → API endpoint → Redis (ZSET aggregation) → Top API

### Основные компоненты:

- HTTP API (Go net/http)
- Redis (storage + aggregation)
- Sliding window (5 минут)
- Stop words filter

---

## 📡 Data Flow

### 1. Ingestion layer

В реальной системе входящие события приходят из брокера сообщений:

- Kafka / NATS / RabbitMQ (в задаче допускается выбор)

Формат события:

```json
{
  "query": "golang redis tutorial",
  "timestamp": 1710000000,
  "user_id": "optional"
}
```
В текущей реализации ingestion реализован через HTTP API:
POST /search

### 2. Aggregation layer

Каждое событие:

нормализуется (trim, lower)
проверяется на stop words
записывается в Redis Sorted Set

Используемый key формат:

top_queries:YYYY-MM-DD-HH-MM

Агрегация выполняется через:

ZINCRBY (увеличение score)

### 3. Query layer

API возвращает Top-N запросов за последние 5 минут.

## 🚀 API
➤ Ingest Search Query

POST /search
Request:
{
  "query": "golang redis"
}

Response:
```json
{
  "message": "query получен",
  "status": 200
}
```
➤ Get Top Queries

GET /top
Response:

```json
[
  {
    "query": "golang",
    "score": 15
  },
  {
    "query": "redis",
    "score": 10
  }]
  ```

## ⏱ Sliding Window
Реализация основана на временных бакетах:

каждый бакет = 1 минута
хранится последние 5 минут данных
при запросе агрегируются все бакеты

## 🚫 Stop Words Filter
Исключаются следующие запросы:

test
spam

Логика:

запрос полностью игнорируется
не попадает в агрегацию Redis

## 🧱 Storage Layer
Используется Redis:

• Sorted Sets (ZSET)
• ZINCRBY для увеличения счетчика запросов
• ZREVRANGE для получения топа

## 🛡 Anti-spam & anomaly handling

Базовая защита от накруток:

агрегация по временным окнам (5 минут)
отсутствие хранения raw логов
сглаживание повторяющихся запросов через score aggregation

## 📦 Использованный стек:
• Go (net/http)
• Redis
• Docker

## 🐳 Run
```Bash
docker-compose up --build
```