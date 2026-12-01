
## 1. Описание проекта
В ходе выполнения задания был разработан веб-сервис для управления библиотекой на языке Go. Реализованы 19 REST API endpoints, CRUD-операции, бизнес-правила, статистика, маршрутизация, обработка ошибок и защита конкурентного доступа.

Работоспособность проекта проверена через Postman и автоматизированные тесты. Данные хранятся в оперативной памяти и удаляются после остановки сервера.

В проекте реализованы CRUD-операции для книг и читателей, поиск, выдача и возврат книг, проверка бизнес-правил и получение статистики.

## 2. Запуск проекта

Версия Go: 1.27.4

```bash
git clone https://github.com/nynforeva/library-management-api.git
cd library-management-api
go run ./cmd/server
```

Сервер запускается на порту 8080.

Адрес для проверки: http://localhost:8080/api/books

## 3. Архитектура проекта

```mermaid
flowchart TD
    A[HTTP Client / Postman] --> B[Go HTTP Server]
    B --> C[Middleware]
    C --> D[Router]
    D --> E[Handlers]
    E --> F[Services]
    F --> G[Books]
    F --> H[Readers]
    F --> I[Loans]
    G --> J[In-memory storage]
    H --> J
    I --> J
```

### Структура проекта

```text
library-management-api/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── models/
│   │   ├── book.go
│   │   ├── reader.go
│   │   └── loan.go
│   ├── handlers/
│   │   ├── handler.go
│   │   ├── book_handler.go
│   │   ├── reader_handler.go
│   │   ├── loan_handler.go
│   │   └── statistics_handler.go
│   ├── services/
│   │   ├── book_service.go
│   │   ├── reader_service.go
│   │   ├── loan_service.go
│   │   ├── statistics_service.go
│   │   └── service_test.go
│   ├── storage/
│   │   └── memory.go
│   ├── middleware/
│   │   └── logging.go
│   ├── response/
│   │   └── response.go
│   └── router/
│       ├── router.go
│       └── router_test.go
├── go.mod
└── README.md
```

| Пакет | Назначение |
|---|---|
| models | Структуры данных |
| handlers | Обработка HTTP-запросов |
| services | Бизнес-логика |
| storage | Хранение данных |
| middleware | Логирование запросов |
| response | Формирование JSON-ответов |
| router | Маршрутизация |

## 4. Модели данных

### 4.1. Book

| Поле | Тип Go | Назначение |
|---|---|---|
| ID | int | Идентификатор книги |
| Title | string | Название |
| Author | string | Автор |
| Year | int | Год издания |
| Genre | string | Жанр |
| TotalCopies | int | Общее количество экземпляров |
| AvailableCopies | int | Доступные экземпляры |

### 4.2. Reader

| Поле | Тип Go | Назначение |
|---|---|---|
| ID | int | Идентификатор читателя |
| FirstName | string | Имя |
| LastName | string | Фамилия |
| Email | string | Электронная почта |
| Age | int | Возраст |
| IsActive | bool | Статус активности |

### 4.3. Loan

| Поле | Тип Go | Назначение |
|---|---|---|
| ID | int | Идентификатор выдачи |
| BookID | int | Идентификатор книги |
| ReaderID | int | Идентификатор читателя |
| BorrowedAt | time.Time | Дата выдачи |
| DueDate | time.Time | Срок возврата |
| ReturnedAt | *time.Time | Фактическая дата возврата |
| IsReturned | bool | Признак возврата |

## 5. Использование конструкций языка Go

