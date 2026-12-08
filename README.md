# TIC-TAC-TOE

Реализована классическая игра крестики-нолики, в которую можно играть одному или в компании друга, увы, пока только на localhost :D 

- Спроектировала **REST API со слоистой архитектурой** и внедрением зависимостей через **uber-fx**.
- Реализовала **JWT-аутентификацию с ротацией refresh-токенов** и защитой от их повторного использования.
- **Устранила гонку** при присоединении к игре атомарным условным UPDATE в PostgreSQL.
- Написала бота на **минимаксе**, который не проигрывает.
- Покрыла бизнес-логику **тестами** на 96%. 

### Запуск 
```bash
make
```

### Запуск тестов
```bash
make test
```

### Покрытие тестами
```bash
make gcov_report
```
### [Kонтракт по API](./api_requests/openapi.yaml), [примеры запросов из Bruno](./api_requests/TIC-TAC-TOE%20V5/)

## Контракт API
### 1. Регистрация новых пользователей
### POST /users
JSON в теле запроса: 
```json
{
  "login": "anna",
  "password": "12345"
}
```
#### Ограничения
- логин и пароль не могут быть пустыми
- логин уникален
### Ответ:
#### Успешно
Status code:
- 201 Created

JSON, представляющий созданного пользователя, в теле ответа:
```json
{
    "id": 1,
    "uuid": "7ef1857b-2fc3-4ae2-9a1a-9c85fc4971b9",
    "login": "anna",
    "createAt": "2026-10-28 15:10:24Z"
}
```

#### Ошибка
Status code:
- 400 Bad Request
- 409 Conflict
- 500 Internal Server Error

JSON, описание ошибки

### 2. Авторизация существующих пользователей

### POST /sessions
в Header логин и пароль в виде base64(login:password)
```
Key: Authorization Value: Basic YW5uYToxMjM0NQ==
```
#### Ограничения
- пользователь с таким логином ранее зарегистрирован

### Ответ:
#### Успешно
Status code:
- 200

JSON, тип авторизации, access и refresh токены пользователя в теле ответа:
```json
{
  "type": "Bearer",
  "accessToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOiIwMjc5Yzc4ZS1iMzAwLTQ1YzgtYmQ1Zi1lODgwY2QwNTIyYzYiLCJ0b2tlblZlcnNpb24iOjgsImV4cCI6MTc5NTc1MzkwOSwiaWF0IjoxNzk1NzUzMDA5fQ.X-iE1S8hZ63YXbV_ysu8ajpyOTyEU2X4Pcm86XRAGbI",
  "refreshToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOiIwMjc5Yzc4ZS1iMzAwLTQ1YzgtYmQ1Zi1lODgwY2QwNTIyYzYiLCJ0b2tlblZlcnNpb24iOjgsImV4cCI6MTc5NjM1NzgwOSwiaWF0IjoxNzk1NzUzMDA5fQ.jw-mN8tRc8rvV9QUoH2coW9WoooC6GKSXFSoWYi6MAI"
}
```

#### Ошибка
Status code:
- 400 Bad Request - не передан логин и пароль
- 401 Unauthorized - не верный логин или пароль
- 500 Internal Server Error

JSON, описание ошибки

### 3. Обновление refresh токена

### POST /auth/refresh

#### AUTH: refresh token -> Bearer token 

#### Ограничения
- refresh token ранее не использовался или не перевыпускался

### Ответ:
#### Успешно
Status code:
- 200 OK
JSON, представляющий информацию о типе токена и токины, в теле ответа

```json
{
  "type": "Bearer",
  "accessToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOiIwMjc5Yzc4ZS1iMzAwLTQ1YzgtYmQ1Zi1lODgwY2QwNTIyYzYiLCJ0b2tlblZlcnNpb24iOjksImV4cCI6MTc5NTc1NDQ1NywiaWF0IjoxNzk1NzUzNTU3fQ.mb6tTklpkZTmjpq4rCbkaEsKf3N1jOflIbZgklxPbG8",
  "refreshToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOiIwMjc5Yzc4ZS1iMzAwLTQ1YzgtYmQ1Zi1lODgwY2QwNTIyYzYiLCJ0b2tlblZlcnNpb24iOjksImV4cCI6MTc5NjM1ODM1NywiaWF0IjoxNzk1NzUzNTU3fQ.I4_-pwf94qfC02hJyVwdJF3PxMH0Ss9l-KncrpxG1sY"
}
```

