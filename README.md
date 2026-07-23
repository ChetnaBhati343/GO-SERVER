# Go Server

A beginner-friendly HTTP server built with Go and the standard library (`net/http`). This project demonstrates static file serving, basic routing, form handling, JSON responses, logging middleware, and server timeouts.

## Features

- Serves static HTML and CSS from the `static/` folder
- Uses `http.NewServeMux` for clean route organization
- Logs every request with method, path, and duration
- Exposes a health check endpoint at `/api/health`
- Validates form input on the server
- Uses proper HTTP status codes and timeouts

## Project Structure

```
go-server/
├── main.go
├── go.mod
├── .gitignore
├── README.md
└── static/
    ├── index.html
    ├── form.html
    └── style.css
```

## Requirements

- Go 1.21 or later

## How to Run

From the project folder:

```bash
go run main.go
```

Open your browser and visit:

- Home page: [http://127.0.0.1:8080](http://127.0.0.1:8080)
- Form page: [http://127.0.0.1:8080/form.html](http://127.0.0.1:8080/form.html)

## Available Routes

| Method | Route         | Description                          |
| ------ | ------------- | ------------------------------------ |
| GET    | `/`           | Serves static files from `static/`   |
| GET    | `/hello`      | Returns a plain text greeting        |
| GET    | `/api/health` | Returns JSON health status           |
| POST   | `/form`       | Accepts `name` and `address` fields  |

## Example Requests

Health check:

```bash
curl http://127.0.0.1:8080/api/health
```

Hello route:

```bash
curl http://127.0.0.1:8080/hello
```

Form submission:

```bash
curl -X POST http://127.0.0.1:8080/form -d "name=Alex&address=123 Main Street"
```

## What You Can Learn

- Building a simple web server in Go
- Organizing routes with `http.ServeMux`
- Writing reusable middleware
- Handling HTML forms and validation
- Returning JSON responses
- Configuring server timeouts

## License

This project is open source and free to use for learning and portfolio purposes.
