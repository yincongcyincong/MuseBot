# MuseBot

MuseBot подключает Telegram, Discord, Slack, WeChat и другие платформы к языковым моделям OpenAI, DeepSeek и Gemini.

[English](README.md) · [中文](README_ZH.md) · [Документация](static/doc/README.md) · [Безопасное развёртывание](#безопасное-развёртывание) · [Веб-поиск](#веб-поиск-в-задачах)

## Видео по использованию

Самый простой способ
использования: [https://www.youtube.com/watch?v=4UHoKRMfNZg](https://www.youtube.com/watch?v=4UHoKRMfNZg)
deepseek: [https://www.youtube.com/watch?v=kPtNdLjKVn0](https://www.youtube.com/watch?v=kPtNdLjKVn0)
gemini: [https://www.youtube.com/watch?v=7mV9RYvdE6I](https://www.youtube.com/watch?v=7mV9RYvdE6I)
chatgpt: [https://www.youtube.com/watch?v=G\_DZYMvd5Ug](https://www.youtube.com/watch?v=G_DZYMvd5Ug)

## 🚀 Функции

- 🤖 **Ответы ИИ**: Использует LLM API для ответов чат-бота.
- ⏳ **Потоковая передача вывода (Streaming Output)**: Отправляет ответы в реальном времени для улучшения
  пользовательского опыта.
- 🧠 **Долговременная память**: запоминает факты о пользователе между разговорами и внедряет их в контекст;
  разросшаяся история автоматически сжимается, см. [расширенную настройку](static/doc/advanced_RU.md).
- 💬 **Комфорт чата**: индикатор «печатает» во время генерации и реакции на сообщения по завершении (на поддерживаемых платформах).
- 🏗 **Простое развертывание**: Запуск локально или развертывание на облачном сервере.
- 👀 **Распознавание изображений**: Используйте изображения для общения с LLM,
  см. [документацию](static/doc/imageconf.md).
- 🎺 **Поддержка голоса**: Используйте голос для общения с LLM,
  см. [документацию](static/doc/audioconf.md).
- 🐂 **Вызов функций (Function Call)**: Преобразование протокола mcp в вызов функций,
  см. [документацию](static/doc/functioncall.md).
- 🌊 **RAG**: Поддержка RAG для заполнения контекста,
  см. [документацию](static/doc/rag.md).
- 🌞 **Админ-платформа (AdminPlatform)**: Используйте платформу для управления MuseBot,
  см. [документацию](static/doc/admin.md).
- 🌛 **Регистрация**: С помощью модуля регистрации служб экземпляры роботов могут быть автоматически зарегистрированы в
  центре регистрации [документация](static/doc/register.md)
- 🧩 **Плагины**: Подключайте новые LLM-провайдеры и каналы чата через реестры провайдеров и каналов — по одному файлу на
  расширение, см. [документацию](static/doc/plugin.md)
- 🛟 **Отказоустойчивость моделей**: автоматический переход на другие настроенные провайдеры при сбоях основной модели,
  плюс дешёвая вспомогательная модель для внутренних вызовов, см. [документацию](static/doc/failover.md)
- 🌈 **Метрики**: Поддержка Метрик для мониторинга,
  см. [документацию](static/doc/metrics.md).

## 📸 Поддерживаемые платформы

| Платформа            | Поддержка | Описание                                                                                                                                    | Документация / Ссылки                                                                         |
|----------------------|:---------:|---------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------|
| 🟦 **Telegram**      |     ✅     | Поддерживает Telegram-бота (на основе go-telegram-bot-api, обрабатывает команды, встроенные кнопки, ForceReply и т. д.)                     | [Документация](https://github.com/yincongcyincong/MuseBot)                                    |
| 🌈 **Discord**       |     ✅     | Поддерживает Discord-бота                                                                                                                   | [Документация](static/doc/discord.md)    |
| 🌛 **Web API**       |     ✅     | Предоставляет HTTP/Web API для взаимодействия с LLM (отлично подходит для пользовательских фронтендов/бэкендов)                             | [Документация](static/doc/web_api.md)    |
| 🔷 **Slack**         |     ✅     | Поддерживает Slack (Socket Mode / Events API / Block Kit взаимодействия)                                                                    | [Документация](static/doc/slack.md)      |
| 🟣 **Lark (Feishu)** |     ✅     | Поддерживает длинное соединение Lark и обработку сообщений (на основе SDK larksuite, с загрузкой изображений/аудио и обновлением сообщений) | [Документация](static/doc/lark.md)       |
| 🆙 **DingDing**      |     ✅     | Поддерживает длинное соединение Dingding                                                                                                    | [Документация](static/doc/dingding.md)   |
| ⚡️ **Work WeChat**   |     ✅     | Поддерживает HTTP-обратный вызов Work WeChat для запуска LLM                                                                                | [Документация](static/doc/com_wechat.md) |
| 🌞 **QQ**            |     ✅     | Поддерживает HTTP-обратный вызов QQ для запуска LLM                                                                                         | [Документация](static/doc/qq.md)         |
| 🚇 **Wechat**        |     ✅     | Поддерживает HTTP-обратный вызов Wechat для запуска LLM                                                                                     | [Документация](static/doc/wechat.md)     |

## Поддерживаемые большие языковые модели

| Модель              | Провайдер    | Генерация текста | Генерация изображений | Генерация видео | Распознавание фото | TTS | Ссылка                                                                                                        |
|---------------------|--------------|------------------|:---------------------:|:---------------:|-------------------:|----:|---------------------------------------------------------------------------------------------------------------|
| 🐦 **Doubao**       | ByteDance (vol) | ✅             |           ✅           |        ✅        |                  ✅ |   ✅ | [doc](https://www.volcengine.com/)                                                                            |
| 🐦 **Qwen**         | Aliyun       | ✅                |           ✅           |        ✅        |                  ✅ |   ✅ | [doc](https://bailian.console.aliyun.com/?spm=5176.12818093_47.overview_recent.1.663b2cc9wXXcVC&tab=api#/api) |
| 🌟 **Gemini**       | Google       | ✅                |           ✅           |        ✅        |                  ✅ |   ✅ | [doc](https://gemini.google.com/app)                                                                          |
| 💬 **ChatGPT**      | OpenAI       | ✅                |           ✅           |        ❌        |                  ✅ |   ✅ | [doc](https://chat.openai.com)                                                                                |
| 🧠 **DeepSeek**     | DeepSeek     | ✅                |           ❌           |        ❌        |                  ❌ |   ❌ | [doc](https://www.deepseek.com/)                                                                              |
| 🌐 **ChatAnywhere** | ChatAnywhere | ✅                |           ✅           |        ❌        |                  ✅ |   ❌ | [doc](https://api.chatanywhere.tech/#/)                                                                       |

> **Примечание**: все провайдеры работают через **формат API, совместимый с OpenAI** (OpenAI-compatible API).
> Рекомендуемые и полностью поддерживаемые провайдеры — **Aliyun (Qwen)** и **Vol (Doubao)**. Сторонние
> ретрансляторы (OpenRouter / OrcaRouter / 302.AI) удалены.

## 📥 Установка

1. **Клонировать репозиторий**

   ```sh
   git clone https://github.com/yincongcyincong/MuseBot.git
   cd MuseBot
   ```

2. **Установить зависимости**

   ```sh
    go mod download
   ```

3. **Настроить переменные среды**

   ```sh
    export TELEGRAM_BOT_TOKEN="your_telegram_bot_token"
    export DEEPSEEK_TOKEN="your_deepseek_api_key"
   ```

## 🚀 Использование

Запустить бота локально:

```sh
 go run main.go -telegram_bot_token=telegram-bot-token -deepseek_token=deepseek-auth-token
```

Использовать Docker

> **Безопасность** — Закройте прямой доступ к панели управления из интернета. При первом входе сразу смените пароль. При обновлении сохраните прежнее подключение данных. См. [Безопасное развёртывание](#безопасное-развёртывание).

```sh
docker pull jackyin0822/musebot:latest
docker run -d -v musebot-data:/app/data \
  -e TELEGRAM_BOT_TOKEN="telegram-bot-token" \
  -e DEEPSEEK_TOKEN="deepseek-auth-token" \
  -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 \
  --name my-telegram-bot jackyin0822/musebot:latest
```

Зеркало Aliyun

```sh
docker pull crpi-i1dsvpjijxpgjgbv.cn-hangzhou.personal.cr.aliyuncs.com/jackyin0822/musebot:latest
```

[Параметры командной строки](static/doc/param_conf_RU.md)

## ⚙️ Конфигурация

Вы можете настроить бота с помощью переменных среды:

Если вы используете параметры. Пожалуйста, используйте строчные буквы и нижнее подчеркивание. Например:
`./MuseBot -telegram_bot_token=xxx`

| Название переменной                 | Описание                                                                                                                | Значение по умолчанию                                  |
|-------------------------------------|-------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------|
| **TELEGRAM\_BOT\_TOKEN**            | Токен Telegram-бота                                                                                                     | -                                                      |
| **DISCORD\_BOT\_TOKEN**             | Токен Discord-бота                                                                                                      | -                                                      |
| **SLACK\_BOT\_TOKEN**               | Токен Slack-бота                                                                                                        | -                                                      |
| **SLACK\_APP\_TOKEN**               | Токен Slack уровня приложения                                                                                           | -                                                      |
| **LARK\_APP\_ID**                   | ID приложения Lark (Feishu)                                                                                             | -                                                      |
| **LARK\_APP\_SECRET**               | Секрет приложения Lark (Feishu)                                                                                         | -                                                      |
| **DING\_CLIENT\_ID**                | App Key / Client ID DingTalk                                                                                            | -                                                      |
| **DING\_CLIENT\_SECRET**            | App Secret DingTalk                                                                                                     | -                                                      |
| **COM\_WECHAT\_TOKEN**              | Токен WeCom (Enterprise WeChat)                                                                                         | -                                                      |
| **COM\_WECHAT\_ENCODING\_AES\_KEY** | EncodingAESKey WeCom                                                                                                    | -                                                      |
| **COM\_WECHAT\_CORP\_ID**           | CorpID WeCom                                                                                                            | -                                                      |
| **COM\_WECHAT\_SECRET**             | App Secret WeCom                                                                                                        | -                                                      |
| **COM\_WECHAT\_AGENT\_ID**          | Agent ID WeCom                                                                                                          | -                                                      |
| **WECHAT\_APP\_ID**                 | AppID официального аккаунта WeChat                                                                                      | -                                                      |
| **WECHAT\_APP\_SECRET**             | AppSecret официального аккаунта WeChat                                                                                  | -                                                      |
| **WECHAT\_ENCODING\_AES\_KEY**      | EncodingAESKey официального аккаунта WeChat                                                                             | -                                                      |
| **WECHAT\_TOKEN**                   | Токен официального аккаунта WeChat                                                                                      | -                                                      |
| **WECHAT\_ACTIVE**                  | Включить ли прослушивание сообщений WeChat (true/false)                                                                 | false                                                  |
| **QQ\_APP\_ID**                     | AppID открытой платформы QQ                                                                                             | -                                                      |
| **QQ\_APP\_SECRET**                 | AppSecret открытой платформы QQ                                                                                         | -                                                      |
| **QQ\_ONEBOT\_RECEIVE\_TOKEN**      | Токен для сообщений о событиях ONEBOT → MuseBot                                                                         | MuseBot                                                |
| **QQ\_ONEBOT\_SEND\_TOKEN**         | Токен для отправки сообщений MuseBot → ONEBOT                                                                           | MuseBot                                                |
| **QQ\_ONEBOT\_HTTP\_SERVER**        | Адрес HTTP-сервера ONEBOT                                                                                               | [http://127.0.0.1:3000](http://127.0.0.1:3000)         |
| **DEEPSEEK\_TOKEN**                 | Ключ API DeepSeek                                                                                                       | -                                                      |
| **OPENAI\_TOKEN**                   | Ключ API OpenAI                                                                                                         | -                                                      |
| **GEMINI\_TOKEN**                   | Токен API Google Gemini                                                                                                 | -                                                      |
| **ALIYUN\_TOKEN**                   | Токен Aliyun Bailian [doc](https://bailian.console.aliyun.com/#/doc/?type=model&url=2840915)                            | -                                                      |
| **VOL\_TOKEN**                      | Общий токен Volcano Engine [doc](https://www.volcengine.com/docs/82379/1399008#b00dee71)                                | -                                                      |
| **VOLC\_AK**                        | Ключ доступа к мультимедиа Volcano Engine [doc](https://www.volcengine.com/docs/6444/1340578)                           | -                                                      |
| **VOLC\_SK**                        | Секретный ключ мультимедиа Volcano Engine [doc](https://www.volcengine.com/docs/6444/1340578)                           | -                                                      |
| **ERNIE\_AK**                       | AK большой модели Baidu ERNIE [doc](https://cloud.baidu.com/doc/WENXINWORKSHOP/s/Sly8bm96d)                             | -                                                      |
| **ERNIE\_SK**                       | SK большой модели Baidu ERNIE [doc](https://cloud.baidu.com/doc/WENXINWORKSHOP/s/Sly8bm96d)                             | -                                                      |
| **CUSTOM\_URL**                     | Пользовательская конечная точка API DeepSeek                                                                            | [https://api.deepseek.com/](https://api.deepseek.com/) |
| **OLLAMA\_URL**                     | Адрес сервера Ollama (для типа ollama имеет приоритет над CUSTOM\_URL)                                                  | http://localhost:11434/                                |
| **TYPE**                            | Тип LLM (deepseek/openai/gemini/vol/chatanywhere/aliyun/ollama), всё через формат, совместимый с OpenAI                | deepseek                                               |
| **MEDIA\_TYPE**                     | Источник генерации медиа (openai/gemini/vol/aliyun), всё через формат, совместимый с OpenAI                            | vol                                                    |
| **DB\_TYPE**                        | Тип базы данных (sqlite3/mysql)                                                                                         | sqlite3                                                |
| **DB\_CONF**                        | Путь к файлу конфигурации базы данных или строка подключения                                                            | ./data/muse\_bot.db                                    |
| **LLM\_PROXY**                      | Сетевой прокси LLM (например, [http://127.0.0.1:7890](http://127.0.0.1:7890))                                           | -                                                      |
| **ROBOT\_PROXY**                    | Сетевой прокси бота (например, [http://127.0.0.1:7890](http://127.0.0.1:7890))                                          | -                                                      |
| **LANG**                            | Язык (en/zh)                                                                                                            | en                                                     |
| **TOKEN\_PER\_USER**                | Максимальное количество токенов, разрешенное для одного пользователя                                                    | 10000                                                  |
| **MAX\_USER\_CHAT**                 | Максимальное количество одновременных чатов для одного пользователя                                                     | 2                                                      |
| **HTTP\_HOST**                      | Порт HTTP-сервера MuseBot                                                                                               | :36060                                                 |
| **USE\_TOOLS**                      | Включить инструменты вызова функций (true/false)                                                                        | false                                                  |
| **MAX\_QA\_PAIR**                   | Максимальное количество пар вопрос-ответ для сохранения в качестве контекста                                            | 100                                                    |
| **CHARACTER**                       | Описание личности ИИ                                                                                                    | -                                                      |
| **CRT\_FILE**                       | Путь к файлу HTTPS-сертификата                                                                                          | -                                                      |
| **KEY\_FILE**                       | Путь к файлу закрытого ключа HTTPS                                                                                      | -                                                      |
| **CA\_FILE**                        | Путь к файлу сертификата центра сертификации HTTPS                                                                      | -                                                      |
| **ADMIN\_USER\_IDS**                | Список ID пользователей-администраторов, разделенных запятыми                                                           | -                                                      |
| **ALLOWED\_USER\_IDS**              | ID пользователей, которым разрешено использовать бота, разделенные запятыми; пусто = разрешено всем; 0 = запрещено всем | -                                                      |
| **ALLOWED\_GROUP\_IDS**             | ID групп, которым разрешено использовать бота, разделенные запятыми; пусто = разрешено всем; 0 = запрещено всем         | -                                                      |
| **BOT\_NAME**                       | Имя бота                                                                                                                | MuseBot                                                |
| **CHAT\_ANY\_WHERE\_TOKEN**         | Токен платформы ChatAnyWhere                                                                                            | -                                                      |
| **SMART\_MODE**                     | Автоматически определять намерение (txt/фото/видео) и направлять многошаговые задачи в `/task`                          | true                                                   |
| **WEB_SEARCH_PROVIDER** | Выбор сервиса для [веб-поиска](#веб-поиск-в-задачах) | `default` |
| **SEND\_MCP\_RES**                  | Отправлять пользователю результаты MCP-инструментов                                                                    | false                                                  |
| **TASK\_AUTO\_APPROVE**             | Автоматическое подтверждение операций task-инструментов (команды/изменения конфигурации) без ввода /y                   | false                                                  |
| **DEFAULT\_MODEL**                  | Модель текста по умолчанию                                                                                              | -                                                      |
| **CONFIG**                          | Путь к json-файлу конфигурации; значения файла имеют приоритет над флагами, переменные окружения — над файлом            | -                                                      |

### CUSTOM\_URL

Если вы используете саморазвернутый DeepSeek, вы можете установить CUSTOM\_URL для маршрутизации запросов к вашему
саморазвернутому DeepSeek.

### DB\_TYPE

поддержка sqlite3 или mysql

### DB\_CONF

если DB\_TYPE — sqlite3, укажите путь к файлу, например `./data/telegram_bot.db`
если DB\_TYPE — mysql, укажите ссылку на mysql, например
`root:admin@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local`, база данных должна быть создана.

При запуске MuseBot обновляет таблицы любой прежней версии. Перед изменением существующей базы SQLite рядом создаётся копия `<файл>.bak-<время>`. Базу MySQL сохраните сами перед обновлением.

### LANG

выберите язык для бота: Английский (`en`), Китайский (`zh`), Русский (`ru`).

### Другая конфигурация

[Модели](static/doc/deepseekconf_RU.md) · [Изображения](static/doc/photoconf_RU.md) · [Видео](static/doc/videoconf_RU.md) · [Аудио](static/doc/audioconf_RU.md) · [Расширенная конфигурация](static/doc/advanced_RU.md)

## Команды

### /clear

Очистить всю историю вашего общения с deepseek. Эта история используется для помощи deepseek в понимании контекста.

### /retry

Повторить последний вопрос.

### /stop

Остановить формируемый ответ или задачу `/task`. Затрагивает только ваши запросы в этом чате.

### /txt\_type /photo\_type /video\_type /rec\_type

Выбрать тип модели для текста/фото/видео/распознавания.

### /txt\_model /img\_model /video\_model /rec\_model

Выбрать модель для текста/фото/видео/распознавания.

### /mode

Показать текущий тип и модель.

### /state

Рассчитать использование токенов одним пользователем. Для всего времени, сегодня, 7 и 30 дней показаны входные и выходные токены. Лимит считается по общему числу.

### /photo /edit\_photo

Использование модели фото volcengine для создания фото, deepseek пока не поддерживает создание фото. VOLC\_AK и VOLC\_SK
обязательны. [doc](https://www.volcengine.com/docs/6444/1340578)

/edit\_photo обновит ваше фото на основе вашего описания.

### /video

Создать видео. `DEEPSEEK_TOKEN` должен быть ключом API volcengine. deepseek пока не поддерживает создание видео.
[doc](https://www.volcengine.com/docs/82379/1399008#b00dee71)

### /chat

Позволяет боту общаться через команду /chat в группах,
без необходимости устанавливать бота в качестве администратора группы.

### /help

### /task

Множество агентов общаются друг с другом\!

### /change\_photo

Только для приложений tencent (wechat, qq, work wechat)
Изменить фото на основе вашего промпта.

### /rec\_photo

Только для приложений tencent (wechat, qq, work wechat)
Распознать фото на основе вашего промпта.

### /save\_voice

Только для приложений tencent (wechat, qq, work wechat)
Сохранить ваш голос на ПК.

## Развертывание

### Развертывание с помощью Docker

В контейнере под supervisord запускаются **два процесса**: основной сервис MuseBot и
админ-платформа MuseBotAdmin. Оба автоматически перезапускаются при сбое.

1. **Собрать образ Docker**

   ```sh
    docker build -t musebot .
   ```

2. **Запустить контейнер**

   ```sh
     docker run -d -v musebot-data:/app/data \
       -e TELEGRAM_BOT_TOKEN="telegram-bot-token" \
       -e DEEPSEEK_TOKEN="deepseek-auth-token" \
       -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 \
       --name my-bot musebot
   ```

3. **Порты и тома**
   - Навыки загружаются из `/app/data/skills`. Для другого каталога задайте `SKILL_PATH`. В образе конфигурация MCP пустая. Смонтируйте каталог с файлом `mcp.json` в `/app/conf/mcp` и дайте пользователю `appuser` доступ на чтение.
   - Для сборки через прокси задайте `https_proxy` в оболочке и передайте `--build-arg https_proxy`. Проверка сертификатов TLS остаётся включённой.
   - `/app/data`: обязательно сохраняйте этот том — база данных sqlite, база
     админ-платформы (`muse_bot_admin.db`), медиафайлы и автосгенерированный ключ сессий.
   - `36060`: HTTP основного сервиса (webhook, API конфигурации, SSE-чат).
   - `18080`: веб-интерфейс админ-платформы.
   - `ffmpeg`/`ffprobe`, `nodejs`/`npm` и `libopus` предустановлены для голоса, видео и skill-ов.

### Безопасное развёртывание

В примерах оба порта [привязаны к локальному адресу хоста](https://docs.docker.com/engine/network/port-publishing/). Панель управления позволяет менять настройки бота и управлять сервисами MCP. Не открывайте порт `18080` в интернет.

- **Первый вход** — Откройте [панель управления](http://127.0.0.1:18080) на хосте Docker. Введите имя пользователя `admin` и пароль `admin`. Сразу задайте уникальный надёжный пароль.
- **Удалённый доступ** — На своём компьютере выполните `ssh -N -L 127.0.0.1:18080:127.0.0.1:18080 user@server`, заменив `user@server` на имя пользователя SSH и адрес сервера. Оставьте туннель открытым и перейдите по той же ссылке в локальном браузере. Если используете обратный прокси, включите HTTPS и дополнительную аутентификацию.
- **Внешние вебхуки** — Настройте на хосте обратный прокси с HTTPS. Перенаправляйте на `127.0.0.1:36060` только нужные пути вебхуков. Закройте внешний доступ к остальным маршрутам, включая API конфигурации.
- **API, совместимый с OpenAI** — Если задан `openai_api_keys`, SDK OpenAI может вызывать `/v1/chat/completions`. Открывайте наружу только путь `/v1/`. См. [руководство](static/doc/openai_api.md).
- **Обновление** — Сначала ограничьте внешний доступ, затем пересоздайте контейнер с новыми привязками портов. Сохраните прежнее подключение тома или каталога к `/app/data` и переменные окружения, чтобы не запустить сервис с пустой базой данных. Если пароль по умолчанию ещё действует, сразу смените его и проверьте список сервисов MCP на наличие неизвестных записей.

См. [руководство администратора](static/doc/admin.md).

## Веб-поиск в задачах

Встроенный инструмент `web_search` работает без настройки и возвращает до восьми результатов с заголовками, ссылками и краткими описаниями, если они доступны.

| `WEB_SEARCH_PROVIDER` | Сервис | Ключ API |
|---|---|---|
| `default` | DuckDuckGo, затем Bing при отсутствии подходящих результатов | Не нужен |
| `parallel` | [Parallel Search MCP](https://docs.parallel.ai/integrations/mcp/search-mcp), только поиск в режиме Fast | Не нужен |
| `keenable` | [Keenable](https://docs.keenable.ai/api-reference/search) | Необязательный `KEENABLE_API_KEY` |
| `outcrawl` | [Outcrawl](https://outcrawl.ai) | Обязательный `OUTCRAWL_API_KEY` |
| `specstream` | [SpecStream](https://specstream.ai/search-api) | Обязательный `SPECSTREAM_API_KEY` |
| `sofya` | [Sofya](https://sofya.co/docs) | Обязательный `SOFYA_API_KEY` |
| `searchapi` | [SearchApi](https://www.searchapi.io/docs/google) (результаты Google) | Обязательный `SEARCHAPI_API_KEY` |
| `serpapi` | [SerpApi](https://serpapi.com/google-light-api) (результаты Google) | Обязательный `SERPAPI_API_KEY` |
| `tinyfish` | [TinyFish Search](https://docs.tinyfish.ai/tinysearch/api/search) | Обязательный `TINYFISH_API_KEY` |
| `contextdev` | [Context.dev](https://docs.context.dev/search/overview) (веб-поиск) | Обязательный `CONTEXT_DEV_API_KEY` |
| `olostep` | [Olostep Search](https://docs.olostep.com/features/search) | Обязательный `OLOSTEP_API_KEY` |
| `webrouter` | [WebRouter CLI](https://docs.webrouter.net/cli) для поиска и чтения страниц | Не нужен |
| `disabled` | Отключить встроенный поиск, сохранив пользовательские серверы MCP | — |

Чтобы использовать Outcrawl, задайте переменные перед запуском MuseBot.

```bash
export WEB_SEARCH_PROVIDER=outcrawl
export OUTCRAWL_API_KEY="your-api-key"
```

Переменная `WEB_SEARCH_PROVIDER` имеет приоритет над сохранённым значением `tools.web_search_provider`. При первой установке можно передать `-web_search_provider=outcrawl`. Укажите несколько сервисов через запятую, чтобы переключаться по порядку, например `WEB_SEARCH_PROVIDER=tinyfish,olostep,default`. Если у сервиса нет ключа, закончился лимит или запрос не удался, используется следующий. Задача получает ошибку, только когда отказали все сервисы, и в ней указана причина для каждого. Для одного сервиса возвращается его собственная ошибка. Неизвестное имя делает весь список недействительным, и запросы не отправляются. `web_read` включается, если в списке есть `webrouter`.

- В Parallel все агенты и повторные запросы одного запуска `/task` или `/mcp` используют общий анонимный идентификатор сеанса. Сервис ограничивает анонимные запросы.
- Без ключа Keenable ограничивает запросы по IP и [записывает запрос, IP-адрес и User-Agent](https://docs.keenable.ai/authentication#try-it-without-a-key).
- SearchApi возвращает результаты Google без изменений. Некоторые ссылки в результатах ведут через переадресацию Google (`https://www.google.com/goto?url=...`) и открывают страницу источника в браузере; если SearchApi сообщает домен источника, он указан в конце заголовка.
- Запросы к TinyFish передают `X-TF-Client-Name: musebot`, чтобы TinyFish видел трафик из MuseBot.
- Запрос отправляется в Context.dev только при выборе и вызове этого сервиса. Один вызов запрашивает до восьми результатов и использует [поисковые кредиты](https://docs.context.dev/account/credits) вашего аккаунта. Выделенные фрагменты не запрашиваются, страницы результатов не загружаются, и поиск без ключа не используется.

### WebRouter

Установите CLI командой `pip install webrouter` или задайте `WEBROUTER_COMMAND="uvx --from webrouter webrouter"`, если у вас есть uvx. Для включения задайте `WEB_SEARCH_PROVIDER=webrouter` или передайте `-web_search_provider=webrouter`.

По умолчанию образ Docker не содержит CLI. Для сборки с CLI выполните команду ниже. По умолчанию устанавливается WebRouter 0.19.0. Чтобы выбрать другую версию, добавьте `--build-arg WEBROUTER_VERSION=X.Y.Z`. При запуске нового образа передайте `docker run` параметр `-e WEB_SEARCH_PROVIDER=webrouter`.

```sh
docker build --build-arg WITH_WEBROUTER=true -t musebot:webrouter .
```

MuseBot запускает `webrouter search --max-cost 0` с минимальным набором переменных окружения без ключей API MuseBot. Только этот провайдер добавляет агенту поиска инструмент `web_read`. Команда `webrouter extract --format markdown` читает одну общедоступную страницу HTTP или HTTPS и возвращает до 20 000 символов. MuseBot проверяет имя хоста и явные IP-адреса без разрешения имён через DNS.

WebRouter отправляет запрос или URL выбранному сервису. Если извлечение текста не удалось, WebRouter может попробовать другие сервисы без ключа. Если все они вернут ошибку, агент получит её и сохранит фрагменты результатов поиска.

## Участие

Не стесняйтесь отправлять проблемы (issues) и запросы на слияние (pull requests) для улучшения этого бота. 🚀

# Группа

telegram-group: [https://t.me/+WtaMcDpaMOlhZTE1](https://t.me/+WtaMcDpaMOlhZTE1)

## Лицензия

Лицензия MIT © 2025 jack yin
