# Device Registry API

Практична робота № 4  
**Тема:** Побудова REST API з використанням маршрутизатора Chi

**Виконав:** Тарновський Артур  
**Група:** КН-41

## Мета роботи

Розробити REST API для керування мережевими пристроями за допомогою мови Go та маршрутизатора Chi. Реалізувати основні CRUD-операції, багаторівневу архітектуру та потокобезпечне зберігання даних.

## Використані технології

- Go 1.22+
- Chi Router (`github.com/go-chi/chi/v5`)
- `net/http`
- `sync.RWMutex`
- JSON

## Структура проєкту

```text
pr4-go-chi-device-registry/
├── internal/
│   ├── domain/
│   │   └── device.go
│   ├── handler/
│   │   └── device_handler.go
│   └── repository/
│       └── device_repository.go
├── go.mod
├── go.sum
└── main.go
```

## Модель пристрою

Кожен пристрій містить такі поля:

- `id` — унікальний ідентифікатор;
- `name` — назва пристрою;
- `ip_address` — IP-адреса;
- `type` — тип пристрою;
- `status` — стан пристрою (`online` або `offline`);
- `updated_at` — час останнього оновлення.

## Реалізовані HTTP-маршрути

| Метод | Маршрут | Призначення |
|---|---|---|
| GET | `/api/v1/devices/` | Отримання всіх пристроїв |
| POST | `/api/v1/devices/` | Створення пристрою |
| GET | `/api/v1/devices/{id}/` | Отримання пристрою за ID |
| PUT | `/api/v1/devices/{id}/` | Оновлення пристрою |
| DELETE | `/api/v1/devices/{id}/` | Видалення пристрою |

## Архітектура

Проєкт має три основні рівні:

1. **Domain** — описує структуру мережевого пристрою.
2. **Repository** — відповідає за зберігання та отримання даних. Для потокобезпечності використовується `sync.RWMutex`.
3. **Handler** — обробляє HTTP-запити, перевіряє вхідні дані та формує JSON-відповіді.

Для маршрутизації використовується Chi Router. Middleware журналювання фіксує HTTP-метод, шлях, тривалість запиту та адресу клієнта.

## Запуск проєкту

Переконатися, що встановлено Go 1.22 або новішої версії.

Встановити залежності:

```powershell
go mod tidy
```

Запустити сервер:

```powershell
go run .
```

Сервер запускається на порту `8080`.

## Приклад створення пристрою

POST-запит:

```json
{
  "name": "Main Router",
  "ip_address": "192.168.1.1",
  "type": "router",
  "status": "online"
}
```

## Результати виконання

Під час тестування API успішно виконано такі операції:

1. **Запуск HTTP-сервера** — сервер запущено на порту `8080`.

<img width="446" height="102" alt="image" src="https://github.com/user-attachments/assets/41ca433c-1b7f-485c-bb6d-a88a91589dfe" />


2. **Створення пристрою (POST)** — створено пристрій `Main Router` з автоматично згенерованим ID.

<img width="1174" height="147" alt="image" src="https://github.com/user-attachments/assets/03ae0a4d-d9ab-47cb-b4cf-22fde8b7b765" />


3. **Отримання пристроїв (GET)** — отримано список пристроїв із репозиторію.

<img width="1101" height="139" alt="image" src="https://github.com/user-attachments/assets/c4e2d9b6-556f-4e54-b09e-2af43f29f7fc" />


4. **Оновлення пристрою (PUT)** — змінено назву, IP-адресу та статус пристрою.

<img width="1178" height="168" alt="image" src="https://github.com/user-attachments/assets/0d5f0c57-c62f-4fd0-ad59-d7be9f52a0a6" />


5. **Видалення пристрою (DELETE)** — пристрій успішно видалено, сервер повернув статус `204 No Content`.

<img width="753" height="101" alt="image" src="https://github.com/user-attachments/assets/ff2dc377-55ba-413f-bab7-a5b1c31add41" />


6. **Перевірка відсутнього пристрою** — після видалення GET-запит повернув `404 Not Found`.

<img width="680" height="150" alt="image" src="https://github.com/user-attachments/assets/3a3fa623-608a-40d5-9ae4-0f0786f87174" />


7. **Журналювання запитів** — у консолі сервера зафіксовано HTTP-методи, шляхи, тривалість запитів та адреси клієнтів.

<img width="582" height="206" alt="image" src="https://github.com/user-attachments/assets/96294563-598f-4ab8-b9fb-185757822640" />


## Висновок

У ході практичної роботи розроблено REST API для керування мережевими пристроями з використанням мови Go та маршрутизатора Chi. Реалізовано шарувату архітектуру (`domain`, `repository`, `handler`), потокобезпечне сховище на базі `sync.RWMutex`, повний цикл CRUD-операцій і проміжний обробник журналювання HTTP-запитів.
