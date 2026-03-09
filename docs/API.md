# API Documentation

## Base URL

```
http://localhost:8080
```

## Authentication

Most endpoints require JWT authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Standard Response Format

### Success Response

```json
{
  "meta": {
    "success": true,
    "message": "Operation successful",
    "code": 200
  },
  "data": {
    // Response data here
  }
}
```

### Error Response

```json
{
  "meta": {
    "success": false,
    "message": "Error message",
    "code": 400
  },
  "errors": {
    // Error details here
  }
}
```

### Paginated Response

```json
{
  "meta": {
    "success": true,
    "message": "Data retrieved",
    "code": 200
  },
  "data": [
    // Array of items
  ],
  "pagination": {
    "current_page": 1,
    "next_page": 2,
    "prev_page": 0,
    "total_pages": 10,
    "total_data": 100,
    "limit": 10
  }
}
```

## Endpoints

### Health Check

Check application health status.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "meta": {
    "success": true,
    "message": "Health check",
    "code": 200
  },
  "data": {
    "postgres": "ok",
    "redis": "ok"
  }
}
```

### Metrics

Prometheus metrics endpoint.

**Endpoint:** `GET /metrics`

**Response:** Prometheus format

---

### User Management

#### Create User

Create a new user.

**Endpoint:** `POST /api/v1/users`

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com"
}
```

**Validation Rules:**
- `name`: required, min 3 chars, max 255 chars
- `email`: required, valid email format

**Response:** `201 Created`
```json
{
  "meta": {
    "success": true,
    "message": "User created successfully",
    "code": 201
  },
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

**Error Responses:**
- `400 Bad Request`: Validation failed
- `409 Conflict`: Email already exists
- `500 Internal Server Error`: Server error

---

#### Get User List

Get paginated list of users.

**Endpoint:** `GET /api/v1/users`

**Query Parameters:**
- `page` (optional): Page number, default 1
- `limit` (optional): Items per page, default 10, max 100

**Example:**
```
GET /api/v1/users?page=1&limit=10
```

**Response:** `200 OK`
```json
{
  "meta": {
    "success": true,
    "message": "Users retrieved successfully",
    "code": 200
  },
  "data": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z"
    }
  ],
  "pagination": {
    "current_page": 1,
    "next_page": 2,
    "prev_page": 0,
    "total_pages": 5,
    "total_data": 50,
    "limit": 10
  }
}
```

---

#### Get User by ID

Get a specific user by ID.

**Endpoint:** `GET /api/v1/users/:id`

**Path Parameters:**
- `id`: User ID (integer)

**Example:**
```
GET /api/v1/users/1
```

**Response:** `200 OK`
```json
{
  "meta": {
    "success": true,
    "message": "User retrieved successfully",
    "code": 200
  },
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

**Error Responses:**
- `404 Not Found`: User not found
- `500 Internal Server Error`: Server error

---

## HTTP Status Codes

- `200 OK`: Request successful
- `201 Created`: Resource created
- `204 No Content`: Request successful, no content to return
- `400 Bad Request`: Invalid request or validation failed
- `401 Unauthorized`: Authentication required
- `403 Forbidden`: Access denied
- `404 Not Found`: Resource not found
- `409 Conflict`: Resource already exists
- `429 Too Many Requests`: Rate limit exceeded
- `500 Internal Server Error`: Server error
- `503 Service Unavailable`: Service temporarily unavailable

## Rate Limiting

API requests are rate limited per IP address:
- Default: 100 requests per second
- Burst: 200 requests

When rate limit is exceeded, you'll receive:
```json
{
  "meta": {
    "success": false,
    "message": "Rate limit exceeded",
    "code": 429
  }
}
```

## Error Codes

| Code | Description |
|------|-------------|
| 400  | Bad Request - Invalid input or validation failed |
| 401  | Unauthorized - Authentication required |
| 403  | Forbidden - Access denied |
| 404  | Not Found - Resource not found |
| 409  | Conflict - Resource already exists |
| 429  | Too Many Requests - Rate limit exceeded |
| 500  | Internal Server Error - Server error |
| 503  | Service Unavailable - Service down |

## Examples

### cURL Examples

**Create User:**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

**Get Users:**
```bash
curl http://localhost:8080/api/v1/users?page=1&limit=10
```

**Get User by ID:**
```bash
curl http://localhost:8080/api/v1/users/1
```

### JavaScript/Fetch Examples

**Create User:**
```javascript
const response = await fetch('http://localhost:8080/api/v1/users', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    name: 'John Doe',
    email: 'john@example.com'
  })
});

const data = await response.json();
console.log(data);
```

**Get Users:**
```javascript
const response = await fetch('http://localhost:8080/api/v1/users?page=1&limit=10');
const data = await response.json();
console.log(data);
```

## Swagger UI

Interactive API documentation is available at:

```
http://localhost:8080/swagger/index.html
```

Note: Swagger UI is only available in development mode (`APP_ENV=development`).
