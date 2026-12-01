
# Library Management API

## 1. Описание проекта

REST API для управления библиотекой на языке Go. Реализованы CRUD-операции для книг и читателей, поиск, выдача и возврат книг, получение статистики.

Данные хранятся в оперативной памяти с использованием map. Проект написан без базы данных и сторонних фреймворков.

## 2. Запуск проекта

Версия Go: 1.27.4

```bash
git clone https://github.com/nynforeva/library-management-api.git
cd library-management-api
go run ./cmd/server
```

Адрес сервера: http://localhost:8080

## 3. Архитектура проекта

```mermaid
flowchart TD
    A[Postman] --> B[HTTP Server]
    B --> C[Middleware]
    C --> D[Router]
    D --> E[Handlers]
    E --> F[Services]
    F --> G[Storage]
```

| Пакет | Назначение |
|---|---|
| cmd/server | Запуск сервера |
| models | Модели Book, Reader, Loan |
| handlers | Обработка запросов |
| services | Бизнес-логика и статистика |
| storage | Хранение данных |
| middleware | Логирование |
| response | JSON-ответы |
| router | Маршрутизация |

## 4. REST API Endpoints

| № | Метод | Endpoint | Описание |
|---|---|---|---|
| 1 | GET | /api/books | Все книги |
| 2 | GET | /api/books/{id} | Книга по ID |
| 3 | POST | /api/books | Добавление книги |
| 4 | PUT | /api/books/{id} | Изменение книги |
| 5 | DELETE | /api/books/{id} | Удаление книги |
| 6 | GET | /api/books/search | Поиск книг |
| 7 | GET | /api/readers | Все читатели |
| 8 | GET | /api/readers/{id} | Читатель по ID |
| 9 | POST | /api/readers | Регистрация |
| 10 | PUT | /api/readers/{id} | Изменение читателя |
| 11 | DELETE | /api/readers/{id} | Удаление читателя |
| 12 | GET | /api/readers/{id}/loans | История выдач |
| 13 | GET | /api/readers/search | Поиск по имени |
| 14 | GET | /api/loans | Все выдачи |
| 15 | GET | /api/loans/{id} | Выдача по ID |
| 16 | POST | /api/loans | Выдача книги |
| 17 | PUT | /api/loans/{id}/return | Возврат книги |
| 18 | GET | /api/loans/active | Активные выдачи |
| 19 | GET | /api/statistics | Статистика |

## 5. Примеры JSON-запросов и ответов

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

Ответ:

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

POST /api/readers

```json
{
    "firstName": "Алиса",
    "lastName": "Воронцова",
    "email": "alisa@example.com",
    "age": 21,
    "isActive": true
}
```

POST /api/loans

```json
{
    "bookId": 1,
    "readerId": 1
}
```

Ответ при отсутствии доступных экземпляров:

```json
{
    "statusCode": 409,
    "isSuccess": false,
    "result": null,
    "errorCode": "BOOK_NOT_AVAILABLE",
    "errorMessage": "Нет доступных экземпляров книги"
}
```

## 6. Использование конструкций Go

| Механизм | Применение |
|---|---|
| map[int]Book | Хранение книг в memory.go |
| map[int]Reader | Хранение читателей |
| map[int]Loan | Хранение выдач |
| []Book | Списки книг и результаты поиска |
| [12]int | Статистика по месяцам в statistics_service.go |
| Функции | CreateBook, BorrowBook, ReturnBook, GetStatistics и другие |
| Указатели | Изменение AvailableCopies через *Book в loan_service.go |
| error | Обработка ошибок через APIError |
| float64 | Расчёт процента доступности книг |
| http.ServeMux | Маршрутизация в router.go |
| Middleware | Логирование запросов в logging.go |
| sync.RWMutex | Защита конкурентного доступа |
| encoding/json | Обработка JSON |

Реализовано более 10 собственных функций без учёта HTTP-обработчиков.

## 7. Результаты тестирования Postman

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
| 13 | История выдач | 200 | 200 |
| 14 | Получение статистики | 200 | 200 |
| 15 | Некорректный JSON или поля | 400 | 400 |

## 8. Автоматизированное тестирование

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

Выполнено 8 тестов с использованием testing, включая 2 HTTP-теста через net/http/httptest.

```bash
go build ./...
go vet ./...
go test ./...
```

Все обязательные проверки прошли успешно.

## 9. Итоги выполнения проекта

1. Реализованы все 19 REST API endpoints
2. Реализованы все 8 обязательных бизнес-правил
3. Все 15 сценариев тестирования через Postman успешно выполнены, полученные HTTP-статусы соответствуют ожидаемым
4. Реализованы все обязательные показатели статистики библиотеки
5. Использованы массивы, срезы, карты, функции, указатели и обработка ошибок
6. Реализована защита конкурентного доступа через sync.RWMutex
7. Настроены маршрутизация, middleware и логирование HTTP-запросов
8. Все 8 автоматизированных тестов успешно пройдены, включая 2 теста HTTP-обработчиков
9. Команды go build ./..., go vet ./... и go test ./... выполнены без ошибок
10. Сервер успешно запускается командой go run ./cmd/server

## 10. Вывод

В ходе выполнения задания был разработан полноценный REST API для управления библиотекой на языке Go.

Все обязательные функциональные и технические требования реализованы. Результаты тестирования соответствуют ожидаемым. Приложение успешно компилируется, запускается и проходит автоматизированное тестирование.

Дополнительно реализованы поиск читателей по имени, расчёт процента доступности книг, тестирование конкурентного доступа и просроченных выдач.

Проект завершён и готов к защите.