| Механизм Go | Реализация в проекте |
|---|---|
| int, string, bool | Поля моделей данных |
| float64 | Расчёт процента доступности книг |
| struct | Book, Reader, Loan, Statistics |
| if, else, switch | Проверка условий и HTTP-методов |
| for | Поиск, фильтрация и расчёты |
| const | MaxActiveLoans и LoanPeriodDays |
| map[int]Book | Хранение книг в memory.go |
| map[int]Reader | Хранение читателей в memory.go |
| map[int]Loan | Хранение выдач в memory.go |
| []Book | Списки книг и результаты поиска |
| [12]int | Статистика выдач по месяцам |
| Функции | Валидация, CRUD, поиск и статистика |
| Указатели | Изменение объектов через *Book и *Reader |
| Несколько возвращаемых значений | GetBook возвращает (*models.Book, error) |
| error | Обработка ошибок через APIError |
| net/http | Создание HTTP-сервера |
| encoding/json | Обработка JSON |
| http.ServeMux | Маршрутизация в router.go |
| sync.RWMutex | Защита общих карт в memory.go |
| Middleware | Логирование в logging.go |

В проекте реализовано более 10 собственных функций, не считая HTTP-обработчиков.

Примеры функций: ValidateBook, ValidateReader, CreateBook, UpdateBook, DeleteBook, SearchBooks, CreateReader, BorrowBook, ReturnBook, CountActiveLoans, CalculateAvailability, GetStatistics.

Для изменения количества доступных экземпляров используются указатели:

```go
func DecreaseAvailableCopies(book *models.Book) {
    book.AvailableCopies--
}

func IncreaseAvailableCopies(book *models.Book) {
    book.AvailableCopies++
}
```

Для конкурентного доступа используются RLock и RUnlock при чтении, Lock и Unlock при записи.

Middleware записывает HTTP-метод, адрес запроса, статус ответа и время обработки.

## 6. REST API Endpoints

Всего реализовано 19 endpoints.

### 6.1. Books

| Метод | Endpoint | Описание |
|---|---|---|
| GET | /api/books | Получение всех книг |
| GET | /api/books/{id} | Получение книги |
| POST | /api/books | Добавление книги |
| PUT | /api/books/{id} | Обновление книги |
| DELETE | /api/books/{id} | Удаление книги |
| GET | /api/books/search | Фильтрация книг |

### 6.2. Readers

| Метод | Endpoint | Описание |
|---|---|---|
| GET | /api/readers | Получение всех читателей |
| GET | /api/readers/{id} | Получение читателя |
| POST | /api/readers | Регистрация читателя |
| PUT | /api/readers/{id} | Обновление читателя |
| DELETE | /api/readers/{id} | Удаление читателя |
| GET | /api/readers/{id}/loans | История выдач |
| GET | /api/readers/search | Поиск по имени |

### 6.3. Loans и Statistics

| Метод | Endpoint | Описание |
|---|---|---|
| GET | /api/loans | Получение всех выдач |
| GET | /api/loans/{id} | Получение выдачи |
| POST | /api/loans | Выдача книги |
| PUT | /api/loans/{id}/return | Возврат книги |
| GET | /api/loans/active | Активные выдачи |
| GET | /api/statistics | Статистика библиотеки |

Пример использования path-параметра:

```text
GET /api/books/1
```

Пример использования query-параметров:

```text
GET /api/books/search?author=Булгаков
GET /api/books/search?genre=Фантастика&year=1972
GET /api/readers/search?name=Алиса
```

## 7. Бизнес-правила

1. Нельзя выдать несуществующую книгу
2. Нельзя выдать книгу несуществующему или неактивному читателю
3. Нельзя выдать книгу при отсутствии доступных экземпляров
4. При выдаче количество доступных экземпляров уменьшается на единицу
5. При возврате количество доступных экземпляров увеличивается на единицу
6. Повторный возврат книги запрещён
7. Читатель может иметь не более пяти активных выдач
8. Нельзя удалить книгу или читателя при наличии активных выдач

Дополнительно реализована проверка уникальности Email, обязательных полей, возраста, года издания и количества экземпляров.

Срок выдачи книги составляет 14 дней.

## 8. HTTP-ответы

