# Практична робота №8
## Асинхронна обробка черг та роздача потокового медіа HLS

**Виконав:** студент групи КН-41 Феделеш Андрій

### 1. Мета роботи

Опанувати принципи побудови асинхронних клієнт-серверних архітектур на основі брокера повідомлень RabbitMQ за протоколом AMQP 0-9-1. Навчитися реалізовувати Producer та Worker, організовувати пул горутин, використовувати ручне підтвердження повідомлень і механізм QoS Prefetch. Ознайомитися з генерацією потокового відео у форматі HLS за допомогою FFmpeg та його роздачею через HTTP-сервер.

### 2. Використані технології

- **Go** — реалізація Producer, Worker та HTTP-сервера.
- **RabbitMQ** — брокер повідомлень.
- **AMQP 0-9-1** — протокол обміну повідомленнями.
- **Docker Compose** — розгортання RabbitMQ.
- **FFmpeg** — генерація HLS-потоку.
- **HLS** — формат потокового відео.
- **HTTP** — роздача плейлиста та відеосегментів.

### 3. Структура проєкту

```text
pr8-go-rabbitmq-hls-media-pipeline/
│
├── cmd/
│   ├── producer/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── server/
│       └── main.go
│
├── model/
│   └── video_task.go
│
├── hls/
│   ├── playlist.m3u8
│   ├── segment_000.ts
│   └── segment_001.ts
│
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

### 4. Реалізація роботи

**Producer**

Producer підключається до RabbitMQ, створює чергу `video_tasks` та формує завдання на обробку відео. Кожне завдання містить унікальний UUID, назву файлу, роздільну здатність і час створення. Дані серіалізуються у JSON та надсилаються до черги з використанням постійного режиму доставки.

**Worker**

Worker отримує повідомлення з RabbitMQ та обробляє їх за допомогою пулу з трьох горутин. Для контролю кількості повідомлень використовується QoS Prefetch зі значенням 3. Підтвердження успішної обробки виконується вручну через ACK. Для некоректних повідомлень використовується NACK. Також реалізовано коректне завершення роботи Worker Pool після отримання сигналу зупинки.

**HLS-генерація**

За допомогою FFmpeg у Docker створено тестове відео тривалістю 15 секунд. Відео закодовано у форматі H.264, аудіо — AAC. Результат розділено на два транспортні сегменти `.ts`, а інформацію про них збережено у плейлисті `playlist.m3u8`.

**HTTP-сервер**

Реалізовано HTTP-сервер на порту 8080 для роздачі HLS-файлів. Налаштовано правильні MIME-типи для плейлиста та відеосегментів, підтримку CORS і методів GET, HEAD та OPTIONS.

### 5. Запуск проєкту

Запуск RabbitMQ:

```powershell
docker compose up -d
```

Запуск Producer:

```powershell
go run ./cmd/producer
```

Запуск Worker:

```powershell
go run ./cmd/worker
```

Генерація HLS через Docker:

```powershell
docker run --rm -v "${PWD}/hls:/out" jrottenberg/ffmpeg -f lavfi -i "testsrc=duration=15:size=640x360:rate=25" -f lavfi -i "sine=frequency=1000:duration=15" -c:v libx264 -pix_fmt yuv420p -c:a aac -f hls -hls_time 3 -hls_list_size 0 -hls_segment_filename "/out/segment_%03d.ts" "/out/playlist.m3u8"
```

Запуск HTTP-сервера:

```powershell
go run ./cmd/server
```

Перевірка доступності плейлиста:

```powershell
curl.exe -I http://localhost:8080/hls/playlist.m3u8
```

Перевірка відеосегмента:

```powershell
curl.exe -I http://localhost:8080/hls/segment_000.ts
```

### 6. Результати виконання та скриншоти

У ході виконання практичної роботи було реалізовано асинхронну обробку завдань через RabbitMQ та HTTP-роздачу потокового відео HLS.

Перевірено створення черги, надсилання повідомлень Producer, отримання та підтвердження завдань Worker, роботу пулу горутин, генерацію HLS-плейлиста та сегментів, а також доступність файлів через HTTP.

Запущений RabbitMQ у Docker та вебпанель керування.

<img width="1205" height="748" alt="зображення" src="https://github.com/user-attachments/assets/e34a2226-3da8-4ea3-b68a-01d01d344e6b" />

Успішне надсилання завдання компонентом Producer.

<img width="617" height="49" alt="зображення" src="https://github.com/user-attachments/assets/df5844ad-6799-4e41-a8d2-3fa4d72ae1bd" />

Отримання та обробка завдання компонентом Worker.

<img width="598" height="40" alt="зображення" src="https://github.com/user-attachments/assets/53e14adf-2335-4d26-a008-97a15db6c54a" />

Вміст каталогу `hls` із плейлистом та сегментами.

<img width="593" height="198" alt="зображення" src="https://github.com/user-attachments/assets/dbac181e-cbd6-48a2-8f97-5a90dbf86ef7" />

Перевірка HTTP-відповіді для `playlist.m3u8`.

<img width="785" height="190" alt="зображення" src="https://github.com/user-attachments/assets/abb50ad5-0b11-456c-823e-7387849e4626" />

Перевірка HTTP-відповіді для `segment_000.ts` та декодування HLS-потоку.

<img width="780" height="184" alt="зображення" src="https://github.com/user-attachments/assets/c413ab32-befc-46a5-b988-dbb35af64b4d" />

### 7. Висновок

Під час виконання практичної роботи було реалізовано асинхронну систему обробки завдань на основі RabbitMQ та мови програмування Go.
