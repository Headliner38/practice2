# Примеры использования API

## Базовый URL
```
http://localhost:8080/api
```

## 1. Создание заметки

**POST** `/notes`

```bash
curl -X POST http://localhost:8080/api/notes \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Моя первая заметка",
    "content": "Это содержание моей первой заметки"
  }'
```

**Ответ:**
```json
{
  "id": 1,
  "title": "Моя первая заметка",
  "content": "Это содержание моей первой заметки",
  "created": "2025-08-21 22:21:54"
}
```

## 2. Получение всех заметок

**GET** `/notes`

```bash
curl http://localhost:8080/api/notes
```

**Ответ:**
```json
[
  {
    "id": 1,
    "title": "Моя первая заметка",
    "content": "Это содержание моей первой заметки",
    "created": "2025-08-21 22:21:54"
  },
  {
    "id": 2,
    "title": "Вторая заметка",
    "content": "Содержание второй заметки",
    "created": "2025-08-21 22:22:10"
  }
]
```

## 3. Получение заметки по ID

**GET** `/notes/{id}`

```bash
curl http://localhost:8080/api/notes/1
```

**Ответ:**
```json
{
  "id": 1,
  "title": "Моя первая заметка",
  "content": "Это содержание моей первой заметки",
  "created": "2025-08-21 22:21:54"
}
```

## 4. Обновление заметки

**PUT** `/notes/{id}`

```bash
curl -X PUT http://localhost:8080/api/notes/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Обновленный заголовок",
    "content": "Обновленное содержание заметки"
  }'
```

**Ответ:**
```json
{
  "id": 1,
  "title": "Обновленный заголовок",
  "content": "Обновленное содержание заметки",
  "created": "2025-08-21 22:21:54"
}
```

## 5. Удаление заметки

**DELETE** `/notes/{id}`

```bash
curl -X DELETE http://localhost:8080/api/notes/1
```

**Ответ:**
```json
{
  "message": "Note deleted successfully"
}
```

## 6. Проверка здоровья сервиса

**GET** `/health`

```bash
curl http://localhost:8080/health
```

**Ответ:**
```json
{
  "status": "ok"
}
```

## Примеры с использованием JavaScript

### Создание заметки
```javascript
const response = await fetch('http://localhost:8080/api/notes', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    title: 'Заметка из JavaScript',
    content: 'Содержание заметки'
  })
});

const note = await response.json();
console.log(note);
```

### Получение всех заметок
```javascript
const response = await fetch('http://localhost:8080/api/notes');
const notes = await response.json();
console.log(notes);
```

### Обновление заметки
```javascript
const response = await fetch('http://localhost:8080/api/notes/1', {
  method: 'PUT',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    title: 'Новый заголовок',
    content: 'Новое содержание'
  })
});

const updatedNote = await response.json();
console.log(updatedNote);
```

### Удаление заметки
```javascript
const response = await fetch('http://localhost:8080/api/notes/1', {
  method: 'DELETE'
});

const result = await response.json();
console.log(result);
```

## Коды ошибок

- **400 Bad Request** - Неверный формат данных
- **404 Not Found** - Заметка не найдена
- **500 Internal Server Error** - Ошибка сервера

## Примечания

- Все даты возвращаются в формате "YYYY-MM-DD HH:MM:SS"
- ID заметок автоматически генерируются базой данных
- Заголовок заметки обязателен, содержание - опционально
- Заметки сортируются по дате создания (новые сначала)
