package request

import (
	"errors"
	"fmt"
	"http-protocol/internal/headers"
	"io"
	"strconv"
	"strings"
)

type requestState int

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	state       requestState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

// enum for request state
const (
	stateInitialized requestState = iota
	stateParsingHeaders
	stateParsingBody
	stateDone
)

// define buffer size
const bufferSize = 8

// end of line
const endOfLine = "\r\n"

func RequestFromReader(reader io.Reader) (*Request, error) {
	// define buffer
	buffer := make([]byte, bufferSize)

	// define read index
	readToIndex := 0

	request := &Request{state: stateInitialized, Headers: headers.NewHeaders(), Body: make([]byte, 0)}

	for request.state != stateDone {

		// check buffer is full
		if readToIndex == len(buffer) {
			// create new buffer with 2x buffer size
			copiedBuffer := make([]byte, 2*len(buffer))

			// copy old buffer data to new buffer
			copy(copiedBuffer, buffer)

			// replace buffer with new buffer
			buffer = copiedBuffer
		}

		// read io reader with buffer
		noOfReadLength, readerErr := reader.Read(buffer[readToIndex:])

		// if err
		if readerErr != nil && !errors.Is(readerErr, io.EOF) {
			// return err
			return nil, readerErr
		}

		// increase index to
		readToIndex += noOfReadLength

		// parse the byte
		noOfByteParsed, parsedErr := request.parse(buffer[:readToIndex])

		// if err
		if parsedErr != nil {
			// return err
			return nil, parsedErr
		}

		// move the leftover bytes to front
		copy(buffer, buffer[noOfByteParsed:readToIndex])

		// decrease the index
		readToIndex -= noOfByteParsed

		// if end of fun err from reader
		if errors.Is(readerErr, io.EOF) {

			// if state is not done yet
			if request.state != stateDone {

				// return incomplete request error
				return nil, fmt.Errorf("incomplete request, in state: %d", request.state)
			}

			break
		}

	}

	// return the request
	return request, nil

}

// add parse method in request struct
func (request *Request) parse(data []byte) (int, error) {
	// define total bytes parsed
	totalBytesParsed := 0

	// loop for multiple parses (Headers and Body)
	for request.state != stateDone {

		noOfByteParsed, err := request.parseOnce(data[totalBytesParsed:])

		// if err, return err
		if err != nil {
			return 0, err
		}

		// need more data
		if noOfByteParsed == 0 {
			break
		}

		totalBytesParsed += noOfByteParsed
	}

	return totalBytesParsed, nil
}

// add parse method in request struct
func (request *Request) parseOnce(data []byte) (int, error) {
	// check the state
	switch request.state {

	// if initialized
	case stateInitialized:
		//  parse the request as a string
		parsedRequestLine, noOfByte, err := parseRequestLine(string(data))

		// if err, return err
		if err != nil {
			return 0, err
		}

		// if no data, need more data
		if noOfByte == 0 {
			return 0, nil
		}

		// set request line in request struct
		request.RequestLine = *parsedRequestLine

		// set request state to header
		request.state = stateParsingHeaders

		// return no of byte
		return noOfByte, nil

		// if parsing headers state
	case stateParsingHeaders:
		// parse headers
		noOfByte, done, err := request.Headers.Parse(data)

		// if err
		if err != nil {
			// return err
			return 0, err
		}

		// if parsing done
		if done {
			// set state to parsing body
			request.state = stateParsingBody
		}

		// return no of byte parsed in header
		return noOfByte, nil

		// if parsing body
	case stateParsingBody:

		// get content length header value
		contentLengthValue, _ := request.Headers.Get("Content-Length")

		// if it is not set
		if contentLengthValue == "" {
			request.state = stateDone
			return 0, nil
		}

		// convert to number
		contentLength, convErr := strconv.Atoi(contentLengthValue)

		// if converting err
		if convErr != nil {
			return 0, fmt.Errorf("Content-Length is not a number %q", contentLengthValue)
		}

		// append data to body
		request.Body = append(request.Body, data...)

		// if body length is longer than content
		if len(request.Body) > contentLength {
			return 0, fmt.Errorf("body is longer than Content-Length %q", request.Body)

		}

		// if body length is equal to content length
		if len(request.Body) == contentLength {
			request.state = stateDone
		}

		// return no of byte
		return len(data), nil

	// if done
	case stateDone:
		return 0, errors.New("request has been parsed")

	// if other
	default:
		return 0, errors.New("invalid request state")

	}
}

func parseRequestLine(data string) (*RequestLine, int, error) {

	// find request text has new line "GET /coffee HTTP/1.1\r\n"
	idx := strings.Index(data, endOfLine)

	// if no, return nil (eg: "GET /coffee HT")
	if idx == -1 {
		return nil, 0, nil
	}

	// if yes, get the request line -> "GET /coffee HTTP/1.1"
	requestLine := data[:idx]

	// split into 3 parts: method, target, version
	requestParts := strings.Split(requestLine, " ")

	// if it has no 3 parts, return error
	if len(requestParts) != 3 {
		return nil, 0, fmt.Errorf("request line must have 3 parts: %q", requestParts)
	}

	// get method
	method := requestParts[0]

	// if no method, return error
	if method == "" {
		return nil, 0, fmt.Errorf("empty method: %q", method)
	}

	// if no http method, return error (GET, POST, PUT)
	for _, r := range method {
		if r < 'A' || r > 'Z' {
			return nil, 0, fmt.Errorf("invalid method: %q", method)
		}
	}

	// get target
	target := requestParts[1]

	// if no target, return error
	if target == "" {
		return nil, 0, fmt.Errorf("empty target: %q", target)
	}

	// get http version
	httpVersion := strings.Split(requestParts[2], "/")

	// if wrong format and version, return error (HTTP/1.1)
	if len(httpVersion) != 2 || httpVersion[0] != "HTTP" || httpVersion[1] != "1.1" {
		return nil, 0, fmt.Errorf("invalid version: %q", requestParts[2])
	}

	// get the read byte (no of character in requestLine + \r\n)
	noOfByteRead := idx + len(endOfLine)

	// return request struct, no of byte and err
	return &RequestLine{
		HttpVersion:   httpVersion[1],
		RequestTarget: target,
		Method:        method,
	}, noOfByteRead, nil

}
