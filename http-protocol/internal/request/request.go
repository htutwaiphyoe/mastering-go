package request

import (
	"errors"
	"io"
	"slices"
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

var METHODS = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

func parseRequestLine(requestLine string) (*RequestLine, error) {
	requestParts := strings.Split(requestLine, " ")

	if len(requestParts) != 3 {
		return nil, errors.New("Invalid method")
	}

	method := requestParts[0]

	if !slices.Contains(METHODS, method) {
		return nil, errors.New("Invalid method")
	}

	target := requestParts[1]

	httpVersion := strings.Split(requestParts[2], "/")

	if len(httpVersion) != 2 || httpVersion[0] != "HTTP" || httpVersion[1] != "1.1" {
		return nil, errors.New("Invalid version")
	}

	return &RequestLine{
		HttpVersion:   httpVersion[1],
		RequestTarget: target,
		Method:        method,
	}, nil

}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request, err := io.ReadAll(reader)

	if err != nil {
		return nil, err
	}

	requestLine := strings.Split(string(request), "\r\n")

	parsedRequestLine, err := parseRequestLine(requestLine[0])

	if err != nil {
		return nil, errors.New("Request Line failed")
	}

	return &Request{
		RequestLine: *parsedRequestLine,
	}, nil

}
