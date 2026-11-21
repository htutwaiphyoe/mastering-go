package main

import (
	"http-protocol/internal/request"
	"http-protocol/internal/response"
	"http-protocol/internal/server"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const port = 42069

func main() {
	server, err := server.Serve(port, handler)

	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}

	defer server.Close()

	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan

	log.Println("Server gracefully stopped")
}

const badRequestHTML = `<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`

const internalErrorHTML = `<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`

const successHTML = `<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`

func handler(w *response.Writer, req *request.Request) {
	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		respondHTML(w, response.StatusCodeBadRequest, badRequestHTML)
	case "/myproblem":
		respondHTML(w, response.StatusCodeInternalServerError, internalErrorHTML)
	default:
		respondHTML(w, response.StatusCodeSuccess, successHTML)
	}
}

// respondHTML writes a full HTML response and logs the first error
func respondHTML(w *response.Writer, statusCode response.StatusCode, body string) {
	if err := w.WriteStatusLine(statusCode); err != nil {
		log.Printf("write status line failed: %v", err)
		return
	}

	h := response.GetDefaultHeaders(len(body))
	h.Replace("Content-Type", "text/html")

	if err := w.WriteHeaders(h); err != nil {
		log.Printf("write headers failed: %v", err)
		return
	}

	if _, err := w.WriteBody([]byte(body)); err != nil {
		log.Printf("write body failed: %v", err)
	}
}
