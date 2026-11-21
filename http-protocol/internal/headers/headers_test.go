package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParse(t *testing.T) {

	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Valid single header with extra whitespace
	headers = NewHeaders()
	data = []byte("Host:       localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 36, n)
	assert.False(t, done)

	// Test: Valid 2 headers with existing headers
	headers = NewHeaders()
	headers["Accept"] = "*/*"
	data = []byte("Host: localhost:42069\r\nUser-Agent: curl/7.81.0\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 23, n)
	assert.False(t, done)
	n, done, err = headers.Parse(data[n:])
	require.NoError(t, err)
	assert.Equal(t, 25, n)
	assert.False(t, done)
	assert.Equal(t, "*/*", headers["Accept"])
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, "curl/7.81.0", headers["user-agent"])

	// Test: Valid done
	headers = NewHeaders()
	data = []byte("\r\n{\"flavor\":\"dark mode\"}")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.True(t, done)
	assert.Empty(t, headers)

	// Test: Need more data (no CRLF yet)
	headers = NewHeaders()
	data = []byte("Host: localhost:42069")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
	assert.Empty(t, headers)

	// Test: Invalid space before colon
	headers = NewHeaders()
	data = []byte("Host : localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Invalid missing colon
	headers = NewHeaders()
	data = []byte("Host localhost\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Invalid empty field name
	headers = NewHeaders()
	data = []byte(": localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Valid empty value
	headers = NewHeaders()
	data = []byte("X-Empty:\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 10, n)
	assert.False(t, done)
	value, ok := headers["x-empty"]
	assert.True(t, ok)
	assert.Equal(t, "", value)

	// Test: Value keeps inner colons and spaces
	headers = NewHeaders()
	data = []byte("Referer: http://localhost:42069/a b\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "http://localhost:42069/a b", headers["referer"])
	assert.False(t, done)

	// Test: Capital letters in key are stored lowercase
	headers = NewHeaders()
	data = []byte("HoSt: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Same header in different case -> same key
	headers = NewHeaders()
	_, _, err = headers.Parse([]byte("CONTENT-LENGTH: 22\r\n"))
	require.NoError(t, err)
	assert.Equal(t, "22", headers["content-length"])
	assert.Len(t, headers, 1)

	// Test: Invalid character in header key
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Valid special characters in key
	headers = NewHeaders()
	data = []byte("X-Custom_Header.v1~!#$%&'*+^`|: ok\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "ok", headers["x-custom_header.v1~!#$%&'*+^`|"])
	assert.False(t, done)

	// Test: Invalid tab before colon
	headers = NewHeaders()
	data = []byte("Host\t: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)

	// Test: Invalid space inside key
	headers = NewHeaders()
	data = []byte("Ho st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)

	// Test: Invalid delimiter in key
	headers = NewHeaders()
	data = []byte("Host(): localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)

	// Test: Valid header with existing matching header
	headers = NewHeaders()
	headers["set-person"] = "lane-loves-go"
	data = []byte("Set-Person: prime-loves-zig\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "lane-loves-go, prime-loves-zig", headers["set-person"])
	assert.Equal(t, 29, n)
	assert.False(t, done)

	// Test: Valid 3 values over 3 Parse calls
	headers = NewHeaders()
	data = []byte("Set-Person: lane-loves-go\r\nSet-Person: prime-loves-zig\r\nSet-Person: tj-loves-ocaml\r\n\r\n")
	total := 0
	for {
		n, done, err = headers.Parse(data[total:])
		require.NoError(t, err)
		total += n
		if done {
			break
		}
	}
	assert.Equal(t, "lane-loves-go, prime-loves-zig, tj-loves-ocaml", headers["set-person"])
	assert.Equal(t, len(data), total)

	// Test: Same header in different case is combined
	headers = NewHeaders()
	headers["set-person"] = "a"
	data = []byte("SET-PERSON: b\r\n\r\n")
	_, _, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "a, b", headers["set-person"])

	// Test: Unrelated header is not combined
	headers = NewHeaders()
	headers["set-person"] = "lane-loves-go"
	data = []byte("Host: localhost:42069\r\n\r\n")
	_, _, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "lane-loves-go", headers["set-person"])
	assert.Equal(t, "localhost:42069", headers["host"])

	// Test: Existing empty value is still combined
	headers = NewHeaders()
	headers["x-empty"] = ""
	data = []byte("X-Empty: later\r\n\r\n")
	_, _, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, ", later", headers["x-empty"])

	// Test: Replace overrides instead of joining
	headers = NewHeaders()
	headers.Set("Content-Type", "text/plain")
	headers.Replace("Content-Type", "text/html")
	assert.Equal(t, "text/html", headers["content-type"])

	// Test: Replace on a missing key adds it
	headers = NewHeaders()
	headers.Replace("X-Custom", "  value  ")
	assert.Equal(t, "value", headers["x-custom"])

	// Test: Replace is case insensitive
	headers = NewHeaders()
	headers.Set("content-type", "text/plain")
	headers.Replace("CONTENT-TYPE", "text/html")
	assert.Equal(t, "text/html", headers["content-type"])
	assert.Len(t, headers, 1)
}
