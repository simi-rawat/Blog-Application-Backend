# Blog Go Backend

Go rewrite of the Node.js blog backend. All APIs are identical.

## Prerequisites
- Go 1.21+
- MongoDB running on localhost:27017

## Setup

```bash
go mod tidy
go run main.go
```

Server runs on http://localhost:8000

## API Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | /signup | No | Create account |
| POST | /login | No | Login |
| POST | /logout | No | Logout |
| POST | /token | No | Refresh access token |
| POST | /create | Yes | Create post |
| PUT | /update/:id | Yes | Update post |
| DELETE | /delete/:id | Yes | Delete post |
| GET | /post/:id | Yes | Get single post |
| GET | /posts | Yes | Get all posts |
| POST | /file/upload | No | Upload image |
| GET | /file/:filename | No | Get image |
| POST | /comment/new | Yes | Add comment |
| GET | /comments/:id | Yes | Get comments for post |
| DELETE | /comment/delete/:id | Yes | Delete comment |
