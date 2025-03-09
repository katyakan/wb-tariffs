# GophKeeper API Documentation

## Overview

The GophKeeper API provides secure storage and synchronization of encrypted user data. All data is encrypted client-side before being sent to the server.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Endpoints

### Authentication

#### Register User
```http
POST /register
```

**Request Body:**
```json
{
  "username": "string",
  "password": "string"
}
```

**Response:**
```json
{
  "token": "string",
  "expires_at": "2023-12-01T12:00:00Z",
  "user": {
    "id": "uuid",
    "username": "string",
    "created_at": "2023-12-01T12:00:00Z",
    "updated_at": "2023-12-01T12:00:00Z"
  }
}
```

#### Login
```http
POST /login
```

**Request Body:**
```json
{
  "username": "string",
  "password": "string"
}
```

**Response:** Same as register

#### Refresh Token
```http
POST /refresh
```

**Headers:** `Authorization: Bearer <token>`

**Response:** Same as register

### Data Management

#### Create Data Entry
```http
POST /data
```

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "name": "string",
  "type": "login_password|text|binary|bank_card",
  "data": "base64-encoded-encrypted-data",
  "metadata": "encrypted-metadata-string"
}
```

**Response:**
```json
{
  "id": "uuid",
  "user_id": "uuid",
  "name": "string",
  "type": "string",
  "data": "base64-encoded-encrypted-data",
  "metadata": "encrypted-metadata-string",
  "version": 1,
  "created_at": "2023-12-01T12:00:00Z",
  "updated_at": "2023-12-01T12:00:00Z"
}
```

#### Get Data Entry
```http
GET /data/{id}
```

**Headers:** `Authorization: Bearer <token>`

**Response:** Same as create response

#### Update Data Entry
```http
PUT /data/{id}
```

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "name": "string",
  "data": "base64-encoded-encrypted-data",
  "metadata": "encrypted-metadata-string",
  "version": 1
}
```

**Response:** Same as create response

#### Delete Data Entry
```http
DELETE /data/{id}
```

**Headers:** `Authorization: Bearer <token>`

**Response:** `204 No Content`

#### List Data Entries
```http
GET /data
```

**Headers:** `Authorization: Bearer <token>`

**Response:**
```json
[
  {
    "id": "uuid",
    "user_id": "uuid",
    "name": "string",
    "type": "string",
    "data": "base64-encoded-encrypted-data",
    "metadata": "encrypted-metadata-string",
    "version": 1,
    "created_at": "2023-12-01T12:00:00Z",
    "updated_at": "2023-12-01T12:00:00Z"
  }
]
```

### Synchronization

#### Sync Data
```http
POST /sync
```

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "last_sync_version": 0
}
```

**Response:**
```json
{
  "entries": [
    {
      "id": "uuid",
      "user_id": "uuid",
      "name": "string",
      "type": "string",
      "data": "base64-encoded-encrypted-data",
      "metadata": "encrypted-metadata-string",
      "version": 1,
      "created_at": "2023-12-01T12:00:00Z",
      "updated_at": "2023-12-01T12:00:00Z",
      "deleted_at": null
    }
  ],
  "sync_version": 123
}
```

### System

#### Health Check
```http
GET /health
```

**Response:**
```json
{
  "status": "ok",
  "timestamp": "2023-12-01T12:00:00Z"
}
```

#### Version Info
```http
GET /version
```

**Response:**
```json
{
  "version": "1.0.0",
  "build_time": "2023-12-01_12:00:00",
  "git_commit": "abc123"
}
```

## Error Responses

All error responses follow this format:

```json
{
  "error": "Error Type",
  "code": 400,
  "message": "Detailed error message"
}
```

### Common HTTP Status Codes

- `200 OK` - Request successful
- `201 Created` - Resource created successfully
- `204 No Content` - Request successful, no content to return
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Authentication required or invalid
- `403 Forbidden` - Access denied
- `404 Not Found` - Resource not found
- `409 Conflict` - Version conflict or duplicate resource
- `500 Internal Server Error` - Server error

## Data Types

### Login/Password Data
```json
{
  "login": "string",
  "password": "string",
  "url": "string"
}
```

### Text Data
```json
{
  "content": "string"
}
```

### Binary Data
```json
{
  "filename": "string",
  "content": "base64-encoded-bytes",
  "mime_type": "string"
}
```

### Bank Card Data
```json
{
  "number": "string",
  "expiry_date": "string",
  "cvv": "string",
  "card_holder": "string",
  "bank_name": "string"
}
```

## Security Notes

1. All sensitive data is encrypted client-side before transmission
2. The server never sees unencrypted user data
3. JWT tokens have configurable expiration times
4. All API endpoints use HTTPS in production
5. Passwords are hashed using secure algorithms with salt
