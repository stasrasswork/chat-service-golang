# Готовые запросы для Postman

## Базовый URL
```
http://localhost:8080
```

---

## 1. Получить все комнаты

**Метод:** `GET`  
**URL:** `http://localhost:8080/api/chat/rooms`  
**Headers:** Не требуются  
**Body:** Не требуется

**Ожидаемый ответ:**
```json
{
  "rooms": []
}
```

---

## 2. Создать комнату

**Метод:** `POST`  
**URL:** `http://localhost:8080/api/chat/rooms`  
**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "name": "General Chat"
}
```

**Ожидаемый ответ:**
```json
{
  "room": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "General Chat",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

**⚠️ Сохраните `room.id` из ответа для следующих запросов!**

---

## 3. Получить комнату по ID

**Метод:** `GET`  
**URL:** `http://localhost:8080/api/chat/rooms/550e8400-e29b-41d4-a716-446655440000`

*Замените `550e8400-e29b-41d4-a716-446655440000` на реальный ID комнаты*

**Headers:** Не требуются  
**Body:** Не требуется

**Ожидаемый ответ:**
```json
{
  "room": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "General Chat",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

---

## 4. Добавить участника в комнату

**Метод:** `POST`  
**URL:** `http://localhost:8080/api/chat/rooms/550e8400-e29b-41d4-a716-446655440000/members`

*Замените `550e8400-e29b-41d4-a716-446655440000` на реальный ID комнаты*

**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "room_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "user-1"
}
```

**Ожидаемый ответ:**
```json
{
  "room": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "General Chat",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

---

## 5. Получить участников комнаты

**Метод:** `GET`  
**URL:** `http://localhost:8080/api/chat/rooms/550e8400-e29b-41d4-a716-446655440000/members`

*Замените `550e8400-e29b-41d4-a716-446655440000` на реальный ID комнаты*

**Headers:** Не требуются  
**Body:** Не требуется

**Ожидаемый ответ:**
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

## 6. Добавить второго участника

**Метод:** `POST`  
**URL:** `http://localhost:8080/api/chat/rooms/550e8400-e29b-41d4-a716-446655440000/members`

**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "room_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "user-2"
}
```

---

## 7. Удалить участника из комнаты

**Метод:** `DELETE`  
**URL:** `http://localhost:8080/api/chat/rooms/550e8400-e29b-41d4-a716-446655440000/members/user-1`

*Замените `550e8400-e29b-41d4-a716-446655440000` на реальный ID комнаты и `user-1` на ID пользователя*

**Headers:** Не требуются  
**Body:** Не требуется

**Ожидаемый ответ:**
```json
{
  "room": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "General Chat",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

---

## 8. Отправить сообщение

**Метод:** `POST`  
**URL:** `http://localhost:8080/api/chat/rooms/550e8400-e29b-41d4-a716-446655440000/messages`

*Замените `550e8400-e29b-41d4-a716-446655440000` на реальный ID комнаты*

**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "room_id": "550e8400-e29b-41d4-a716-446655440000",
  "sender_id": "user-1",
  "content": "Hello, everyone! This is my first message."
}
```

**Ожидаемый ответ:**
```json
{
  "message": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "room_id": "550e8400-e29b-41d4-a716-446655440000",
    "sender_id": "user-1",
    "content": "Hello, everyone! This is my first message.",
    "created_at": "2024-01-15T10:35:00Z"
  }
}
```

**⚠️ Сохраните `message.id` из ответа для следующих запросов!**

---

## 9. Получить сообщения комнаты

**Метод:** `GET`  
**URL:** `http://localhost:8080/api/chat/rooms/550e8400-e29b-41d4-a716-446655440000/messages?limit=10&offset=0`

*Замените `550e8400-e29b-41d4-a716-446655440000` на реальный ID комнаты*

**Query Parameters:**
- `limit` = `10` (количество сообщений)
- `offset` = `0` (смещение для пагинации)

**Headers:** Не требуются  
**Body:** Не требуется

