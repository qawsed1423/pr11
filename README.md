# Сделал: Крылов М А ЭФМО-02-26   
Запуск  
go run .\cmd\api
# Практическое занятие №11
Тема: Проектирование REST API (CRUD для заметок). Разработка структуры
# Примеры curl: 
curl -i -X POST http://localhost:8080/api/v1/notes -H "Content-Type: application/json" -d "{\"title\":\"Первая заметка\",\"content\":\"Это тест\"}"

HTTP/1.1 201 Created
Content-Type: application/json
Date: Wed, 23 Dec 2026 09:05:43 GMT
Content-Length: 127

{"ID":1,"Title":"Первая заметка","Content":"Это тест","CreatedAt":"0001-01-01T00:00:00Z","UpdatedAt":null}

curl -i http://localhost:8080/api/v1/notes

HTTP/1.1 200 OK
Content-Type: application/json
Date: Wed, 23 Dec 2026 09:05:49 GMT
Content-Length: 142

[{"ID":1,"Title":"Первая заметка","Content":"Это тест","CreatedAt":"2026-12-23T12:05:43.8945959+03:00","UpdatedAt":null}]

curl -i http://localhost:8080/api/v1/notes/1

HTTP/1.1 200 OK
Content-Type: application/json
Date: Wed, 23 Dec 2026 09:05:54 GMT
Content-Length: 140

{"ID":1,"Title":"Первая заметка","Content":"Это тест","CreatedAt":"2026-12-23T12:05:43.8945959+03:00","UpdatedAt":null}

curl -i -X PATCH http://localhost:8080/api/v1/notes/1 -H "Content-Type: application/json" -d "{\"title\":\"Обновлённая заметка\",\"content\":\"Новый текст\"}"

HTTP/1.1 200 OK
Content-Type: application/json
Date: Wed, 23 Dec 2026 09:06:20 GMT
Content-Length: 143

{"ID":1,"Title":"Обновлённая заметка","Content":"Новый текст","CreatedAt":"0001-01-01T00:00:00Z","UpdatedAt":null}

curl -i -X DELETE http://localhost:8080/api/v1/notes/1

HTTP/1.1 204 No Content
Date: Wed, 23 Dec 2026 09:06:28 GMT


curl -i http://localhost:8080/api/v1/notes/1

HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Wed, 23 Dec 2026 09:06:33 GMT
Content-Length: 10

Not found
