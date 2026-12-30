# go-musthave-diploma-tpl

Шаблон репозитория для индивидуального дипломного проекта курса «Go-разработчик»

# Запуск

## Через Docker

```
docker compose up --build
```

Поднимает Postgres, accrual (`localhost:8081`) и gophermart (`localhost:8080`). Остановить: `docker compose down`.

## Локально

Нужен запущенный Postgres. Миграции применяются при старте.

```
# accrual: выберите бинарник под свою ОС в cmd/accrual
./cmd/accrual/accrual_darwin_arm64 -a :8081

# gophermart
go run ./cmd/gophermart -d 'postgresql://postgres:pg@localhost:5432/gophermart?sslmode=disable'
```

| Флаг | Env | По умолчанию | Описание |
|------|-----|--------------|----------|
| `-a` | `RUN_ADDRESS` | `localhost:8080` | адрес сервера |
| `-d` | `DATABASE_URI` | — | DSN Postgres |
| `-r` | `ACCRUAL_SYSTEM_ADDRESS` | `localhost:8081` | адрес accrual |
| `-l` | `LOG_LEVEL` | `info` | уровень логов |
| `-k` | `AUTH_KEY` | `example-key` | ключ подписи токенов |

Env имеет приоритет над флагами.

# Начало работы

1. Склонируйте репозиторий в любую подходящую директорию на вашем компьютере.
2. В корне репозитория выполните команду `go mod init <name>` (где `<name>` — адрес вашего репозитория на GitHub без
   префикса `https://`) для создания модуля

# Обновление шаблона

Чтобы иметь возможность получать обновления автотестов и других частей шаблона, выполните команду:

```
git remote add -m master template https://github.com/yandex-praktikum/go-musthave-diploma-tpl.git
```

Для обновления кода автотестов выполните команду:

```
git fetch template && git checkout template/master .github
```

Затем добавьте полученные изменения в свой репозиторий.
