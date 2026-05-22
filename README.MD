## Лабораторная работа №13

- ФИО: Терехов Вадим Денисович

- Группа: 220032-11

- Вариант: 24

- Номер лабораторной: 13

- Сложность: средняя

# Описание компонентов системы

---

# 1. REST API (FastAPI)

## Назначение
Принимает HTTP-запросы от клиентов и передаёт задачи в оркестратор.

## Основные функции
- приём JSON-запросов;
- валидация данных;
- возврат результатов анализа;
- обработка ошибок и таймаутов.

## Технологии
- Python;
- FastAPI;
- asyncio.

---

# 2. Оркестратор (Python)

## Назначение
Центральный компонент управления мультиагентной системой.

## Основные функции
- отправка задач агентам;
- ожидание ответов;
- retry-механизм;
- обработка таймаутов;
- логирование;
- мониторинг.

## Используемые технологии
- asyncio;
- nats-py;
- logging.

---

# 3. Брокер сообщений NATS

## Назначение
Обеспечивает обмен сообщениями между компонентами системы.

## Основные возможности
- publish/subscribe;
- queue groups;
- балансировка нагрузки;
- асинхронная доставка сообщений.

## Используемые очереди

| Очередь | Назначение |
|---|---|
| `realestate.price.request` | задачи анализа |
| `realestate.price.response` | результаты анализа |

---

# 4. Go-агенты анализа недвижимости

## Назначение
Обработка задач анализа стоимости недвижимости.

## Основные функции
- получение задач из NATS;
- вычисление цены за м²;
- классификация объектов;
- отправка результатов.

## Тип агента
**Реактивный агент (Reactive Agent).**

## Бизнес-правила

| Условие | Категория |
|---|---|
| `< 100000 ₽/м²` | `cheap` |
| `100000–250000 ₽/м²` | `medium` |
| `> 250000 ₽/м²` | `expensive` |

---

# 5. Система логирования и мониторинга

## Назначение
Контроль работы компонентов системы.

## Возможности
- INFO/ERROR логи;
- вывод в консоль и файл;
- счётчик обработанных задач.

---

# Взаимодействие компонентов

## Последовательность работы системы

### 1. Клиент отправляет HTTP-запрос

```http
POST /analyze
```

---

### 2. FastAPI создаёт задачу

```json
{
  "city": "Москва",
  "district": "Центральный",
  "price": 12000000,
  "area": 55
}
```

---

### 3. Оркестратор публикует сообщение в NATS

```text
realestate.price.request
```

---

### 4. Один из агентов получает задачу

Через механизм:
- Queue Groups;
- load balancing.

---

### 5. Агент выполняет анализ

Вычисляется:
- цена за м²;
- категория объекта.

---

### 6. Агент отправляет результат

```text
realestate.price.response
```

---

### 7. Оркестратор возвращает ответ клиенту

```json
{
  "status": "success",
  "data": {
    "price_per_m2": 218181.81,
    "category": "medium"
  }
}
```

---

# Масштабирование системы

Система поддерживает:
- запуск нескольких агентов;
- балансировку нагрузки;
- горизонтальное масштабирование;
- отказоустойчивость.

---

# Используемые технологии

| Компонент | Технология |
|---|---|
| REST API | FastAPI |
| Оркестратор | Python asyncio |
| Брокер сообщений | NATS |
| Агенты | Go |
| Логирование | logging / log |
| Контейнеризация | Docker |
| Тестирование | pytest / testing |

---

# Итог

В результате:
- разработана архитектура мультиагентной системы;
- создана диаграмма взаимодействия компонентов;
- описаны роли всех агентов и сервисов;
- задокументирован обмен сообщениями;
- показана масштабируемая архитектура MAS для анализа рынка недвижимости.


# Общая архитектура системы

Система анализа рынка недвижимости состоит из:

- REST API (FastAPI);
- оркестратора;
- брокера сообщений NATS;
- агентов анализа недвижимости;
- клиентов API.

---

# Диаграмма архитектуры (PlantUML)

## `architecture.puml`

```plantuml
@startuml

title Multi-Agent Real Estate Analysis System

actor Client

node "FastAPI REST API" as API
node "Python Orchestrator" as ORCH
queue "NATS Broker" as NATS

node "Price Analysis Agent #1" as AG1
node "Price Analysis Agent #2" as AG2
node "Price Analysis Agent #3" as AG3

database "Logs & Metrics" as LOGS

Client --> API : HTTP POST /analyze

API --> ORCH : task request

ORCH --> NATS : publish task\nrealestate.price.request

NATS --> AG1 : distribute task
NATS --> AG2 : distribute task
NATS --> AG3 : distribute task

AG1 --> NATS : publish result
AG2 --> NATS : publish result
AG3 --> NATS : publish result

NATS --> ORCH : response\nrealestate.price.response

ORCH --> API : analysis result

API --> Client : JSON response

ORCH --> LOGS : logs
AG1 --> LOGS : logs
AG2 --> LOGS : logs
AG3 --> LOGS : logs

@enduml
```

---

# Диаграмма последовательности (PlantUML)

## `sequence.puml`

```plantuml
@startuml

actor Client

participant "FastAPI API" as API
participant "Orchestrator" as ORCH
participant "NATS" as NATS
participant "Go Agent" as AGENT

Client -> API :
POST /analyze

API -> ORCH :
Create task

ORCH -> NATS :
Publish request

NATS -> AGENT :
Deliver task

AGENT -> AGENT :
Analyze property

AGENT -> NATS :
Publish result

NATS -> ORCH :
Response message

ORCH -> API :
Result

API -> Client :
JSON response

@enduml
```

---

# Mermaid-диаграмма

## `architecture.mmd`

```mermaid
graph TD

Client[HTTP Client]

API[FastAPI REST API]

ORCH[Python Orchestrator]

NATS[NATS Broker]

A1[Go Agent 1]
A2[Go Agent 2]
A3[Go Agent 3]

LOGS[(Logs & Metrics)]

Client --> API

API --> ORCH

ORCH --> NATS

NATS --> A1
NATS --> A2
NATS --> A3

A1 --> NATS
A2 --> NATS
A3 --> NATS

NATS --> ORCH

ORCH --> API

API --> Client

ORCH --> LOGS
A1 --> LOGS
A2 --> LOGS
A3 --> LOGS
```