# Postman Collection для Chat Service

## Базовый URL
```
http://localhost:8080
```

## Эндпоинты

### 1. Получить список всех комнат
**GET** `/api/chat/rooms`

**Ответ:**
```json
{
  "rooms": [
    {
      "id": "uuid",
      "name": "General",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

---

### 2. Создать комнату
**POST** `/api/chat/rooms`

**Headers:**
```
Content-Type: application/json
```

**Body (JSON):**
```json
{
  "name": "My New Room"
}
```

**Ответ:**
```json
{
  "room": {
    "id": "uuid",
    "name": "My New Room",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 3. Получить комнату по ID
**GET** `/api/chat/rooms/{room_id}`

**Пример:**
```
GET /api/chat/rooms/123e4567-e89b-12d3-a456-426614174000
```

**Ответ:**
```json
{
  "room": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "My Room",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 4. Получить участников комнаты
**GET** `/api/chat/rooms/{room_id}/members`

**Пример:**
```
GET /api/chat/rooms/123e4567-e89b-12d3-a456-426614174000/members
```

**Ответ:**
```json
{
  "members": [
    {
      "id": "user-1",
      "username": ""
    }
  ]
}
```

---

### 5. Добавить участника в комнату
**POST** `/api/chat/rooms/{room_id}/members`

**Headers:**
```
Content-Type: application/json
```

**Body (JSON):**
```json
{
  "room_id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "user-1"
}
```

**Ответ:**
```json
{
  "room": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "My Room",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 6. Удалить участника из комнаты
**DELETE** `/api/chat/rooms/{room_id}/members/{user_id}`

**Пример:**
```
DELETE /api/chat/rooms/123e4567-e89b-12d3-a456-426614174000/members/user-1
```

**Ответ:**
```json
{
  "room": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "My Room",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 7. Получить сообщения комнаты
**GET** `/api/chat/rooms/{room_id}/messages?limit=10&offset=0`

**Query Parameters:**
- `limit` (int32) - количество сообщений (по умолчанию: 10)
- `offset` (int32) - смещение для пагинации (по умолчанию: 0)

**Пример:**
```
GET /api/chat/rooms/123e4567-e89b-12d3-a456-426614174000/messages?limit=20&offset=0
```

**Ответ:**
```json
{
  "messages": [
    {
      "id": "msg-uuid",
      "room_id": "123e4567-e89b-12d3-a456-426614174000",
      "sender_id": "user-1",
      "content": "Hello, world!",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

---

### 8. Отправить сообщение
**POST** `/api/chat/rooms/{room_id}/messages`

**Headers:**
```
Content-Type: application/json
```

**Body (JSON):**
```json
{
  "room_id": "123e4567-e89b-12d3-a456-426614174000",
  "sender_id": "user-1",
  "content": "Hello, everyone!"
}
```

**Ответ:**
```json
{
  "message": {
    "id": "msg-uuid",
    "room_id": "123e4567-e89b-12d3-a456-426614174000",
    "sender_id": "user-1",
    "content": "Hello, everyone!",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 9. Обновить сообщение
**PUT** `/api/chat/messages/{message_id}`

**Headers:**
```
Content-Type: application/json
```

**Body (JSON):**
```json
{
  "message_id": "msg-uuid",
  "content": "Updated message content"
}
```

**Ответ:**
```json
{
  "message": {
    "id": "msg-uuid",
    "room_id": "123e4567-e89b-12d3-a456-426614174000",
    "sender_id": "user-1",
    "content": "Updated message content",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 10. Удалить сообщение
**DELETE** `/api/chat/messages/{message_id}`

**Пример:**
```
DELETE /api/chat/messages/msg-uuid
```

**Ответ:**
```json
{
  "success": true
}
```

---

## Пример последовательности тестирования

### Шаг 1: Создать комнату
```
POST http://localhost:8080/api/chat/rooms
Body: {"name": "Test Room"}
```

Сохраните `room.id` из ответа.

### Шаг 2: Добавить участника
```
POST http://localhost:8080/api/chat/rooms/{room_id}/members
Body: {"room_id": "{room_id}", "user_id": "user-1"}
```

### Шаг 3: Отправить сообщение
```
POST http://localhost:8080/api/chat/rooms/{room_id}/messages
Body: {
  "room_id": "{room_id}",
  "sender_id": "user-1",
  "content": "First message!"
}
```

Сохраните `message.id` из ответа.

### Шаг 4: Получить сообщения
```
GET http://localhost:8080/api/chat/rooms/{room_id}/messages?limit=10&offset=0
```

### Шаг 5: Обновить сообщение
```
PUT http://localhost:8080/api/chat/messages/{message_id}
Body: {"message_id": "{message_id}", "content": "Updated content"}
```

### Шаг 6: Удалить сообщение
```
DELETE http://localhost:8080/api/chat/messages/{message_id}
```

---

## Ошибки

### 400 Bad Request
Неверный формат запроса или отсутствуют обязательные поля.

### 404 Not Found
Ресурс не найден (комната, сообщение и т.д.).

### 500 Internal Server Error
Внутренняя ошибка сервера.

---

## Примечания

- Все ID используют формат UUID
- Timestamps в формате ISO 8601
- Максимальная длина имени комнаты: 255 символов
- Максимальная длина сообщения: 10000 символов



