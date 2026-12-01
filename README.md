
# Library Management API

## 1. Описание проекта

В рамках задания я разработала REST API для управления библиотекой на языке Go. Реализовала управление книгами и читателями, поиск, выдачу и возврат книг, проверку бизнес-правил и получение статистики.

Все данные хранятся в оперативной памяти. База данных и сторонние фреймворки не используются.

## 2. Запуск проекта

Для разработки я использовала Go 1.27.4 и Visual Studio Code.

```bash
git clone https://github.com/nynforeva/library-management-api.git
cd library-management-api
go run ./cmd/server
```

Сервер работает по адресу http://localhost:8080

## 3. Архитектура проекта

Я разделила проект на отдельные пакеты, каждый из которых отвечает за определённую часть приложения.

| Пакет | Назначение |
|---|---|
| cmd/server | Запуск HTTP-сервера |
| models | Структуры Book, Reader и Loan |
| handlers | Обработка HTTP-запросов |
| services | Бизнес-логика и статистика |
| storage | Хранение данных |
| middleware | Логирование запросов |
| response | Формирование JSON-ответов |
| router | Маршрутизация |

```mermaid
flowchart TD
    A[HTTP Client] --> B[HTTP Server]
    B --> C[Middleware]
    C --> D[Router]
    D --> E[Handlers]
    E --> F[Services]
    F --> G[Storage]
```

## 4. REST API Endpoints

Я реализовала 19 endpoints для работы с книгами, читателями, выдачами и статистикой.

| Метод | Endpoint | Назначение |
|---|---|---|
| GET | /api/books | Все книги |
| GET | /api/books/{id} | Книга по ID |
| POST | /api/books | Добавление книги |
| PUT | /api/books/{id} | Изменение книги |
| DELETE | /api/books/{id} | Удаление книги |
| GET | /api/books/search | Поиск книг |
| GET | /api/readers | Все читатели |
| GET | /api/readers/{id} | Читатель по ID |
| POST | /api/readers | Регистрация читателя |
| PUT | /api/readers/{id} | Изменение читателя |
| DELETE | /api/readers/{id} | Удаление читателя |
| GET | /api/readers/{id}/loans | История выдач |
| GET | /api/readers/search | Поиск по имени |
| GET | /api/loans | Все выдачи |
| GET | /api/loans/{id} | Выдача по ID |
| POST | /api/loans | Выдача книги |
| PUT | /api/loans/{id}/return | Возврат книги |
| GET | /api/loans/active | Активные выдачи |
| GET | /api/statistics | Статистика |

## 5. Примеры JSON-запросов и ответов

Создание книги — POST /api/books

```json
{
    "title": "Мастер и Маргарита",
    "author": "Михаил Булгаков",
    "year": 1967,
    "genre": "Мистика",
    "totalCopies": 1
}
```

Ответ сервера:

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

Регистрация читателя — POST /api/readers

```json
{
    "firstName": "Алиса",
    "lastName": "Воронцова",
    "email": "alisa@example.com",
    "age": 21,
    "isActive": true
}
```

Выдача книги — POST /api/loans

```json
{
    "bookId": 1,
    "readerId": 1
}
```

Пример ответа при ошибке:

```json
{
    "statusCode": 409,
    "isSuccess": false,
    "result": null,
    "errorCode": "BOOK_NOT_AVAILABLE",
    "errorMessage": "Нет доступных экземпляров книги"
}
```

## 6. Использование конструкций языка Go

1. Массивы — в statistics_service.go я использовала массив MonthlyLoans типа [12]int для подсчёта количества выдач по месяцам

2. Срезы — в book_service.go я использовала []models.Book для формирования списка книг и результатов поиска в функциях GetBooks и SearchBooks

3. Карты — в memory.go я использовала map[int]models.Book, map[int]models.Reader и map[int]models.Loan для хранения объектов по ID

4. Функции — я реализовала более 10 собственных функций, включая ValidateBook, ValidateReader, CreateBook, SearchBooks, BorrowBook, ReturnBook и GetStatistics

5. Указатели — в loan_service.go я использовала *models.Book в функциях DecreaseAvailableCopies и IncreaseAvailableCopies для изменения количества доступных экземпляров. Указатель *time.Time используется для хранения даты возврата

6. Маршрутизация — в router.go я настроила маршруты через http.ServeMux. Использовала path-параметры (/api/books/1) и query-параметры (/api/books/search?author=Булгаков)

7. Middleware — в logging.go я реализовала логирование HTTP-метода, адреса запроса, статуса ответа и времени обработки

8. Конкурентный доступ — в memory.go я использовала sync.RWMutex для защиты общих карт при одновременных запросах

9. Обработка ошибок — я создала структуру APIError и единый формат JSON-ответов. Функции возвращают несколько значений, например (*models.Book, error)

## 7. Результаты тестирования

Я проверила работу приложения через Postman. Все 15 обязательных сценариев выполнены успешно.

| № | Сценарий | Ожидалось | Получено | Результат |
|---|---|---|---|---|
| 1 | Получение списка книг | 200 | 200 | PASS |
| 2 | Создание книги | 201 | 201 | PASS |
| 3 | Получение книги по ID | 200 | 200 | PASS |
| 4 | Обновление книги | 200 | 200 | PASS |
| 5 | Поиск книг по автору | 200 | 200 | PASS |
| 6 | Создание читателя | 201 | 201 | PASS |
| 7 | Повторная регистрация Email | 409 | 409 | PASS |
| 8 | Выдача доступной книги | 201 | 201 | PASS |
| 9 | Выдача недоступной книги | 409 | 409 | PASS |
| 10 | Выдача несуществующему читателю | 404 | 404 | PASS |
| 11 | Возврат книги | 200 | 200 | PASS |
| 12 | Повторный возврат | 409 | 409 | PASS |
| 13 | Получение истории выдач | 200 | 200 | PASS |
| 14 | Получение статистики | 200 | 200 | PASS |
| 15 | Некорректный JSON или поля | 400 | 400 | PASS |

## 8. Автоматизированные тесты

Я реализовала 8 автоматизированных тестов в service_test.go и router_test.go с использованием testing и net/http/httptest.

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

Все 8 тестов успешно пройдены, включая 2 теста HTTP-обработчиков.

Также я выполнила обязательные команды проверки проекта:

```bash
go build ./...
go vet ./...
go test ./...
```

Все команды выполнены без ошибок.

## 9. Вывод

В результате работы я реализовала все 19 endpoints, 8 обязательных бизнес-правил и динамический расчёт статистики.

Все 15 сценариев Postman и 8 автоматизированных тестов успешно пройдены. Приложение корректно запускается, обрабатывает запросы и возвращает ожидаемые HTTP-статусы.
