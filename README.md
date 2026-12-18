# Технологии индустриального программирования · Практики 14–16

Каждая работа находится в отдельном модуле Go. Команды рассчитаны на PowerShell и запускаются из корня репозитория для каждой практики. Нужен Go 1.24 или новее. Для работ 14 и 16 также нужен Docker с Compose.

| Проект | Что проверяется |
| --- | --- |
| [ПЗ 14](pz14-db/) | Планы запросов PostgreSQL, пагинация, пакетная выборка и размер пула |
| [ПЗ 15](pz15-tests/) | Модульные тесты, обработка ошибок и покрытие кода |
| [ПЗ 16](pz16-integration/) | REST API и изменения данных в PostgreSQL |

## ПЗ 14. Оптимизация запросов

В первом окне запустите PostgreSQL 16 на порту 55433. Скрипт setup.sql создаёт таблицу и загружает 100 000 заметок в пустую базу. Для исходного замера нужна база без дополнительных индексов из indexes.sql.

~~~powershell
Set-Location .\pz14-db
docker compose up -d --wait
Get-Content -Raw .\sql\setup.sql | docker compose exec -T db psql -U user -d notes -v ON_ERROR_STOP=1
Get-Content -Raw .\sql\plan.sql | docker compose exec -T db psql -U user -d notes -v ON_ERROR_STOP=1
$env:DATABASE_URL = 'postgres://user:pass@127.0.0.1:55433/notes?sslmode=disable'
$env:MAX_OPEN_CONNS = '20'
go run ./cmd/api
~~~

Во втором окне выполните исходные замеры, создайте индексы и повторите тесты с оптимизированными запросами. В каждом запуске выполняется 200 запросов с параллельностью 10.

~~~powershell
Set-Location .\pz14-db
go run ./cmd/load 'http://127.0.0.1:8085/notes?mode=offset' 200 10
go run ./cmd/load 'http://127.0.0.1:8085/lookup?mode=single' 200 10
Get-Content -Raw .\sql\indexes.sql | docker compose exec -T db psql -U user -d notes -v ON_ERROR_STOP=1
Get-Content -Raw .\sql\plan.sql | docker compose exec -T db psql -U user -d notes -v ON_ERROR_STOP=1
go run ./cmd/load 'http://127.0.0.1:8085/notes?mode=keyset' 200 10
go run ./cmd/load 'http://127.0.0.1:8085/lookup?mode=batch' 200 10
Get-Content -Raw .\sql\stats.sql | docker compose exec -T db psql -U user -d notes
Invoke-RestMethod http://127.0.0.1:8085/pool
~~~

Курсор keyset соответствует странице после 80 000 строк в учебном наборе. В режиме batch приложение получает десять заголовков одним запросом. Для сравнения пулов остановите API через Ctrl+C в первом окне, задайте `$env:MAX_OPEN_CONNS = '2'` и снова выполните `go run ./cmd/api`. Повторите keyset, batch и проверку /pool. Сравните RPS, задержки p95 и p99, долю ошибок и число ожиданий WaitCount.

После измерений остановите API через Ctrl+C и выполните `docker compose down` в папке работы.

## ПЗ 15. Модульные тесты

В mathx проверяются сложение и деление, в stringsx — ограничение длины строки в байтах. Сервис поиска пользователя тестируется с заглушкой репозитория. База данных не требуется.

~~~powershell
Set-Location .\pz15-tests
go test ./...
go test -v -count=1 ./internal/...
go test -cover ./...
go test '-coverprofile=coverage.out' ./...
go tool cover '-html=coverage.out' -o coverage.html
Start-Process .\coverage.html
go test -bench . ./internal/mathx
~~~

HTML-отчёт показывает выполненные участки кода. Ориентир по покрытию каждого пакета — 70 %.

## ПЗ 16. Интеграционные тесты

Тесты запускают HTTP-сервер через httptest, применяют миграцию и проверяют создание, чтение, обновление и удаление заметок, а также ответы 400 и 404. Используйте только выделенную базу notes_test из Compose. Тесты очищают таблицу notes до и после каждого сценария.

~~~powershell
Set-Location .\pz16-integration
docker compose up -d --wait
docker compose ps
$env:DB_DSN = 'postgres://test:test@127.0.0.1:54321/notes_test?sslmode=disable'
go test -v -count=1 ./integration/...
go test -v -count=1 -shuffle=on ./integration/...
docker compose down
~~~

Проверьте, что TestCRUD, TestNotFound и TestBadInput завершились со статусом PASS. Без DB_DSN тесты пропускаются со статусом SKIP.
