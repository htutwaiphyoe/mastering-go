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

func parseRequestLine(requestLine string) (*RequestLine, error) {
	requestParts := strings.Split(requestLine, " ")

	if len(requestParts) != 3 {
		return nil, errors.New("Invalid method")
	}

	method := requestParts[0]

	if method == "" {
		return nil, errors.New("Invalid method")
	}

	for _, r := range method {
		if r < 'A' || r > 'Z' {
			return nil, errors.New("Invalid method")
		}
	}

	target := requestParts[1]

	if target == "" {
		return nil, errors.New("Invalid target")
	}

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