Ошибка
Status code:
- 401 Unauthorized - нет токена, он невалиден или истек срок
- 500 Internal Server Error
JSON, описание ошибки

### 4. Обновление access токена

### POST /auth/access

#### AUTH: refresh token -> Bearer token 

#### Ограничения
- refresh token ранее не использовался или не перевыпускался

### Ответ:
#### Успешно
Status code:
- 200 OK
JSON, представляющий информацию о типе токена и токины, в теле ответа

```json
{
  "type": "Bearer",
  "accessToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOiIwMjc5Yzc4ZS1iMzAwLTQ1YzgtYmQ1Zi1lODgwY2QwNTIyYzYiLCJ0b2tlblZlcnNpb24iOjksImV4cCI6MTc5NTc1NDQ1NywiaWF0IjoxNzk1NzUzNTU3fQ.mb6tTklpkZTmjpq4rCbkaEsKf3N1jOflIbZgklxPbG8",
  "refreshToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOiIwMjc5Yzc4ZS1iMzAwLTQ1YzgtYmQ1Zi1lODgwY2QwNTIyYzYiLCJ0b2tlblZlcnNpb24iOjksImV4cCI6MTc5NjM1ODM1NywiaWF0IjoxNzk1NzUzNTU3fQ.I4_-pwf94qfC02hJyVwdJF3PxMH0Ss9l-KncrpxG1sY"
}
```

Ошибка
Status code:
- 401 Unauthorized - нет токена, он невалиден или истек срок
- 500 Internal Server Error
JSON, описание ошибки

### 5. Создание новой игры с пользователем или компьютером

### POST /games
#### AUTH: **access** token -> Bearer token 

JSON в теле запроса:
```json
{
"with_computer": true/false
}
```
#### Ограничения
- пользователь ранее зарегистрирован
- с выпуска access token не прошло 15 минут

### Ответ:
#### Успешно
Status code:
- 201 Created

JSON, представляющий созданный ресурс, в теле ответа:
```json
{
    "id": 10,
    "uuid": "a7187fa4-3bb9-4153-87df-4e1fb889e491",
    "board": [
        [0,0,0],  
        [0,0,0],
        [0,0,0]
    ],
    "with_computer": true,
    "game_state": "next move user 182aca9f-e260-40fc-bfdf-654725db84cd",
    "next_player": "82aca9f-e260-40fc-bfdf-654725db84cd",
    "winner": null,
    "uuid_player_first": "182aca9f-e260-40fc-bfdf-654725db84cd",
    "uuid_player_second": null,
    "update_at": "2026-10-28 15:12:24Z"
}
```
#### Ошибка
Status code:
- 400 Bad Request
- 500 Internal Server Error

JSON, описание ошибки

### 6. Получение информации о доступных текущих играх

### GET /games?gameState=waitUsers
Query параметры (?gameState=waitUsers)

#### AUTH: **access** token -> Bearer token 

#### Ограничения
- пользователь ранее зарегистрирован
- с выпуска access token не прошло 15 минут

### Ответ:
#### Успешно
Status code:
- 200 OK

JSON, представляющий все найденные игры, в теле ответа:
```json
[
    {
        "id": 4,
        "uuid": "2b8040c3-14e0-415d-ab2d-61fcfea7e4ed",
        "board": [
            [0,0,0],  
            [0,0,0],
            [0,0,0]
        ],
        "with_computer": false,
        "state": "wait users",
        "next_player": null,
        "winner": null,
        "uuid_player_first": "e4432ee8-26ba-43c4-b4f9-88e547798007",
        "uuid_player_second": null,
        "update_at": "2026-10-27 16:09:22Z"
    },
    {
        "id": 5,
        "uuid": "47811e40-5971-4947-bb6f-993c1a42b199",
        "board": [
            [0,0,0],  
            [0,0,0],
            [0,0,0]
        ],
        "with_computer": false,
        "state": "wait users",
        "next_player": null,
        "winner": null,
        "uuid_player_first": "e4432ee8-26ba-43c4-b4f9-88e547798007",
        "uuid_player_second": null,
        "update_at": "2026-10-27 16:11:46Z"
    },
    {
        "id": 7,
        "uuid": "e33ac5c1-34fa-4348-8d55-4afa7e45c3bf",
        "board": [
            [0,0,0],  
            [0,0,0],
            [0,0,0]
        ],
        "with_computer": false,
        "state": "wait users",
        "next_player": null,
        "winner": null,
        "uuid_player_first": "e4432ee8-26ba-43c4-b4f9-88e547798007",
        "uuid_player_second": null,
        "update_at": "2026-10-28 10:26:58Z"
    }
]
```

