# MuseBot

Этот репозиторий предоставляет **Чат-бот** (Telegram, Discord, Slack, Lark（飞书）, 钉钉, 企业微信, QQ, 微信), который
интегрируется
с **LLM API** для предоставления ответов на основе искусственного интеллекта. Бот поддерживает LLM от **openai** *
*deepseek** **gemini**, что делает взаимодействие более естественным и динамичным.
[中文文档 (Китайская документация)](https://github.com/yincongcyincong/MuseBot/blob/main/README_ZH.md)
[Китайская документация (Русский перевод)](https://github.com/yincongcyincong/MuseBot/blob/main/README_RU.md)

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
  разросшаяся история автоматически сжимается, см. [расширенную настройку](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/advanced_RU.md).
- 💬 **Комфорт чата**: индикатор «печатает» во время генерации и реакции на сообщения по завершении (на поддерживаемых платформах).
- 🏗 **Простое развертывание**: Запуск локально или развертывание на облачном сервере.
- 👀 **Распознавание изображений**: Используйте изображения для общения с LLM,
  см. [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/imageconf.md).
- 🎺 **Поддержка голоса**: Используйте голос для общения с LLM,
  см. [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/audioconf.md).
- 🐂 **Вызов функций (Function Call)**: Преобразование протокола mcp в вызов функций,
  см. [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/functioncall.md).
- 🌊 **RAG**: Поддержка RAG для заполнения контекста,
  см. [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/rag.md).
- 🌞 **Админ-платформа (AdminPlatform)**: Используйте платформу для управления MuseBot,
  см. [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/admin.md).
- 🌛 **Регистрация**: С помощью модуля регистрации служб экземпляры роботов могут быть автоматически зарегистрированы в
  центре регистрации [документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/register.md)
- 🧩 **Плагины**: Подключайте новые LLM-провайдеры и каналы чата через реестры провайдеров и каналов — по одному файлу на
  расширение, см. [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/plugin.md)
- 🛟 **Отказоустойчивость моделей**: автоматический переход на другие настроенные провайдеры при сбоях основной модели,
  плюс дешёвая вспомогательная модель для внутренних вызовов, см. [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/failover.md)
- 🌈 **Метрики**: Поддержка Метрик для мониторинга,
  см. [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/metrics.md).

## 📸 Поддерживаемые платформы

| Платформа            | Поддержка | Описание                                                                                                                                    | Документация / Ссылки                                                                         |
|----------------------|:---------:|---------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------|
| 🟦 **Telegram**      |     ✅     | Поддерживает Telegram-бота (на основе go-telegram-bot-api, обрабатывает команды, встроенные кнопки, ForceReply и т. д.)                     | [Документация](https://github.com/yincongcyincong/MuseBot)                                    |
| 🌈 **Discord**       |     ✅     | Поддерживает Discord-бота                                                                                                                   | [Документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/discord.md)    |
| 🌛 **Web API**       |     ✅     | Предоставляет HTTP/Web API для взаимодействия с LLM (отлично подходит для пользовательских фронтендов/бэкендов)                             | [Документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/web_api.md)    |
| 🔷 **Slack**         |     ✅     | Поддерживает Slack (Socket Mode / Events API / Block Kit взаимодействия)                                                                    | [Документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/slack.md)      |
| 🟣 **Lark (Feishu)** |     ✅     | Поддерживает длинное соединение Lark и обработку сообщений (на основе SDK larksuite, с загрузкой изображений/аудио и обновлением сообщений) | [Документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/lark.md)       |
| 🆙 **DingDing**      |     ✅     | Поддерживает длинное соединение Dingding                                                                                                    | [Документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/dingding.md)   |
| ⚡️ **Work WeChat**   |     ✅     | Поддерживает HTTP-обратный вызов Work WeChat для запуска LLM                                                                                | [Документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/com_wechat.md) |
| 🌞 **QQ**            |     ✅     | Поддерживает HTTP-обратный вызов QQ для запуска LLM                                                                                         | [Документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/qq.md)         |
| 🚇 **Wechat**        |     ✅     | Поддерживает HTTP-обратный вызов Wechat для запуска LLM                                                                                     | [Документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/wechat.md)     |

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

## 🤖 Пример текста

## 🎺 Пример мультимодальности

## 📥 Установка

1. **Клонировать репозиторий**

   ```sh
   git clone https://github.com/yincongcyincong/MuseBot.git
   cd MuseBot
   ```

2. **Установить зависимости**

   ```sh
    go mod tidy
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

Использовать docker

```sh
  docker pull jackyin0822/musebot:latest
  docker run -d -v /home/user/data:/app/data -e TELEGRAM_BOT_TOKEN="telegram-bot-token" -e DEEPSEEK_TOKEN="deepseek-auth-token" -p 36060:36060 -p 18080:18080 --name my-telegram-bot  jackyin0822/musebot:latest
```

```sh
 ALIYUN:
 docker pull crpi-i1dsvpjijxpgjgbv.cn-hangzhou.personal.cr.aliyuncs.com/jackyin0822/musebot:latest
```

команда: [документация](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/param_conf.md)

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

### DEEPSEEK\_TYPE

deepseek: напрямую использовать сервис deepseek. но он не очень стабилен
others: см. [документацию](https://www.volcengine.com/docs/82379/1463946)

### DB\_TYPE

поддержка sqlite3 или mysql

### DB\_CONF

если DB\_TYPE — sqlite3, укажите путь к файлу, например `./data/telegram_bot.db`
если DB\_TYPE — mysql, укажите ссылку на mysql, например
`root:admin@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local`, база данных должна быть создана.

### LANG

выберите язык для бота: Английский (`en`), Китайский (`zh`), Русский (`ru`).

### Другая конфигурация

[deepseek\_conf](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/deepseekconf.md)
[photo\_conf](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/photoconf.md)
[video\_conf](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/videoconf.md)
[audio\_conf](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/audioconf.md)

## Команды

### /clear

Очистить всю историю вашего общения с deepseek. Эта история используется для помощи deepseek в понимании контекста.

### /retry

Повторить последний вопрос.

### /txt\_type /photo\_type /video\_type /rec\_type

Выбрать тип модели для текста/фото/видео/распознавания.

### /txt\_model /img\_model /video\_model /rec\_model

Выбрать модель для текста/фото/видео/распознавания.

### /mode

Показать текущий тип и модель.

### /state

Рассчитать использование токенов одним пользователем.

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
     docker run -d -v /home/user/xxx/data:/app/data \
       -e TELEGRAM_BOT_TOKEN="telegram-bot-token" \
       -e DEEPSEEK_TOKEN="deepseek-auth-token" \
       -p 36060:36060 -p 18080:18080 \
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

4. **Первый вход в админку**
   При первом запуске создаётся аккаунт по умолчанию `admin` / `admin`. После
   входа админ-панель предложит сменить пароль (можно нажать «Позже», но лучше
   сменить пароль сразу).
   Войдите на `http://<host>:18080` (см.
   [документацию](https://github.com/yincongcyincong/MuseBot/blob/main/static/doc/admin.md)).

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
| `tinyfish` | [TinyFish Search](https://docs.tinyfish.ai/tinysearch/api/search) | Обязательный `TINYFISH_API_KEY` |
| `webrouter` | [WebRouter CLI](https://docs.webrouter.net/cli) для поиска и чтения страниц | Не нужен |
| `disabled` | Отключить встроенный поиск, сохранив пользовательские серверы MCP | — |

Чтобы использовать Outcrawl, задайте переменные перед запуском MuseBot.

```bash
export WEB_SEARCH_PROVIDER=outcrawl
export OUTCRAWL_API_KEY="your-api-key"
```

Переменная `WEB_SEARCH_PROVIDER` имеет приоритет над сохранённым значением `tools.web_search_provider`. При первой установке можно передать `-web_search_provider=outcrawl`. Только `default` переключается на другой сервис. Остальные возвращают ошибку при отсутствии обязательного ключа или сбое API.

- В Parallel все агенты и повторные запросы одного запуска `/task` или `/mcp` используют общий анонимный идентификатор сеанса. Сервис ограничивает анонимные запросы.
- Без ключа Keenable ограничивает запросы по IP и [записывает запрос, IP-адрес и User-Agent](https://docs.keenable.ai/authentication#try-it-without-a-key).
- SearchApi возвращает результаты Google без изменений. Некоторые ссылки в результатах ведут через переадресацию Google (`https://www.google.com/goto?url=...`) и открывают страницу источника в браузере; если SearchApi сообщает домен источника, он указан в конце заголовка.
- Запросы к TinyFish передают `X-TF-Client-Name: musebot`, чтобы TinyFish видел трафик из MuseBot.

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
