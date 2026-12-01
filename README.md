
# Library Management API

REST API для управления библиотекой на языке Go.

Проект разработан с использованием стандартной библиотеки Go без базы данных и сторонних веб-фреймворков. Данные хранятся в оперативной памяти.

## Функциональность

- CRUD-операции для книг и читателей.
- Поиск книг по названию, автору, жанру и году.
- Поиск читателей по имени.
- Проверка уникальности Email.
- Выдача и возврат книг.
- Контроль доступности экземпляров.
- Получение истории выдач.
- Расчёт статистики библиотеки.

## Запуск проекта

Требуется Go 1.27.4 или совместимая более новая версия.

```bash
git clone https://github.com/nynforeva/library-management-api.git
cd library-management-api
go run ./cmd/server
```

Адрес сервера: http://localhost:8080

Проверка работоспособности: http://localhost:8080/api/books

## Архитектура проекта

```text
library-management-api/
├── cmd/server/
├── internal/
│   ├── models/
│   ├── handlers/
│   ├── services/
│   ├── storage/
│   ├── middleware/
│   ├── response/
│   └── router/
├── go.mod
└── README.md
```

| Компонент | Назначение |
|---|---|
| cmd/server | Запуск HTTP-сервера |
| models | Модели Book, Reader, Loan |
| handlers | Обработка HTTP-запросов |
| services | Бизнес-логика и статистика |
| storage | Хранение данных |
| middleware | Логирование запросов |
| response | Формирование JSON-ответов |
| router | Маршрутизация |

## REST API Endpoints

Реализовано 19 endpoints.

| Метод | Endpoint | Описание |
|---|---|---|
| GET | /api/books | Все книги |
| GET | /api/books/{id} | Книга по ID |
| POST | /api/books | Создание книги |
| PUT | /api/books/{id} | Обновление книги |
| DELETE | /api/books/{id} | Удаление книги |
| GET | /api/books/search | Поиск книг |
| GET | /api/readers | Все читатели |
| GET | /api/readers/{id} | Читатель по ID |
| POST | /api/readers | Регистрация читателя |
| PUT | /api/readers/{id} | Обновление читателя |
| DELETE | /api/readers/{id} | Удаление читателя |
| GET | /api/readers/{id}/loans | История выдач |
| GET | /api/readers/search | Поиск читателей |
| GET | /api/loans | Все выдачи |
| GET | /api/loans/{id} | Выдача по ID |
| POST | /api/loans | Выдача книги |
| PUT | /api/loans/{id}/return | Возврат книги |
| GET | /api/loans/active | Активные выдачи |
| GET | /api/statistics | Статистика библиотеки |

## Примеры запросов и ответов

### Создание книги

POST /api/books

```json
{
    "title": "Мастер и Маргарита",
    "author": "Михаил Булгаков",
    "year": 1967,
    "genre": "Мистика",
    "totalCopies": 1
}
```

Ответ: 201 Created

```json
{
    "statusCode": 201,
    "isSuccess": true,
    "result": {
        "id": 1,
        "title": "Мастер и Маргарита",
        "author": "Михаил Булгаков",
        "year": 1967,
        "genre": "Мистика",
        "totalCopies": 1,
        "availableCopies": 1
    },
    "errorCode": null,
    "errorMessage": null
}
```

### Регистрация читателя

POST /api/readers

```json
{
    "firstName": "Алиса",
    "lastName": "Воронцова",
    "email": "alisa.vorontsova@example.com",
    "age": 21,
    "isActive": true
}
```

### Выдача книги

POST /api/loans

```json
{
    "bookId": 1,
    "readerId": 1
}
```

### Поиск и возврат

```text
GET /api/books/search?author=Булгаков
GET /api/readers/search?name=Алиса
PUT /api/loans/1/return
```

### Пример ошибки

```json
{
    "statusCode": 409,
    "isSuccess": false,
    "result": null,
    "errorCode": "BOOK_NOT_AVAILABLE",
    "errorMessage": "Нет доступных экземпляров книги"
}
```

## Бизнес-правила

- Книга и читатель должны существовать.
- Читатель должен быть активным.
- Книга должна иметь доступные экземпляры.
- При выдаче количество доступных экземпляров уменьшается.
- При возврате количество доступных экземпляров увеличивается.
- Повторный возврат запрещён.
- Максимум пять активных выдач на читателя.
- Удаление книг и читателей с активными выдачами запрещено.

Срок выдачи книги составляет 14 дней.

## Использование конструкций Go

| Конструкция | Реализация |
|---|---|
| int, string, bool | Модели данных |
| float64 | Процент доступности книг |
| struct | Book, Reader, Loan, Statistics |
| if, else, switch | Валидация и обработка HTTP-методов |
| for | Поиск, фильтрация и статистика |
| map | Хранение книг, читателей и выдач в memory.go |
| Срезы | Формирование списков и результатов поиска |
| Массив [12]int | Статистика выдач по месяцам в statistics_service.go |
| Функции | Более 10 собственных функций бизнес-логики |
| Указатели | Изменение количества экземпляров через *Book, валидация моделей |
| error | Обработка ошибок через APIError |
| const | Лимит выдач и срок возврата |
| http.ServeMux | Маршрутизация в router.go |
| Middleware | Логирование в logging.go |
| sync.RWMutex | Защита конкурентного доступа к данным |
| encoding/json | Обработка JSON |

## Результаты тестирования Postman

| № | Сценарий | Ожидалось | Получено |
|---|---|---|---|
| 1 | Получение списка книг | 200 | 200 |
| 2 | Создание книги | 201 | 201 |
| 3 | Получение книги по ID | 200 | 200 |
| 4 | Обновление книги | 200 | 200 |
| 5 | Поиск по автору | 200 | 200 |
| 6 | Создание читателя | 201 | 201 |
| 7 | Повторная регистрация Email | 409 | 409 |
| 8 | Выдача доступной книги | 201 | 201 |
| 9 | Выдача недоступной книги | 409 | 409 |
| 10 | Несуществующий читатель | 404 | 404 |
| 11 | Возврат книги | 200 | 200 |
| 12 | Повторный возврат | 409 | 409 |
| 13 | История выдач читателя | 200 | 200 |
| 14 | Получение статистики | 200 | 200 |
| 15 | Некорректные данные | 400 | 400 |

По результатам ручного тестирования все 15 обязательных сценариев соответствуют ожидаемым HTTP-статусам.

## Автоматизированное тестирование

| Тест | Результат |
|---|---|
| TestDuplicateEmail | PASS |
| TestBorrowAndReturn | PASS |
| TestInactiveReader | PASS |
| TestLoanLimit | PASS |
| TestOverdueStatistics | PASS |
| TestConcurrentBorrow | PASS |
| TestBooksHTTP | PASS |
| TestHTTPErrorResponses | PASS |

Реализовано 8 автоматизированных тестов, включая 2 HTTP-теста с использованием net/http/httptest.

```bash
go build ./...
go vet ./...
go test ./...
```

Все обязательные проверки успешно пройдены.
