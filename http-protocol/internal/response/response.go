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

type writerState int

const (
	writerStateStatusLine writerState = iota
	writerStateHeaders
	writerStateBody
	writerStateTrailer
)

type Writer struct {
	connection io.Writer
	state      writerState
}

func NewWriter(connection io.Writer) *Writer {
	return &Writer{
		connection: connection,
		state:      writerStateStatusLine,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {

	if w.state != writerStateStatusLine {
		return fmt.Errorf("cannot write status line in state %d", w.state)
	}

	defer func() { w.state = writerStateHeaders }()

	_, err := fmt.Fprintf(w.connection, "HTTP/1.1 %d %s\r\n", statusCode, reasons[statusCode])

	return err

}

func GetDefaultHeaders(contentLength int) headers.Headers {
	h := headers.NewHeaders()

	h.Set("Content-Length", strconv.Itoa(contentLength))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")

	return h
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != writerStateHeaders {
		return fmt.Errorf("cannot write headers in state %d", w.state)
	}

	defer func() { w.state = writerStateBody }()

	for key, value := range headers {
		_, err := fmt.Fprintf(w.connection, "%s: %s\r\n", key, value)

		if err != nil {
			return err
		}
	}

	_, err := fmt.Fprintf(w.connection, "\r\n")

	return err
}

func (w *Writer) WriteBody(body []byte) (int, error) {
	if w.state != writerStateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.state)
	}

	return w.connection.Write(body)
}

// write chunk encoding
func (w *Writer) WriteChunkedBody(body []byte) (int, error) {

	// check write state is body
	if w.state != writerStateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.state)
	}

	// get the chunk length
	chunkSize := len(body)

	// define no of total byte write
	noOfTotalByteWrite := 0

	// if 0, skip
	if chunkSize == 0 {
		return 0, nil
	}

	// if not, write the size line hex\r\n
	noOfByteSizeLineWrite, sizeErr := fmt.Fprintf(w.connection, "%x\r\n", chunkSize)

	if sizeErr != nil {
		return 0, sizeErr
	}

	noOfTotalByteWrite += noOfByteSizeLineWrite

	// if not, write the data line data\r\n
	noOfByteBodyLineWrite, err := fmt.Fprintf(w.connection, "%s\r\n", body)

	noOfTotalByteWrite += noOfByteBodyLineWrite

	if err != nil {
		return noOfTotalByteWrite, err
	}

	return noOfTotalByteWrite, nil
}

// write chunk encoding end
func (w *Writer) WriteChunkedBodyDone() (int, error) {

	// write chunk end line 0\r\n
	n, err := w.WriteBody([]byte("0\r\n"))

	if err != nil {
		return n, err
	}

	// change state to trailer
	w.state = writerStateTrailer

	return n, nil
}

// write trailers
func (w *Writer) WriteTrailers(h headers.Headers) error {
	// if trailer state
	if w.state != writerStateTrailer {
		return fmt.Errorf("cannot write trailers in state %d", w.state)
	}

	// write trailers (same as headers format)
	for key, value := range h {
		_, err := fmt.Fprintf(w.connection, "%s: %s\r\n", key, value)

		if err != nil {
			return err
		}
	}

	// write end of response line
	_, err := fmt.Fprintf(w.connection, "\r\n")

	if err != nil {
		return err
	}

	w.state = writerStateBody

	return nil
}
