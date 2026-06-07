# GoRead

Minimal in-memory reading-list HTTP server (Go + Gin).

Quick start

1. Run the server:

```bash
go run .
```

2. Endpoints

- `GET /books` — list all books
- `GET /books/:id` — get a book by id
- `POST /books` — create a book (JSON: `title`, `author`)
- `PATCH /books/:id` — toggle `read` flag
- `DELETE /books/:id` — remove a book

Notes

- Data is stored in memory and will be lost on restart.
- Developer guide with extended steps is available locally at `LOCAL_GUIDE.md` (this file is intentionally not committed).

Contributing

Open an issue or submit a pull request on the repository.

