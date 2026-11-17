# messenger-bot

Бот для чата с DeepSeek. Подключается к серверу как клиент `deepseek`,
слушает `msg`, вызывает DeepSeek API, отвечает `msg`.

## Конфиг

`config.json` (не коммитится, см. `config.example.json`):

- `ws_url` — WebSocket сервера
- `token` — пароль бота на **вашем** сервере (из `server/users.json`, `client_id: "deepseek"`)
- `deepseek_api_key` — ключ DeepSeek API (`sk-...`, с platform.deepseek.com)
- `deepseek_base_url` — `https://api.deepseek.com`
- `model` — модель (`deepseek-flash` — дешёвая/быстрая)
- `system_prompt` — системный промпт
- `memory_messages` — сколько последних сообщений помнить (контекст), по умолчанию 32
- `request_timeout_sec` — таймаут запроса к DeepSeek, по умолчанию 10

## Запуск

    cp config.example.json config.json   # вставить sk-... в deepseek_api_key
    go mod tidy
    go run .

Сервер (`../server`) должен быть запущен, Redis — тоже (для offline-буфера).

## Чат «с чистого листа»

Бот хранит историю в памяти (`map[chatId][]message`). Чтобы начать заново —
перезапустите бота (`Ctrl+C`, `go run .`). Или (в будущем) — команда `/reset`
в чате, которая очищает `map[chatId]`.