**Ожидаемый ответ:**
```json
{
  "messages": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "room_id": "550e8400-e29b-41d4-a716-446655440000",
      "sender_id": "user-1",
      "content": "Hello, everyone! This is my first message.",
      "created_at": "2024-01-15T10:35:00Z"
    }
  ]
}
```

---

## 10. Отправить ещё одно сообщение

**Метод:** `POST`  
**URL:** `http://localhost:8080/api/chat/rooms/550e8400-e29b-41d4-a716-446655440000/messages`

**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "room_id": "550e8400-e29b-41d4-a716-446655440000",
  "sender_id": "user-2",
  "content": "Hi there! Nice to meet you."
}
```

---

## 11. Обновить сообщение

**Метод:** `PUT`  
**URL:** `http://localhost:8080/api/chat/messages/660e8400-e29b-41d4-a716-446655440001`

*Замените `660e8400-e29b-41d4-a716-446655440001` на реальный ID сообщения*

**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "message_id": "660e8400-e29b-41d4-a716-446655440001",
  "content": "Hello, everyone! This is my UPDATED message."
}
```

**Ожидаемый ответ:**
```json
{
  "message": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "room_id": "550e8400-e29b-41d4-a716-446655440000",
    "sender_id": "user-1",
    "content": "Hello, everyone! This is my UPDATED message.",
    "created_at": "2024-01-15T10:35:00Z"
  }
}
```

---

## 12. Удалить сообщение

**Метод:** `DELETE`  
**URL:** `http://localhost:8080/api/chat/messages/660e8400-e29b-41d4-a716-446655440001`

*Замените `660e8400-e29b-41d4-a716-446655440001` на реальный ID сообщения*

**Headers:** Не требуются  
**Body:** Не требуется

**Ожидаемый ответ:**
```json
{
  "success": true
}
```

---

## 13. Обновить комнату

**Метод:** *(Не реализовано через HTTP, только через gRPC)*

---

## 14. Удалить комнату

**Метод:** *(Не реализовано через HTTP, только через gRPC)*

---

## Рекомендуемая последовательность тестирования

1. ✅ **GET** `/api/chat/rooms` - Проверить, что сервер работает
2. ✅ **POST** `/api/chat/rooms` - Создать комнату (сохранить ID)
3. ✅ **GET** `/api/chat/rooms/{room_id}` - Получить созданную комнату
4. ✅ **POST** `/api/chat/rooms/{room_id}/members` - Добавить участника
5. ✅ **GET** `/api/chat/rooms/{room_id}/members` - Проверить участников
6. ✅ **POST** `/api/chat/rooms/{room_id}/messages` - Отправить сообщение (сохранить ID)
7. ✅ **GET** `/api/chat/rooms/{room_id}/messages` - Получить сообщения
8. ✅ **PUT** `/api/chat/messages/{message_id}` - Обновить сообщение
9. ✅ **DELETE** `/api/chat/messages/{message_id}` - Удалить сообщение
10. ✅ **DELETE** `/api/chat/rooms/{room_id}/members/{user_id}` - Удалить участника

---

## Настройка переменных в Postman

1. Создайте новую коллекцию "Chat Service"
2. Перейдите в **Variables** коллекции
3. Добавьте переменные:
   - `room_id` = (оставьте пустым, заполните после создания комнаты)
   - `user_id` = `user-1`
   - `message_id` = (оставьте пустым, заполните после создания сообщения)

4. В запросах используйте:
   - URL: `http://localhost:8080/api/chat/rooms/{{room_id}}/members`
   - Body: `{"room_id": "{{room_id}}", "user_id": "{{user_id}}"}`

5. После создания комнаты:
   - Откройте ответ
   - Скопируйте `room.id`
   - Вставьте в переменную `room_id` коллекции

---

## Возможные ошибки

### 400 Bad Request
```json
{
  "code": 3,
  "message": "room name is required",
  "details": []
}
```

### 404 Not Found
```json
{
  "code": 5,
  "message": "failed to get room by id: ...",
  "details": []
}
```

### 500 Internal Server Error
```json
{
  "code": 2,
  "message": "user is already a member of this room",
  "details": []
}
```