| HTTP-код | Ситуация |
|---|---|
| 200 OK | Успешное получение или изменение |
| 201 Created | Успешное создание |
| 400 Bad Request | Некорректные данные |
| 404 Not Found | Ресурс или маршрут не существует |
| 405 Method Not Allowed | Неподдерживаемый HTTP-метод |
| 409 Conflict | Нарушение бизнес-правила |
| 500 Internal Server Error | Непредвиденная ошибка |

Все ответы возвращаются в едином JSON-формате.

### 8.1. Создание книги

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

Пример ответа:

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

### 8.2. Создание читателя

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

### 8.3. Выдача книги

POST /api/loans

```json
{
    "bookId": 1,
    "readerId": 1
}
```

### 8.4. Возврат книги

PUT /api/loans/1/return

### 8.5. Пример ответа при ошибке

```json
{
    "statusCode": 409,
    "isSuccess": false,
    "result": null,
    "errorCode": "BOOK_NOT_AVAILABLE",
    "errorMessage": "Нет доступных экземпляров книги"
}
```

## 9. Статистика библиотеки

GET /api/statistics

Статистика рассчитывается динамически в statistics_service.go на основании данных приложения.

| Показатель | Результат при тестировании |
|---|---|
| Общее количество книг | 4 |
| Общее количество экземпляров | 10 |
| Доступные экземпляры | 10 |
| Зарегистрированные читатели | 1 |
| Активные выдачи | 0 |
| Просроченные выдачи | 0 |
| Процент доступности | 100% |
| Самая популярная книга | Мастер и Маргарита |
| Количество выдач за декабрь | 1 |

Для определения трёх наиболее популярных книг используется сортировка по количеству выдач. Количество выдач по месяцам хранится в массиве [12]int.

## 10. Результаты тестирования через Postman

| № | Сценарий | Ожидалось | Получено |
|---|---|---|---|
| 1 | Получение списка книг | 200 | 200 |
| 2 | Создание книги | 201 | 201 |
| 3 | Получение книги по ID | 200 | 200 |
| 4 | Обновление книги | 200 | 200 |
| 5 | Поиск книг по автору | 200 | 200 |
| 6 | Создание читателя | 201 | 201 |
| 7 | Повторная регистрация Email | 409 | 409 |
| 8 | Выдача доступной книги | 201 | 201 |
| 9 | Выдача книги без доступных экземпляров | 409 | 409 |
| 10 | Выдача несуществующему читателю | 404 | 404 |
| 11 | Возврат книги | 200 | 200 |
| 12 | Повторный возврат | 409 | 409 |
| 13 | Получение истории выдач | 200 | 200 |
| 14 | Получение статистики | 200 | 200 |
| 15 | Некорректный JSON или обязательные поля | 400 | 400 |

Все 15 обязательных сценариев соответствуют ожидаемым результатам.

## 11. Автоматизированное тестирование

Тестирование выполнено с использованием пакетов testing и net/http/httptest.

| Название теста | Назначение | Результат |
|---|---|---|
| TestDuplicateEmail | Уникальность Email | PASS |
| TestBorrowAndReturn | Выдача и возврат книг, ограничения удаления | PASS |
| TestInactiveReader | Проверка активности читателя и существования ресурсов | PASS |
| TestLoanLimit | Ограничение пяти выдач | PASS |
| TestOverdueStatistics | Статистика и просроченные выдачи | PASS |
| TestConcurrentBorrow | Конкурентный доступ | PASS |
| TestBooksHTTP | Создание и получение книги через HTTP | PASS |
| TestHTTPErrorResponses | Обработка HTTP-ошибок | PASS |

Всего выполнено 8 автоматизированных тестов, включая 2 теста HTTP-обработчиков.

### Проверка проекта

```bash
go build ./...
go vet ./...
go test ./...
```

| Команда | Результат |
|---|---|
| go run ./cmd/server | Сервер успешно запущен |
| go build ./... | Ошибок нет |
| go vet ./... | Ошибок нет |
| go test ./... | Все тесты пройдены |
