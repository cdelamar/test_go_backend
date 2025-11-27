# Hypertube - The "Go Learner" Plan

## Overview
A project structure designed to help you learn **Go (Golang)** while keeping the frontend simple. Go is an **excellent** choice for this project because its concurrency model (Goroutines) makes handling torrent streams and transcoding extremely efficient.

## The Stack
*   **Backend Language**: **Go**.
    *   *Why*: High performance, great standard library, excellent for streaming/concurrency.
*   **Web Framework**: **Standard Library** (`net/http`) or **Gin/Echo**.
    *   *Recommendation*: Use **Gin** for easier routing and middleware, or `net/http` if you want to learn the "pure" way.
*   **Frontend / Views**: **Go HTML Templates** (`html/template`).
    *   *Why*: Built-in to Go. Allows you to render HTML on the server.
*   **Database**: **PostgreSQL**.
    *   *Driver*: `pgx` or `GORM`.
*   **Torrent Library**: `anacrolix/torrent`.
    *   *Why*: The standard, powerful Go library for BitTorrent. It gives you a `Reader` interface for files, which you can copy directly to the HTTP response.

## Architecture
*   **Server (Go)**:
    *   `main.go`: Entry point.
    *   `handlers/`: HTTP controllers (Auth, Search, Stream).
    *   `models/`: Database structs.
    *   `templates/`: HTML files.
*   **Streaming Logic**:
    *   Go's `io.Copy` is perfect for piping the torrent reader to the HTTP response writer.

## Workflow
1.  **User Request**: GET `/search`.
2.  **Go Server**: Fetches data from DB/API.
3.  **Render**: Executes `templates/search.html` with data.
4.  **Stream**: GET `/stream/:id`. Go opens the torrent, finds the file, and streams bytes directly to the browser.

## Directory Structure
```
/hypertube
  /cmd
    /server
      main.go      # Entry point
  /internal
    /handlers      # HTTP logic
    /models        # DB structs
    /torrent       # Torrent logic
  /templates       # HTML files
  /static          # CSS/JS
  go.mod
  docker-compose.yml
```

## Why Go is a "Decent" Choice
*   **Pros**:
    *   **Performance**: Much faster than Node.js or Python.
    *   **Concurrency**: Handling multiple peers and streams is what Go is famous for.
    *   **Type Safety**: Catches bugs at compile time.
*   **Cons**:
    *   **Learning Curve**: If you don't know it, it will take time to learn syntax, pointers, and interfaces.
    *   **Verbose**: Error handling (`if err != nil`) can be repetitive.

## Complexity Rating
*   **Cyclomatic Complexity**: Low to Medium. Go forces simple code, but you have to write more lines of it.
