package response

import (
	"fmt"
	"http-protocol/internal/headers"
	"io"
	"strconv"
)

type StatusCode int

const (
	StatusCodeSuccess             StatusCode = 200
	StatusCodeBadRequest          StatusCode = 400
	StatusCodeInternalServerError StatusCode = 500
)

var reasons = map[StatusCode]string{
	StatusCodeSuccess:             "OK",
	StatusCodeBadRequest:          "Bad Request",
	StatusCodeInternalServerError: "Internal Server Error",
}

type WriterState int

const (
	StatusLine WriterState = iota
	Headers
	Body
)

type Writer struct {
	Connection io.Writer
	state      WriterState
}

func NewWriter(connection io.Writer) *Writer {
	return &Writer{
		Connection: connection,
		state:      StatusLine,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {

	if w.state != StatusLine {
		return fmt.Errorf("cannot write status line in state %d", w.state)
	}

	_, err := fmt.Fprintf(w.Connection, "HTTP/1.1 %d %s\r\n", statusCode, reasons[statusCode])

	if err != nil {
		return err
	}

	w.state = Headers

	return nil

}

func GetDefaultHeaders(contentLength int) headers.Headers {
	h := headers.NewHeaders()

	h.Set("Content-Length", strconv.Itoa(contentLength))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")

	return h
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != Headers {
		return fmt.Errorf("cannot write headers in state %d", w.state)
	}

	for key, value := range headers {
		_, err := fmt.Fprintf(w.Connection, "%s: %s\r\n", key, value)

		if err != nil {
			return err
		}
	}

	_, err := fmt.Fprintf(w.Connection, "\r\n")

	if err != nil {
		return err
	}

	w.state = Body

	return nil
}

func (w *Writer) WriteBody(body []byte) (int, error) {
	if w.state != Body {
		return 0, fmt.Errorf("cannot write body in state %d", w.state)
	}

	n, err := w.Connection.Write(body)

	return n, err
}
