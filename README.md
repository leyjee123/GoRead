# In-Memory Reading List — Step-by-step Guide

Purpose: build a minimal HTTP server on localhost:8080 that manages a simple in-memory list of books. This guide focuses on fundamentals without external dependencies.

1. Project setup
- Create a project folder and initialize a Go module at the root.

2. Define the data model
- A `Book` has: `id` (int), `title` (string), `author` (string), `read` (bool).

3. Choose in-memory storage
- Use a slice or map to store books, plus a `nextID` counter to assign unique IDs.

4. Handle concurrency
- Protect the in-memory store with a mutex (or other sync primitive) because HTTP handlers run concurrently.

5. Create the server entry point
- Add a main file that starts an HTTP server listening on port 8080 and registers route handlers.

6. Routing strategy
- Add two route patterns: `/books` (collection) and `/books/{id}` (resource). Inside handlers, dispatch logic by HTTP method.

7. JSON handling
- Decode JSON from request bodies for POST. Encode responses as JSON and set `Content-Type: application/json`.

8. Endpoint behaviors
- `GET /books`: return the full list of books.
- `GET /books/{id}`: return a single book by ID, 404 if not found.
- `POST /books`: accept `title` and `author`, set `read=false`, assign an `id`, store and return the created book with status 201.
- `PATCH /books/{id}`: toggle the `read` field for that book and return the updated book, or 404.
- `DELETE /books/{id}`: remove the book, return 204 No Content on success, or 404.

9. Validation & errors
- Validate JSON and required fields on POST; return 400 for malformed input. Use clear HTTP status codes and messages for errors.

10. HTTP semantics
- Use 200 for successful GETs, 201 for create, 204 for delete (no body), 400 for bad requests, 404 for not found, 405 for method not allowed, 500 for server errors.

11. Logging
- Log server start and key events (requests and errors) to help debugging.

12. Development workflow
- Implement one endpoint at a time. Start server, test the endpoint, fix issues, then continue.

13. Testing
- Add unit tests for store operations and handler logic (success and error cases). Prefer table-driven tests where appropriate.

14. Learning checkpoints
- Confirm you understand: Go `http` handlers, JSON encoding/decoding, mutexes for concurrency, HTTP status codes, and basic handler testing.

15. Common pitfalls
- Data races from unprotected store access.
- Forgetting to close or properly read the request body.
- Returning incorrect status codes or missing `Content-Type` header.

16. Next improvements (after fundamentals)
- Persist data to disk or a lightweight DB.
- Add routing/middleware, structured logging, graceful shutdown, and tests for concurrent access.

17. Help offered
- I can review your implementation, write tests, or provide a checklist for manual testing — tell me which you want next.
