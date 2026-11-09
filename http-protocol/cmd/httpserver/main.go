package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"http-protocol/internal/headers"
	"http-protocol/internal/request"
	"http-protocol/internal/response"
	"http-protocol/internal/server"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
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
</html>
`

const internalErrorHTML = `<html>
<head>
<title>500 Internal Server Error</title>
</head>
<body>
<h1>Internal Server Error</h1>
<p>Okay, you know what? This one is on me.</p>
</body>
</html>
`

const successHTML = `<html>
<head>
<title>200 OK</title>
</head>
<body>
<h1>Success!</h1>
<p>Your request was an absolute banger.</p>
</body>
</html>
`

func handler(w *response.Writer, req *request.Request) {

	switch {
	case req.RequestLine.RequestTarget == "/yourproblem":
		respondHTML(w, response.StatusCodeBadRequest, badRequestHTML)

	case req.RequestLine.RequestTarget == "/myproblem":
		respondHTML(w, response.StatusCodeInternalServerError, internalErrorHTML)

		// if it is proxy
	case strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/"):
		proxyHandler(w, req)

	case req.RequestLine.RequestTarget == "/video":
		respondVideo(w)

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

func proxyHandler(w *response.Writer, req *request.Request) {
	// get resource path
	path := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")

	// build url
	url := "https://httpbingo.org/" + path

	// fetch data
	fetchRes, fetchError := http.Get(url)

	// if err
	if fetchError != nil {
		// respond 500
		respondHTML(w, response.StatusCodeInternalServerError, internalErrorHTML)
		return
	}

	// close the fetch
	defer fetchRes.Body.Close()

	// write status line
	if err := w.WriteStatusLine(response.StatusCodeSuccess); err != nil {
		log.Printf("write status line failed: %v", err)
		return
	}

	// get headers
	h := response.GetDefaultHeaders(0)

	// remove content-length header
	h.Remove("Content-Length")

	// set transfer-encoding header
	h.Replace("Transfer-Encoding", "chunked")

	trailerHeaderValues := [2]string{"X-Content-SHA256", "X-Content-Length"}

	h.Set("Trailer", trailerHeaderValues[0])
	h.Set("Trailer", trailerHeaderValues[1])

	// write headers
	if err := w.WriteHeaders(h); err != nil {
		log.Printf("write headers failed: %v", err)
		return
	}

	// define chunk of byte
	buffer := make([]byte, 1024)

	// define body
	var body []byte

	// loop the response read
	for {

		// the read response with buffer
		noOfByteRead, readErr := fetchRes.Body.Read(buffer)

		// if there is chunk
		if noOfByteRead > 0 {
			// write the chunk
			_, writeErr := w.WriteChunkedBody(buffer[:noOfByteRead])

			// if write err
			if writeErr != nil {
				// log and exit
				log.Printf("write chunk failed: %v", writeErr)
				return
			}

			body = append(body, buffer[:noOfByteRead]...)
		}

		// if err is end of body
		if errors.Is(readErr, io.EOF) {
			// stop the loop
			break
		}

		// if read error
		if readErr != nil {
			// log and exit
			log.Printf("read response failed: %v", readErr)
			return
		}
	}

	// write the chunk ended response
	if _, chunkedDoneErr := w.WriteChunkedBodyDone(); chunkedDoneErr != nil {
		log.Printf("write chunk end failed: %v", chunkedDoneErr)
		return
	}

	// write trailers
	trailerHeaders := headers.NewHeaders()

	trailerHeader, ok := h.Get("Trailer")

	if ok {
		trailerFieldNames := strings.Split(trailerHeader, ", ")

		trailerFields := map[string]string{
			trailerHeaderValues[0]: fmt.Sprintf("%x", sha256.Sum256(body)),
			trailerHeaderValues[1]: strconv.Itoa(len(body)),
		}

		for _, trailerFieldName := range trailerFieldNames {
			trailerHeaders.Replace(trailerFieldName, trailerFields[trailerFieldName])

		}
	}

	if writeTrailerErr := w.WriteTrailers(trailerHeaders); writeTrailerErr != nil {
		log.Printf("write trailers failed: %v", writeTrailerErr)
	}
}

func respondVideo(w *response.Writer) {
	file, fileReadErr := os.ReadFile(filepath.Join("assets", "vim.mp4"))

	if fileReadErr != nil {
		log.Printf("file read failed: %v", fileReadErr)
		respondHTML(w, response.StatusCodeInternalServerError, internalErrorHTML)
		return
	}

	if err := w.WriteStatusLine(response.StatusCodeSuccess); err != nil {
		log.Printf("write status line failed: %v", err)
		return
	}

	h := response.GetDefaultHeaders(len(file))
	h.Replace("Content-Type", "video/mp4")

	if err := w.WriteHeaders(h); err != nil {
		log.Printf("write headers failed: %v", err)
		return
	}

	if _, err := w.WriteBody([]byte(file)); err != nil {
		log.Printf("write body failed: %v", err)
	}
}