#### Ошибка
Status code:
- 400 Bad Request
- 500 Internal Server Error

JSON, описание ошибки

### 7. Получение информации о завершенных играх

### GET /games?gameState=finished
Query параметры (?gameState=finished)

#### AUTH: **access** token -> Bearer token 

#### Ограничения
- пользователь ранее зарегистрирован
- с выпуска access token не прошло 15 минут

### Ответ:
#### Успешно
Status code:
- 200 OK

JSON, представляющий все найденные игры, в теле ответа:
```json
[
  {
    "id": 67,
    "uuid": "2728c8f9-e89e-42b8-b8e3-5079edff163d",
    "board": [
      [1,1,2],
      [1,2,0],
      [2,0,0]
        ],
    "with_computer": true,
    "state": "win",
    "next_player": "cdd7497d-004e-4563-8a63-40864c945f05",
    "winner": null,
    "uuid_player_first": "cdd7497d-004e-4563-8a63-40864c945f05",
    "uuid_player_second": null,
    "update_at": "2026-11-26T16:26:56Z"
  }
]
```
#### Ошибка
Status code:
- 400 Bad Request
- 500 Internal Server Error

JSON, описание ошибки

### 8. Присоединение к игре

### PATCH /games/{uuid}/users
#### AUTH: **access** token -> Bearer token 
#### Ограничения
- пользователь ранее зарегистрирован
- с выпуска access token не прошло 15 минут
- игра с таким uuid ранее уже зарегистрирована
- у данной игры нет второга игрока и игра зарегистрирована c параметром "withComputer": false
### Ответ:
#### Успешно
Status code:
- 200 OK

JSON, представляющий новую изменнёную игру, в теле ответа:
```json
{
    "id": 7,
    "uuid": "e33ac5c1-34fa-4348-8d55-4afa7e45c3bf",
    "board": [
        [0,0,0],  
        [0,0,0],
        [0,0,0]
    ],
    "with_computer": false,
    "state": "next move",
    "next_player": "e4432ee8-26ba-43c4-b4f9-88e547798007",
    "winner": null,
    "uuid_player_first": "e4432ee8-26ba-43c4-b4f9-88e547798007",
    "uuid_player_second": "182aca9f-e260-40fc-bfdf-654725db84cd",
    "update_at": "2026-10-28 15:44:08Z"
}
```
#### Ошибка
Status code:
- 400 Bad Request (ErrInvalidUUID)
- 404 Not Found (ErrGameNotFound)
- 409 Conflict (ErrAddUser)
- 500 Internal Server Error (ErrContextCanceled)

JSON, описание ошибки

### 9. Обновление текущей игры (выполнение хода)

### PATCH /games/{uuid}
#### AUTH: **access** token -> Bearer token 
JSON в теле запроса:
```json
{
	"board": [
			[0,2,1],
			[0,0,0],
			[0,0,0]
		]
}
```
#### Ограничения
- пользователь зарегистрирован в данной игре
- в данный момент ожидается ход этого пользователя
- первый пользователь ставит только 1
- второй пользователь ставит только 2
### Ответ:
#### Успешно
Status code:
- 200 OK

JSON, представляющий новую изменнёную игру, в теле ответа:
```json
{
    "id": 7,
    "uuid": "e33ac5c1-34fa-4348-8d55-4afa7e45c3bf",
    "board": [
        [0,2,1],  
        [0,0,0],
        [0,0,0]
    ],
    "with_computer": false,
    "state": "next move",
    "next_player": "e4432ee8-26ba-43c4-b4f9-88e547798007",
    "winner": null,
    "uuid_player_first": "e4432ee8-26ba-43c4-b4f9-88e547798007",
    "uuid_player_second": "182aca9f-e260-40fc-bfdf-654725db84cd",
    "update_at": "2026-10-28 15:49:10Z"
}
```

