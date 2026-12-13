package request

import (
	"errors"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	// read request from io
	request, err := io.ReadAll(reader)

	// if error, return error
	if err != nil {
		return nil, err
	}

	// parse the request as a text
	parsedRequestLine, _, err := parseRequestLine(string(request))

	if err != nil {
		return nil, errors.New("request line failed")
	}

	if parsedRequestLine == nil {
		return nil, errors.New("incomplete request line")
	}

	return &Request{
		RequestLine: *parsedRequestLine,
	}, nil

}

func parseRequestLine(data string) (*RequestLine, int, error) {

	// find request text has new line "GET /coffee HTTP/1.1\r\n"
	idx := strings.Index(data, "\r\n")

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
		return nil, 0, errors.New("invalid request")
	}

	// get method
	method := requestParts[0]

	// if no method, return error
	if method == "" {
		return nil, 0, errors.New("invalid method")
	}

	// if no http method, return error (GET, POST, PUT)
	for _, r := range method {
		if r < 'A' || r > 'Z' {
			return nil, 0, errors.New("invalid method format")
		}
	}

	// get target
	target := requestParts[1]

	// if no target, return error
	if target == "" {
		return nil, 0, errors.New("invalid target")
	}

	// get http version
	httpVersion := strings.Split(requestParts[2], "/")

	// if wrong format and version, return error (HTTP/1.1)
	if len(httpVersion) != 2 || httpVersion[0] != "HTTP" || httpVersion[1] != "1.1" {
		return nil, 0, errors.New("invalid version")
	}

	// return request struct, no of byte and err
	return &RequestLine{
		HttpVersion:   httpVersion[1],
		RequestTarget: target,
		Method:        method,
	}, idx + 2, nil

}
