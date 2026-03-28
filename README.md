# Практическое занятие №7
## Написание Dockerfile и сборка контейнера

**ФИО:** Бакланова Е.С.
**Группа:** ЭФМО-01-25

## Цели работы

- Научиться упаковывать сервис в Docker-образ так, чтобы сборка была воспроизводимой, а запуск — одинаковым на любой машине.

## Общая идея контейнеризации

Когда сервис упакован в Docker-образ:

-	вы фиксируете окружение запуска;
-	получаете одинаковое поведение “у всех”;
-	облегчаете деплой (в т.ч. на VPS и в Kubernetes).

Для Go наиболее практично делать multi-stage build:

- “builder” стадия компилирует бинарник;
- “runner” стадия содержит только бинарник и минимальные зависимости.

### Содержание проекта

**Auth service** (порт 8081 +  gRPC порт 50051)

- Управление сессиями пользователей
- Установка и проверка session cookie
- Генерация CSRF-токенов

**Tasks service** (порт 8082)

- Веб-интерфейс профиля пользователя
- Защита форм CSRF-токенами
- Безопасный вывод через шаблоны

### Структура

<img width="236" height="847" alt="image" src="https://github.com/user-attachments/assets/41f8dad0-c636-4a7d-ae54-a72818b56483" />

### Инструкция по запуску

```bash
cd deploy

# Сборка и запуск всех сервисов
docker-compose up -d --build

# Просмотр статуса
docker-compose ps

# Просмотр логов
docker-compose logs -f

# Остановка
docker-compose down
```

## Переменные окружения сервисов

1. Auth сервис

|Переменная |	Описание |	Значение по умолчанию |	В контейнере |
|---|---|---|---|
|AUTH_HTTP_PORT |	HTTP порт для REST API |	8081 |	-e AUTH_HTTP_PORT=8081 |
|AUTH_GRPC_PORT |	gRPC порт для RPC вызовов |	50051	| -e AUTH_GRPC_PORT=50051 |

2. Tasks сервис

|Переменная |	Описание |	Значение по умолчанию |	В контейнере |
|---|---|---|---|
|TASKS_PORT|	HTTP порт сервиса	|8082|	-e TASKS_PORT=8082}
|AUTH_GRPC_ADDR|	Адрес gRPC сервера auth|	localhost:50051|	-e AUTH_GRPC_ADDR=auth:50051|

### Тестирование

<img width="900" height="983" alt="image" src="https://github.com/user-attachments/assets/1600ab06-a807-40ca-8d27-718ada321d12" />

<img width="900" height="117" alt="image" src="https://github.com/user-attachments/assets/41b5dad2-9809-4283-a85a-91c4d1ba3f4f" />

<img width="900" height="93" alt="image" src="https://github.com/user-attachments/assets/8cc233d0-8555-45ca-9fc2-403061d96155" />

<img width="900" height="697" alt="image" src="https://github.com/user-attachments/assets/2b125f8a-2237-4344-bf72-66fce26ae7f0" />

<img width="580" height="955" alt="image" src="https://github.com/user-attachments/assets/e6ab624d-ed06-4936-bab9-704a3265bd93" />