#### Ошибка
Status code:
- 400 Bad Request (поле нарушает правила или изменены прошлые ходы, )
- 404 Not Found (игра не найдена)
- 409 Conflict (ход аппонента или игра ранее уже была завершена, недопустимое значение клетки)
- 500 Internal Server Error

JSON, описание ошибки

### 10. Получение информации о текущей игре

### GET /games/{uuid}
#### AUTH: **access** token -> Bearer token 
#### Ограничения
- пользователь зарегистрирован в данной игре
- с выпуска access token не прошло 15 минут
### Ответ:
#### Успешно
Status code:
- 200 OK

JSON, представляющий игру, в теле ответа:
```json
{
    "id": 7,
    "uuid": "e33ac5c1-34fa-4348-8d55-4afa7e45c3bf",
    "board": [
        [0,2,1],  
        [0,0,0],
        [0,0,0]
    ],
    "with_computer": false,
    "state": "next move",
    "next_player": "e4432ee8-26ba-43c4-b4f9-88e547798007",
    "winner": null,
    "uuid_player_first": "e4432ee8-26ba-43c4-b4f9-88e547798007",
    "uuid_player_second": "182aca9f-e260-40fc-bfdf-654725db84cd",
    "update_at": "2026-10-28 15:49:10Z"
}
```

#### Ошибка
Status code:
- 400 Bad Request
- 404 Not Found
- 500 Internal Server Error

JSON, описание ошибки

### 11. Получение информации о пользователе по UUID

### GET /users/{uuid}
#### AUTH: **access** token -> Bearer token 
#### Ограничения
- можно получить информацию о любом зарегестрированном пользователе
- с выпуска access token не прошло 15 минут
### Ответ:
#### Успешно
Status code:
- 200 OK

JSON, представляющий информацию о пользователе, в теле ответа:
```json
{
    "id": 1,
    "uuid": "182aca9f-e260-40fc-bfdf-654725db84cd",
    "login": "anna",
    "createAt": "2026-10-27 15:58:49Z"
}
```

#### Ошибка
Status code:
- 400 Bad Request
- 404 Not Found
- 500 Internal Server Error

JSON, описание ошибки

### 12. Получение информации о пользователе по access

### GET /users
#### AUTH: **access** token -> Bearer token 
#### Ограничения
- можно получить информацию о любом зарегестрированном пользователе
- с выпуска access token не прошло 15 минут
### Ответ:
#### Успешно
Status code:
- 200 OK

JSON, представляющий информацию о пользователе, в теле ответа:
```json
{
    "id": 1,
    "uuid": "182aca9f-e260-40fc-bfdf-654725db84cd",
    "login": "anna",
    "createAt": "2026-10-27 15:58:49Z"
}
```

#### Ошибка
Status code:
- 400 Bad Request
- 404 Not Found
- 500 Internal Server Error

JSON, описание ошибки

### 13. Получение списка лидеров

### GET /users/leaders
#### AUTH: **access** token -> Bearer token 
JSON в теле запроса:
```json
{
"count": 3
}
```
#### Ограничения
- можно получить информацию о любом зарегестрированном пользователе
- с выпуска access token не прошло 15 минут
### Ответ:
#### Успешно
Status code:
- 200 OK

JSON, представляющий информацию о лидерах, в теле ответа:
```json
[
  {
    "uuid": "cdd7497d-004e-4563-8a63-40864c945f05",
    "login": "sveta",
    "ratio": 3
  },
  {
    "uuid": "f87a181a-a749-4165-b660-de63048ed645",
    "login": "champion_CPG7WX2K4NFX5LKKJVDN42TVOS",
    "ratio": 3
  },
  {
    "uuid": "63f155bd-2a91-403a-90f1-e31a111e58df",
    "login": "test_leader_Z5XHCPNKOGLKAY34MPXLDQCAZZ",
    "ratio": 2
  }
]
```

#### Ошибка
Status code:
- 400 Bad Request
- 500 Internal Server Error

JSON, описание ошибки


