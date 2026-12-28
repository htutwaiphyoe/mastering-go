package headers

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

// map key value pair for header
type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

const endOfLine = "\r\n"

const fieldNamePattern = `^[A-Za-z0-9!#$%&'*+\-.^_` + "`" + `|~]+$`

var fieldNameRegex = regexp.MustCompile(fieldNamePattern)

// parse method to Headers map
func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	// find index of end of line
	idx := bytes.Index(data, []byte(endOfLine))

	// if not found
	if idx == -1 {
		// return need more data
		return 0, false, nil
	}

	// if found at start
	if idx == 0 {
		// return end of headers
		return 2, true, nil
	}

	// get field line
	fieldLine := string(data[:idx])

	// extract field name, value in field line (use Cut to extract first occurence of : eg: "Host: localhost:42069")
	fieldName, fieldValue, found := strings.Cut(fieldLine, ":")

	// if not found
	if !found {
		// return invalid header err
		return 0, false, fmt.Errorf("invalid header format %q", fieldLine)
	}

	// if empty or contains space or invalid character
	if !fieldNameRegex.MatchString(fieldName) {
		// return invalid header err
		return 0, false, fmt.Errorf("invalid header format %q", fieldLine)
	}

	key := strings.ToLower(fieldName)

	// trim field value to valid
	value := strings.TrimSpace(fieldValue)

	// set in the header map
	h[key] = value

	// no of read byte
	noOfBytes := idx + len(endOfLine)

	return noOfBytes, false, nil
}
