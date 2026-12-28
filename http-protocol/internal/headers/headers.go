package headers

import (
	"bytes"
	"fmt"
	"strings"
)

// map key value pair for header
type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

const endOfLine = "\r\n"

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

	// if empty or contains space
	if fieldName == "" || strings.HasPrefix(fieldName, " ") || strings.HasSuffix(fieldName, " ") {
		// return invalid header err
		return 0, false, fmt.Errorf("invalid header format %q", fieldLine)
	}

	// trim field value to valid
	fieldValue = strings.TrimSpace(fieldValue)

	// set in the header map
	h[fieldName] = fieldValue

	// no of read byte
	noOfBytes := idx + len(endOfLine)

	return noOfBytes, false, nil
}
