# Learn the HTTP Protocol in Go

[Course](https://www.boot.dev/courses/learn-http-protocol-golang)

## Certificate

Completed on December 29, 2026 🎉 ([verify on Boot.dev](https://www.boot.dev/certificates/f429059e-0bfe-48b1-9b00-87f1e97691f7))

![Boot.dev certificate of completion - Learn the HTTP Protocol in Go](certificate.png)

Goal -> build our own HTTP/1.1 on top of Go's TCP (`net`), no `net/http`

## Chapter 1 - HTTP Stream

Big idea -> network data = **stream of bytes**, arrives in random-sized chunks, not neat lines

Practice on a file first -> file is also a stream (`io.ReadCloser`)

### Step 1 - Read a file in 8-byte chunks

- `os.Open("./messages.txt")` -> `*os.File`
- `buffer := make([]byte, 8)` -> read 8 bytes at a time (fake "packets")
- `n, err := file.Read(buffer)` -> `n` = bytes actually read, use `buffer[:n]` (not whole buffer)
- `err == io.EOF` -> end of file, stop the loop
- other `err` -> real error -> `log.Fatal(err)`
- `defer file.Close()`

### Step 2 - Read lines from chunks

Problem -> a chunk can end in the middle of a line, or hold many `\n`

- keep the unfinished text in `part`
- chunk has no `\n` -> `part = part + chunk`
- chunk has `\n` -> `strings.Split(chunk, "\n")`
  - every piece except the last = end of a line -> send `part + p`, then `part = ""`
  - last piece = start of the next line -> `part = parts[len(parts)-1]`
- at EOF -> send `part` only if not empty (file may not end with `\n`)

Bugs I hit:

| Bug | Why | Fix |
|-----|-----|-----|
| lines lost (`a\nb\nc\nd\n` -> only `a`, `b`) | only used `parts[0]` and `parts[1]` | loop over all pieces except the last |
| `ab`, `abcd`, `abef` | added `part` to **every** piece | `part = ""` after the first send |
| lines cut short | sent only `part`, dropped `p` | send `part + p` |
| extra empty `read:` at the end | sent `part` at EOF even when `""` | `if part != ""` |

Tip -> test with short lines (`hello\nab\ncd\nef\n`): many `\n` in one 8-byte chunk shows the bugs, long lines hide them

### Step 3 - `getLinesChannel` (channels + goroutine)

```go
func getLinesChannel(file io.ReadCloser) <-chan string {
	line := make(chan string)

	go func() {
		defer file.Close()
		defer close(line)
		// read loop from step 2, send with: line <- ...
	}()

	return line
}
```

```go
for line := range getLinesChannel(file) {
	fmt.Printf("read: %s\n", line)
}
```

- return type `<-chan string` -> receive-only channel for the caller
- `line <- x` (send) on an unbuffered channel -> **waits** until someone receives
- `for x := range ch` -> receives until the channel is **closed**

Why `go func()`?

- without it -> function sends before it returns -> `main` still waiting for the call -> nobody receives
- -> `fatal error: all goroutines are asleep - deadlock!`
- with it -> function returns the channel at once, goroutine sends in the background, `main` receives
- `go getLinesChannel(file)` from `main` is wrong -> `go` throws the return value away

Why `close(line)`?

- `range` only stops when the channel is closed
- no close -> `main` waits for a line that never comes -> deadlock
- rule -> **the sender closes**, so `defer close(line)` lives inside the goroutine
- `defer` outside the goroutine -> runs when the function returns -> closes too early

## Chapter 2 - TCP

We build HTTP, not TCP -> use Go's TCP (`net`)

### Step 4 - Read lines from a TCP connection

- remove all file logic (`os.Open`, `os` import)
- `net.Listen("tcp", ":42069")` -> listener
- `defer listener.Close()`
- infinite `for` loop:
  - `listener.Accept()` -> waits for a client -> `net.Conn`
  - print `Connection accepted`
  - `range getLinesChannel(connection)` -> `fmt.Println(line)` (no extra formatting)
  - channel closed (client hung up -> `io.EOF`) -> print `Connection closed`
- `net.Conn` is also an `io.ReadCloser` -> `getLinesChannel` works **unchanged**
- `getLinesChannel` closes the connection (`defer file.Close()`)

Run:

```bash
# terminal 1 - server, copy stdout to a file
go run . | tee /tmp/tcp.txt

# terminal 2 - client, type lines + Enter
nc localhost 42069
```

- `Ctrl+C` in `nc` -> server prints `Connection closed`, then waits for the next client
- `Ctrl+C` in server -> stop
- one connection at a time -> a 2nd `nc` waits until the 1st disconnects (loop is busy in `range`)

### Step 5 - Move into `cmd/tcplistener`

- `main.go` -> `cmd/tcplistener/main.go` (code unchanged)
- Go convention -> each program (`package main`) gets its own folder under `cmd/`
- room for more programs later, each in `cmd/<name>/`
- folder name = binary name (`go build ./cmd/tcplistener` -> `tcplistener`)

Run from the module root (where `go.mod` is):

```bash
go run ./cmd/tcplistener | tee /tmp/tcp.txt
```

### Step 6 - UDP sender (`cmd/udpsender`)

UDP -> no connection, no guarantees, just fire packets at an address

- `net.ResolveUDPAddr("udp", "localhost:42069")` -> `*net.UDPAddr`
  - sender needs a host to send **to** -> `localhost:42069`, not `:42069`
- `net.DialUDP("udp", nil, address)` -> `*net.UDPConn`
  - `nil` = let Go pick my local address
  - "dial" does not connect anything, it only remembers where to send
- `defer connection.Close()`
- `bufio.NewReader(os.Stdin)` -> read what I type
- infinite `for` loop:
  - print a prompt `> ` (`fmt.Print`, no newline -> `> hello` on one line)
  - `reader.ReadString('\n')` -> one line, **includes** the `\n`
  - `connection.Write([]byte(str))` -> send it
  - `Ctrl+D` -> `io.EOF` from `ReadString` -> normal way to quit
- `Write` returns `(n, err)` -> skip the count with `_`, but still check `err`

Run:

```bash
# terminal 1 - UDP listener (-u = UDP, tcplistener won't work, it's TCP)
nc -u -l 42069

# terminal 2 - sender
go run ./cmd/udpsender
```

TCP vs UDP:

| | TCP | UDP |
|---|-----|-----|
| connection | yes (`Accept`, closed) | no |
| delivery | guaranteed, in order | maybe, any order |
| nobody listening | error | silently lost, no error |
| speed | slower (handshake, acks) | faster |
| used for | HTTP/1.1, HTTP/2 | video, games, DNS, HTTP/3 (QUIC) |

-> HTTP/1.1 runs on TCP because a web page must arrive complete and in order

## Chapter 3 - TCP to HTTP

HTTP/1.1 -> text based protocol over TCP

- plain text is binary -> HTTP is just bytes on a TCP stream
- message too big for one packet -> TCP splits it, puts it back **in order** and **complete**

### Step 7 - HTTP-message format

From RFC 9112 Section 2.1:

```text
start-line CRLF
*( field-line CRLF )
CRLF
[ message-body ]
```

- CRLF = `\r\n` (carriage return + line feed) -> HTTP (and Windows) newline
- memory trick -> `\r\n` = "Registered Nurse"

| Part | Example | Meaning |
|------|---------|---------|
| `start-line CRLF` | `GET /coffee HTTP/1.1` | request line (request) or status line (response) |
| `*( field-line CRLF )` | `Host: localhost:42069` | 0 or more headers, key-value pairs |
| `CRLF` | (empty line) | end of headers |
| `[ message-body ]` | `{"name": "TheHTTPagen"}` | body, optional |

- requests and responses use the same format, different contents

Run:

```bash
# terminal 1 - listener, save the raw request
go run ./cmd/tcplistener | tee /tmp/rawget.http

# terminal 2 - real HTTP request
curl http://localhost:42069/coffee
```

- `curl` hangs -> tcplistener only reads, never sends a response
- kill both -> `/tmp/rawget.http` = raw HTTP request from curl

What I got (`cat -e` shows `\r` as `^M`, `\n` as `$`):

```text
Connection accepted$
GET /coffee HTTP/1.1^M$
Host: localhost:42069^M$
User-Agent: curl/8.7.1^M$
Accept: */*^M$
^M$
Connection closed$
```

- line 1 -> start-line (method, path, version)
- next 3 -> headers
- `^M$` alone -> the empty CRLF line = end of headers, no body (GET)
- my `getLinesChannel` splits on `\n` only -> every line still ends with `\r`

[RFC 9110 - HTTP Semantics](https://www.rfc-editor.org/info/rfc9110/)

[RFC 9112 - Message Format](https://datatracker.ietf.org/doc/html/rfc9112#name-message-format)

### Step 8 - The RFCs

We build **HTTP/1.1** (not HTTP/2 or HTTP/3)

RFC = "Request for Comments" -> the official spec documents

| RFC | What | Status |
|-----|------|--------|
| [RFC 2616](https://datatracker.ietf.org/doc/html/rfc2616) | original HTTP/1.1 | deprecated by 7231 |
| [RFC 7231](https://datatracker.ietf.org/doc/html/rfc7231) | widely referenced, verbose | obsoleted by 9110 |
| [RFC 9110](https://datatracker.ietf.org/doc/html/rfc9110) | HTTP **semantics** (what methods, status codes, headers mean) | current, used in course |
| [RFC 9112](https://datatracker.ietf.org/doc/html/rfc9112) | HTTP/1.1 **message format** (how the bytes look) | current, used in course |

- 9110 + 9112 -> better split of information
- 9112 -> short and to the point, but assumes you know 9110
- read order -> 9112 for format, look up 9110 when a word is unclear

### Step 9 - HTTP POST

Run:

```bash
# terminal 1 - listener, save the raw request
go run ./cmd/tcplistener | tee /tmp/rawpost.http

# terminal 2 - POST with a JSON body
curl -X POST -H "Content-Type: application/json" -d '{"flavor":"dark mode"}' http://localhost:42069/coffee
```

- `-X POST` -> method, `-H` -> add a header, `-d` -> body
- curl hangs -> listener shows request line + headers, but **no body yet**
  - body has no `\n` at the end -> stays in `part` in `getLinesChannel`
  - only sent at `io.EOF` -> when curl closes the connection
- order matters:
  1. `Ctrl+C` curl first -> listener prints body + `Connection closed`
  2. then `Ctrl+C` listener
  - listener killed first -> body lost (my first try)

What I got (`cat -e`):

```text
Connection accepted$
POST /coffee HTTP/1.1^M$
Host: localhost:42069^M$
User-Agent: curl/8.7.1^M$
Accept: */*^M$
Content-Type: application/json^M$
Content-Length: 22^M$
^M$
{"flavor":"dark mode"}$
Connection closed$
```

- new headers vs GET:
  - `Content-Type: application/json` -> what the body is
  - `Content-Length: 22` -> body size in bytes (`{"flavor":"dark mode"}` = 22)
- body has **no** CRLF at the end -> the server knows where it ends from `Content-Length`, not from a newline

### Step 10 - cURL (4 parts of every HTTP message)

curl -> command line tool for making HTTP requests

```text
start-line CRLF
*( field-line CRLF )
CRLF
[ message-body ]
```

| Part | GET | POST |
|------|-----|------|
| start-line | `GET /coffee HTTP/1.1` | `POST /coffee HTTP/1.1` |
| field-lines (headers) | 3 | 5 (+ `Content-Type`, `Content-Length`) |
| CRLF | empty line | empty line |
| message-body | empty | `{"flavor":"dark mode"}` |

- same 4 parts for every request and response, only the contents change

## Chapter 4 - Requests

Goal -> turn raw HTTP text into a Go struct

```go
type Request struct {
	RequestLine RequestLine
	Headers     map[string]string // later
	Body        []byte            // later
}
```

### Step 11 - Parse the request-line (`internal/request`)

Request-line = start-line of a **request** (response has a status-line)

```text
HTTP-version  = HTTP-name "/" DIGIT "." DIGIT
HTTP-name     = %s"HTTP"
request-line  = method SP request-target SP HTTP-version
```

- `SP` = one space -> always **3 parts**: `GET /coffee HTTP/1.1`

Package layout:

- `internal/request/request.go` + `request_test.go`
- `internal/` -> only this module can import it
- package `request`, no `func main()` (that lives in `cmd/`)
- exported = capital first letter (`Request`, `RequestFromReader`), private = lowercase (`parseRequestLine`)

```go
type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error)
func parseRequestLine(line string) (*RequestLine, error)
```

Steps:

- `io.ReadAll(reader)` -> slurp everything into memory (fine for now)
- `strings.Split(string(data), "\r\n")` -> HTTP newline is CRLF, first piece = request-line
- `strings.Split(line, " ")` -> must be exactly 3 parts (`!= 3`, not `> 3`)
- method -> not empty, every char in `'A'..'Z'` (`r < 'A' || r > 'Z'` -> error)
- target -> not empty
- version -> split `HTTP/1.1` on `/` -> 2 pieces, `HTTP` and `1.1` -> store `"1.1"`
- return `&Request{RequestLine: *requestLine}, nil`

Bugs I hit:

| Bug | Why | Fix |
|-----|-----|-----|
| `syntax error: non-declaration statement outside function body` | package-level var without `var` | `var methods = ...` |
| `not enough return values` | returned `RequestLine` for `(*RequestLine, error)` | `return &RequestLine{...}, nil` |
| panic on `GET /coffee` | checked `> 3` parts, `parts[2]` out of range | `len(parts) != 3` |
| panic: nil pointer dereference | ignored `err`, then `*nil` | `if err != nil { return nil, err }` before using the result |
| `HTTP/2.0` and `FOO/1.1` accepted | `a != x && b != y` -> rejects only if **both** wrong | `\|\|` -> reject if **either** is wrong |
| `OPTIONS`, `HEAD` rejected | fixed list `GET, POST, PUT, PATCH, DELETE` | check characters, not a list |
| `G3T`, `GET!`, `/COFFEE` accepted | `unicode.IsLower` -> "not lowercase" != "capital letter" | check for capitals instead |
| `GÉT` accepted | `unicode.IsUpper` accepts non-ASCII capitals | `r < 'A' \|\| r > 'Z'` (ASCII only) |
| `" / HTTP/1.1"` accepted, method `""` | loop over `""` runs 0 times -> nothing rejected | `if method == ""` (same for target) |

Go notes:

- never name a variable `error` -> hides the built-in `error` type, use `err`
- always check `err` before using the other return value (it may be `nil`)
- return the real `err` (or wrap: `fmt.Errorf("parse: %w", err)`), don't replace it -> keeps the reason
- `&T{}` = pointer to a new struct, `*p` = the value a pointer points to

Tests (`testify`):

- `require.X` -> stops the test on failure (use before touching `r`)
- `assert.X` -> records failure, keeps going
- input via `strings.NewReader("GET / HTTP/1.1\r\n...")` -> `io.Reader` from a string
- cases: good GET, GET with path, POST with path, wrong number of parts, method out of order, bad version
- edge cases: lowercase / digit / symbol / non-ASCII method, empty method, empty target, too many / too few parts, version without `/`, wrong protocol name, double space, empty request, query string, `OPTIONS`, `HEAD`
- `'A'` (single quotes) = rune, compared by number (`A` = 65, `Z` = 90)
- `:=` twice for the same vars in one func -> `no new variables on left side of :=` -> use `=`

```bash
go test ./internal/request/
```

### Step 12 - Parsing a stream

TCP -> data in order, but **not complete** -> may get `GE`, then `T /coffee HT`, then `TP/1.1\r\n`

-> parser must say "not done yet, give me more" instead of failing

Same idea as `part` in `getLinesChannel`, but split into 2 jobs:

| Job | Where |
|-----|-------|
| read chunks, keep unfinished bytes, drop used bytes | `RequestFromReader` |
| "is there a full line yet?" -> parse it, say how many bytes used | `parseRequestLine` |
| decide what to parse based on state | `parse` |

#### 12.1 - `parseRequestLine` returns bytes consumed

```go
func parseRequestLine(data string) (*RequestLine, int, error)
```

- `idx := strings.Index(data, "\r\n")` -> position of CRLF, `-1` if not found
  - not found -> `return nil, 0, nil` -> **not an error**, just need more data
  - found -> parse only `data[:idx]`, return `idx + 2` (line + `\r\n`)
- `strings.ContainsAny(s, "\r\n")` is wrong here -> means `\r` **or** `\n`, and gives no position
- no loop, no reading inside -> only looks at the bytes it's given

#### 12.2 - Parser state

```go
type Request struct {
	RequestLine RequestLine
	state       int // lowercase = private
}

const (
	stateInitialized = iota // 0
	stateDone               // 1
)
```

- `iota` -> counts from 0 inside `const ( ... )` -> Go's simple "enum"

#### 12.3 - `parse` method

```go
func (r *Request) parse(data []byte) (int, error)
```

- `(r *Request)` -> method on `Request`, pointer so `r.state = ...` changes the real request
- `switch r.state`:
  - initialized -> `parseRequestLine(string(data))`
    - error -> return it
    - `0` bytes -> `return 0, nil` (need more data)
    - else -> save `RequestLine`, `state = stateDone`, return bytes used
  - done -> error "trying to read data in a done state"
  - default -> error "unknown state"

#### 12.4 - `RequestFromReader` read loop (no more `io.ReadAll`)

```go
const bufferSize = 8

buffer := make([]byte, bufferSize)
readToIndex := 0
request := &Request{state: stateInitialized}

for request.state != stateDone {
	// 1. buffer full -> grow 2x, copy old data
	// 2. n, readerErr := reader.Read(buffer[readToIndex:])
	// 3. real error (not EOF) -> return it
	// 4. readToIndex += n
	// 5. parsed, err := request.parse(buffer[:readToIndex])
	// 6. copy(buffer, buffer[parsed:readToIndex])  -> leftover to the front
	// 7. readToIndex -= parsed
	// 8. EOF -> state != done ? "incomplete request" : break
}
return request, nil
```

- `buffer[readToIndex:]` -> read into the **empty** part
- `buffer[:readToIndex]` -> parse only the **filled** part
- `\r` and `\n` in different chunks -> fine, `strings.Index` searches everything collected so far
- separate names `readerErr` / `parsedErr` -> one `err` gets overwritten by the next call

EOF -> **check** the state, don't **set** it:

- EOF = "sender stopped", not "request complete"
- only `parse` knows if it found a full line -> only `parse` sets `stateDone`
- handle EOF **after** parsing -> `io.Reader` may return the last bytes **and** `io.EOF` in one call

| Input | set `state = done` on EOF (course tip) | check state on EOF |
|-------|-------------------------------------|--------------------|
| `""` | empty request, no error ❌ | `incomplete request` ✅ |
| `GET / HTTP/1.1` (no `\r\n`) | empty request, no error ❌ | `incomplete request` ✅ |
| last bytes + EOF in one `Read` | bytes lost ❌ | parsed ✅ |
| good request | ✅ | ✅ |

Bugs I hit:

| Bug | Why | Fix |
|-----|-----|-----|
| `assignment mismatch: 2 variables but parseRequestLine returns 3 values` | new return value | `line, _, err := ...` |
| panic: nil pointer on empty request | `nil, 0, nil` -> `*nil` | `if line == nil` -> error |
| every good request -> `incomplete request line` | `HasPrefix(target, "/")` rejected `/coffee` + `nil` check before `err` hid it | `!HasPrefix`, check `err` first |
| removed empty method / target checks -> tests fail | loop over `""` runs 0 times | keep `== ""` checks |
| `undefined: parsedRequestLine` | old `return` left after rewrite | `return request, nil` |
| every EOF -> error `EOF` | set `stateDone` but no `break`, fell into `err != nil` | handle EOF separately |
| empty request -> no error | `state = stateDone` on EOF | check `state != stateDone` -> error |

Chunk tests (`TestRequestChunkParse`):

- `chunkReader` -> fake reader that returns `numBytesPerRead` bytes per `Read` -> simulates network chunks
- test sizes from 1 to the whole request
- `strings.NewReader` tests still pass -> one big chunk

### Step 13 - Refactor (ideas from the course solution)

Compared my code with the course solution -> mine was **more correct**, theirs **better organised**

Taken from the course:

- typed enum -> `type requestState int` + `stateInitialized requestState = iota` -> can't mix up with any `int`
- `errors.Is(err, io.EOF)` instead of `err == io.EOF` -> also matches a **wrapped** EOF
- `fmt.Errorf("invalid method: %q", method)` -> error shows the bad value (`%q` adds quotes, keeps `""` visible)
- `idx + len(endOfLine)` instead of `idx + 2` -> the number explains itself

Kept from mine (course solution gets these wrong):

| Case | Course | Mine |
|------|--------|------|
| last bytes + EOF in one `Read` | handles EOF before using the bytes -> lost | uses bytes first |
| empty method `" / HTTP/1.1"` | accepted | error |
| empty target `"GET  HTTP/1.1"` | accepted | error |

Not done (optional): `bytes.Index` on `[]byte` (no string copy per call), split into `parseRequestLine` + `requestLineFromString`

### Step 14 - Connect the parsing (`cmd/tcplistener`)

Use the parser in the real server instead of printing raw lines

- delete `getLinesChannel` + its print loop (+ unused `io`, `strings` imports)
- import `"http-protocol/internal/request"` -> module name from `go.mod` + folder
- `req, err := request.RequestFromReader(connection)` -> `net.Conn` is an `io.Reader`
- print:

```text
Request line:
- Method: GET
- Target: /prime/agen
- Version: 1.1
```

- `connection.RemoteAddr()` -> who connected (`[::1]:54521` = localhost IPv6 + client port)
- name the variable `req`, not `request` -> `request` would hide the package

Run:

```bash
go run ./cmd/tcplistener | tee /tmp/requestline.txt
curl http://localhost:42069/prime/agen
```

Notes:

- `RequestFromReader` returns as soon as the request line is parsed -> doesn't wait for EOF
- connection is never closed (kept on purpose for now):
  - curl waits for a response forever -> a 2nd curl in the **same terminal** never runs
  - open connections pile up (file descriptors)
  - old `getLinesChannel` closed it with `defer file.Close()` -> deleting it removed the close
  - fix later: `connection.Close()` after printing (not `defer` -> inside a `for` loop it waits for `main` to return)
- `log.Fatalf` on a parse error -> one bad request stops the whole server (same as the course solution)

## Chapter 5 - Headers

### Step 15 - Parse headers (`internal/headers`)

RFC calls them **field lines**:

```text
field-line = field-name ":" OWS field-value OWS
```

- `OWS` = optional whitespace -> any amount around the **value**
- **no** whitespace before the name, **no** whitespace between name and `:`

```text
'Host: localhost:42069'            valid
'Host:      localhost:42069    '   valid
'Host : localhost:42069'           invalid
'      Host: localhost:42069'      invalid
```

Separate package -> used for parsing requests **and** building responses later

```go
type Headers map[string]string

func NewHeaders() Headers { return make(Headers) }

func (h Headers) Parse(data []byte) (n int, done bool, err error)
```

- `make(Headers)` -> a `nil` map panics on write
- map receiver without `*` -> a map is already a reference, writes stick (unlike `*Request`)

`Parse` -> **one** header per call, called again and again:

- no `\r\n` -> `0, false, nil` (need more data)
- `\r\n` at index 0 -> `2, true, nil` (empty line = end of headers)
- `strings.Cut(line, ":")` -> split at the **first** colon only -> `Host: localhost:42069` keeps its port
- no colon / bad name -> `0, false, err`
- value -> `strings.TrimSpace`
- `h[key] = value`, return `idx + len(endOfLine), false, nil`
- `done = true` **only** when the data starts with `\r\n`

`n = 23` for `"Host: localhost:42069\r\n\r\n"` -> 21 chars + `\r\n`, the 2nd `\r\n` is for the next call

Tests: valid single header, extra whitespace, 2 headers with existing ones (2 calls, `data[n:]`), done, invalid spacing, need more data, space before colon, missing colon, empty name, empty value, value with inner colons

### Step 16 - Constraints (case + valid characters)

Field names are **case-insensitive** -> `Content-Length` = `content-length` -> store lowercase

- `key := strings.ToLower(fieldName)` -> why header objects usually have a `.Get` method

Valid characters (RFC 9110 5.6.2):

```text
field-name = token
token      = 1*tchar
tchar      = "!" / "#" / "$" / "%" / "&" / "'" / "*" / "+" / "-" / "." /
             "^" / "_" / "`" / "|" / "~" / DIGIT / ALPHA
```

- `A-Z a-z 0-9` + `` ! # $ % & ' * + - . ^ _ ` | ~ ``, at least 1 char

Regex, compiled **once** at package level:

```go
const fieldNamePattern = `^[A-Za-z0-9!#$%&'*+\-.^_` + "`" + `|~]+$`

var fieldNameRegex = regexp.MustCompile(fieldNamePattern)

if !fieldNameRegex.MatchString(fieldName) { ... error ... }
```

- raw string can't contain a backtick -> `` + "`" + ``
- `+` = at least 1 char -> covers empty name
- space / tab not allowed -> replaces the old `HasPrefix` / `HasSuffix` space checks, also rejects tabs and `Ho st`
- `MustCompile` inside `Parse` -> rebuilt on every header line -> move to a package `var`

Bugs I hit:

| Bug | Why | Fix |
|-----|-----|-----|
| every valid header -> error | `MatchString` without `!` -> rejected **matching** names | `!fieldNameRegex.MatchString(...)` |
| 6 tests fail after lowercasing | tests looked up `headers["Host"]` | `headers["host"]` (keys set directly by the test stay as they are) |

Tests added: mixed-case key stored lowercase (`HoSt`), same header in 2 cases -> 1 key, invalid char `H©st`, all valid specials in one key, tab before colon, space inside key, delimiter `Host()`

### Step 17 - Multiple values

Same header more than once is **valid** (RFC 9110 5.2):

```text
Set-Person: lane-loves-go
Set-Person: prime-loves-zig
Set-Person: tj-loves-ocaml
```

-> combine into one value, separated by `", "`:

```text
set-person = "lane-loves-go, prime-loves-zig, tj-loves-ocaml"
```

`Set` method -> one place for the "lowercase + combine" rule (reused later when building responses):

```go
func (h Headers) Set(key, value string) {
	key = strings.ToLower(key)
	value = strings.TrimSpace(value)

	if existing, ok := h[key]; ok {
		value = strings.Join([]string{existing, value}, ", ")
	}

	h[key] = value
}
```

- `Parse` validates the name, then calls `h.Set(fieldName, fieldValue)`
- `existing, ok := h[key]` -> `ok` = key exists, **even if its value is `""`**

| Existing | New line | `h[key] != ""` | `existing, ok := h[key]` |
|----------|----------|----------------|--------------------------|
| none | `X: a` | `a` | `a` |
| `x = "a"` | `X: b` | `a, b` | `a, b` |
| `x = ""` | `X: later` | `later` (empty one lost) | `, later` (both kept) |

Bugs I hit:

| Bug | Why | Fix |
|-----|-----|-----|
| `lane-loves-goprime-loves-zig` | joined with nothing | add `", "` |
| existing empty value overwritten | `h[key] != ""` can't tell "missing" from "empty" | `existing, ok := h[key]` |
| 10 tests fail: `" localhost:42069"` | `TrimSpace` only inside `if ok` -> first value never trimmed | trim **before** the `if` |

Course solution vs mine:

- course `validTokens("")` -> loop runs 0 times -> **empty name accepted** (`": x"` -> key `""`) -> my regex `+` rejects it
- course rejects spaces with `ContainsAny`, then `TrimSpace(key)` -> dead code
- took from the course: the `Set` method

Tests added: existing matching header, 3 values over 3 `Parse` calls (loop until `done`), same header different case combined, unrelated header not combined, existing empty value combined

### Step 18 - Add headers to the request parser

Hook `headers.Parse` into the request state machine

```go
type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	state       requestState
}

const (
	stateInitialized requestState = iota // parse request line
	stateParsingHeaders                  // parse headers, one line at a time
	stateDone
)
```

- `Headers: headers.NewHeaders()` when creating the request -> a `nil` map panics on the first `Set`
- request line done -> `stateParsingHeaders` (not `stateDone` anymore)
- headers `done` (empty `\r\n` line) -> `stateDone`

`parse` + `parseOnce`:

- request line -> always parsed in **one** go
- headers -> **many** lines, one chunk can hold several -> `Headers.Parse` only does one line per call
- -> `parse` loops, `parseOnce` does one step (the old `switch`)

```go
func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.state != stateDone {
		n, err := r.parseOnce(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		if n == 0 {
			break // no complete line left -> need more data
		}
		totalBytesParsed += n
	}
	return totalBytesParsed, nil
}
```

```go
case stateParsingHeaders:
	n, done, err := r.Headers.Parse(data)
	if err != nil {
		return 0, err
	}
	if done {
		r.state = stateDone
	}
	return n, nil // n = 2 for the empty line -> read loop drops it too
```

- `n == 0` -> **stop**, not an error -> without the `break` the loop spins forever on a half line
- `data[totalBytesParsed:]` -> each step starts after what's already parsed
- read loop in `RequestFromReader` unchanged
- missing end of headers -> EOF while `stateParsingHeaders` -> existing `incomplete request` check catches it

Bugs I hit:

| Bug | Why | Fix |
|-----|-----|-----|
| `r.Headers undefined` | test used the field before adding it | add `Headers headers.Headers` |
| `invalid header format "GET / HTTP/1.1"` | `totalBytesParsed` never increased -> every step re-read the request line | `totalBytesParsed += n` |
| (would panic) `assignment to entry in nil map` | `Headers` never created | `headers.NewHeaders()` in `RequestFromReader` |

Course solution vs mine:

- same logic; loop order `total += n` then `if n == 0` vs mine `if n == 0` then `total += n` -> same result (adding 0)
- course EOF error includes the state -> `incomplete request, in state: 1` -> tells where it stopped
- still mine only: bytes + EOF in one `Read` parsed, empty method / target rejected

Tests (`TestHeadersParse` in `request`, from the course): standard headers, empty headers, malformed header, duplicate headers (`"localhost:42069, duplicate:8080"`), case insensitive headers, missing end of headers -> also checked every chunk size 1..79

### Step 19 - Live headers (`cmd/tcplistener`)

Print the parsed headers from a real request

```go
fmt.Println("Headers:")
for key, value := range req.Headers {
	fmt.Printf("- %s: %s\n", key, value)
}
```

Run:

```bash
go run ./cmd/tcplistener | tee /tmp/headers.txt
curl http://localhost:42069/use-neovim-btw
```

Output:

```text
Request line:
- Method: GET
- Target: /use-neovim-btw
- Version: 1.1
Headers:
- host: localhost:42069
- user-agent: curl/8.7.1
- accept: */*
```

- keys are lowercase -> `Set` lowercases them
- Go **shuffles map order** on purpose -> `range` over a map can print headers in a different order each run
- stable order (optional): `for _, key := range slices.Sorted(maps.Keys(req.Headers))` (Go 1.23+)
- connection still not closed -> curl hangs, `Ctrl+C` it

### Step 20 - Parsing the body (`internal/request`)

New state between headers and done

```go
const (
	stateInitialized requestState = iota
	stateParsingHeaders
	stateParsingBody
	stateDone
)
```

- headers done -> `stateParsingBody` (not `stateDone`)
- `Request` gets `Body []byte`, starts as `make([]byte, 0)`
- `headers.Get(key)` -> lowercases the key, returns `(value, ok)`

Body case:

```go
contentLengthValue, _ := request.Headers.Get("Content-Length")
if contentLengthValue == "" { // no body
	request.state = stateDone
	return 0, nil
}
contentLength, convErr := strconv.Atoi(contentLengthValue)
if convErr != nil {
	return 0, fmt.Errorf("Content-Length is not a number %q", contentLengthValue)
}
request.Body = append(request.Body, data...)
if len(request.Body) > contentLength {
	return 0, fmt.Errorf("body is longer than Content-Length %q", request.Body)
}
if len(request.Body) == contentLength {
	request.state = stateDone
}
return len(data), nil
```

- no Content-Length -> no body, done
- `append` returns a new slice -> must store it: `request.Body = append(...)`
- consume all bytes -> `return len(data)`
- body shorter than Content-Length + EOF -> `incomplete request` error
- longer body only caught if the extra bytes come in the same read that completes it
- empty `Content-Length:` treated as no body (lenient; course rejects it with `!ok`)

Tests (`TestBodyParse`): standard body, empty body (0 / no Content-Length), body shorter, no Content-Length but body exists, body longer, invalid Content-Length, `CONTENT-LENGTH` caps, every chunk size 1..len

### Step 21 - Live body (`cmd/tcplistener`)

Print the body from a real request

```go
fmt.Println("Body:")
fmt.Println(string(req.Body))
```

Run:

```bash
go run ./cmd/tcplistener | tee /tmp/body.txt
curl -X POST http://localhost:42069/coffee \
-H 'Content-Type: application/json' \
-d '{"type": "dark mode", "size": "medium"}'
```

Output:

```text
Accepted connection from [::1]:61309
Request line:
- Method: POST
- Target: /coffee
- Version: 1.1
Headers:
- host: localhost:42069
- user-agent: curl/8.7.1
- accept: */*
- content-type: application/json
- content-length: 39
Body:
{"type": "dark mode", "size": "medium"}
```

- `string(req.Body)` -> `[]byte` would print as numbers
- curl `-d` adds `Content-Length` by itself -> parser knows where the body ends
- body printed even though the connection stays open -> Content-Length says done, no need to wait for EOF
- no `-d` (plain GET) -> no Content-Length -> empty body

### Step 22 - Server (`internal/server`, `cmd/httpserver`)

From tcplistener to a real HTTP server -> same hard-coded response for every request

```go
type Server struct {
	listener net.Listener
	closed   atomic.Bool
}
```

- `Serve(port)` -> `net.Listen`, start `go s.listen()`, return right away
- `listen()` -> endless `Accept` loop, `go s.handle(conn)` per connection
- Accept error after `Close` -> `closed.Load()` is true -> `return` (normal shutdown); other errors -> log + `continue`, never `log.Fatal`
- `Close()` -> `closed.Store(true)` first, then close the listener
- `atomic.Bool` -> `Close` (main goroutine) and `listen` (another goroutine) touch it at the same time
- `handle` -> `defer conn.Close()` (tells the client the response is done, no hanging) + write the response

```go
response := "HTTP/1.1 200 OK\r\n" +
	"Content-Type: text/plain\r\n" +
	"Content-Length: 13\r\n" +
	"\r\n" +
	"Hello World!\n"
```

- `\r\n` for protocol lines, the body is plain data -> `"Hello World!\n"` = 13 bytes
- `fmt.Fprint(conn, ...)` writes to the client, `fmt.Println` only prints on the server

`main` keeps the program alive:

```go
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
<-sigChan // sleeps until Ctrl+C / kill
```

- `main` returns -> whole program exits, all goroutines die -> without `<-sigChan` the server stops at once
- `<-ch` waits until someone sends -> here the Go runtime sends the signal
- buffer of 1 -> a signal is never dropped
- `defer server.Close()` runs once, when `main` returns after Ctrl+C

Run:

```bash
go run ./cmd/httpserver
curl -v http://localhost:42069
```

```text
< HTTP/1.1 200 OK
< Content-Type: text/plain
< Content-Length: 13
<
Hello World!
```

### Step 23 - Response (`internal/response`)

A response has the same message format as a request, only the start-line is a **status-line**

```text
status-line = HTTP-version SP status-code SP [ reason-phrase ]
```

```go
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

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	_, err := fmt.Fprintf(w, "HTTP/1.1 %d %s\r\n", statusCode, reasons[statusCode])
	return err
}
```

- constants start with a capital -> exported, `server` can use them
- a map can't be `const` -> `var` (or a `switch`)
- missing map key -> `""` -> unknown code gives `"HTTP/1.1 999 \r\n"` (the RFC wants the space kept)
- version is always `1.1` -> it describes **the server**, not the client's request
- `fmt.Fprintf(w, ...)` writes to any `io.Writer`; `Scanf` reads, the opposite
- `%d` for numbers, `%s` for strings

Default headers + writing them:

```go
func GetDefaultHeaders(contentLength int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(contentLength))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return h
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for key, value := range headers {
		if _, err := fmt.Fprintf(w, "%s: %s\r\n", key, value); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "\r\n") // blank line ends the headers
	return err
}
```

- `strconv.Itoa` -> int to string (opposite of `Atoi` in the body step)
- `Connection: close` -> no keep-alive yet
- keys come out lowercase (`Set` lowercases) -> fine, header names are case-insensitive
- header order is random (map) -> fine, order doesn't matter

`handle` in the server now uses them:

```go
response.WriteStatusLine(connection, response.StatusCodeSuccess)
response.WriteHeaders(connection, response.GetDefaultHeaders(0))
```

Raw response:

```text
HTTP/1.1 200 OK\r\n
content-length: 0\r\n
connection: close\r\n
content-type: text/plain\r\n
\r\n
```

### Step 24 - Handler (`internal/server`, `cmd/httpserver`)

The user of `server` decides the response -> like `http.HandlerFunc` in Go or the callback in Express

```go
type Handler func(w io.Writer, req *request.Request) *HandlerError

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

func (handlerError *HandlerError) Write(w io.Writer) {
	response.WriteStatusLine(w, handlerError.StatusCode)
	response.WriteHeaders(w, response.GetDefaultHeaders(len(handlerError.Message)))
	w.Write([]byte(handlerError.Message))
}
```

- `Serve(port, handler)` -> stores the handler in `Server`
- `HandlerError.Write` -> every error response goes through one place (DRY)
- `StatusCode` is `response.StatusCode`, not `string` -> goes straight into `WriteStatusLine`

`handle` now:

```text
parse request (RequestFromReader)
  └ error? → 400 HandlerError with err.Error(), return
empty bytes.Buffer → handler(&buffer, req)
  ├ HandlerError? → write it, return
  └ nil → 200 status line → default headers (Content-Length = buffer.Len()) → buffer.Bytes()
```

- `var buffer bytes.Buffer` -> zero value is ready; pass `&buffer` (its `Write` has a pointer receiver)
- why a buffer -> `Content-Length` must be sent before the body, and a handler that fails halfway can still turn into a clean error response
- `return` after writing an error -> otherwise the handler runs with `req == nil` and panics
- `:=` needs at least one new variable; `*HandlerError` is not an `error` (no `Error()` method) -> give it its own name

Handler in `main`:

```go
func(w io.Writer, req *request.Request) *server.HandlerError {
	if req.RequestLine.RequestTarget == "/yourproblem" {
		return &server.HandlerError{StatusCode: response.StatusCodeBadRequest, Message: "Your problem is not my problem\n"}
	}
	if req.RequestLine.RequestTarget == "/myproblem" {
		return &server.HandlerError{StatusCode: response.StatusCodeInternalServerError, Message: "Woopsie, my bad\n"}
	}
	w.Write([]byte("All good, frfr\n"))
	return nil // nil = no error
}
```

- `server.HandlerError` works inside `server, err := server.Serve(...)` -> the new variable only takes the name after that line

Run:

```bash
go run ./cmd/httpserver
curl -i localhost:42069/yourproblem   # 400, 31 bytes
curl -i localhost:42069/myproblem     # 500, 16 bytes
curl -i localhost:42069/              # 200, 15 bytes, "All good, frfr"
```

### Step 25 - Response writer (`internal/response`, `internal/server`, `cmd/httpserver`)

The handler now controls the whole response (status, headers, body) -> it can send HTML

```go
// before
type Handler func(w io.Writer, req *request.Request) *HandlerError
// after
type Handler func(w *response.Writer, req *request.Request)
```

- old design was "wonky": errors were returned, success was written -> now both are written the same way
- `HandlerError` and the buffer are gone; the handler sets its own `Content-Length`

`response.Writer` with an order check:

```go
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
	return &Writer{Connection: connection, state: StatusLine}
}
```

- `WriteStatusLine` -> `WriteHeaders` -> `WriteBody`; each checks the state first, moves it to the **next** step only after a successful write
- wrong order -> error like `cannot write headers in state 0`
- `WriteBody` stays in `Body` -> the body can be written in pieces
- pointer receivers `(w *Writer)` -> a value receiver changes a copy, the state would never move
- a constructor is a plain function (`NewWriter`), not a method: you don't have a `Writer` yet

`server.handle` is now tiny:

```text
parse request → error? → plain-text 400 with err.Error()
writer := response.NewWriter(conn) → server.handler(writer, req)
```

`headers.Replace` -> overrides instead of joining:

```go
func (h Headers) Replace(key, value string) {
	h[strings.ToLower(key)] = strings.TrimSpace(value)
}
```

- `Set("Content-Type", "text/html")` after the defaults would give `text/plain, text/html`

Handler in `main`:

```go
func handler(w *response.Writer, req *request.Request) {
	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		respondHTML(w, response.StatusCodeBadRequest, badRequestHTML)
	case "/myproblem":
		respondHTML(w, response.StatusCodeInternalServerError, internalErrorHTML)
	default:
		respondHTML(w, response.StatusCodeSuccess, successHTML)
	}
}

func respondHTML(w *response.Writer, statusCode response.StatusCode, body string) {
	// status line → default headers with len(body) + Replace Content-Type text/html → headers → body
	// each step logs its error and returns early
}
```

- HTML in package-level `const` raw strings (backticks) -> every space and newline is part of the body, `len(body)` counts them
- course tests are exact-match -> paste the HTML with the same indentation

Run:

```bash
go run ./cmd/httpserver
curl -i localhost:42069/yourproblem   # 400, text/html, 159 bytes
curl -i localhost:42069/myproblem     # 500, text/html, 183 bytes
curl -i localhost:42069/              # 200, text/html, 148 bytes
```

### Step 26 - Chunked encoding (`internal/response`, `internal/headers`, `cmd/httpserver`)

Send a body in pieces as it arrives, without knowing its total size up front

```text
HTTP/1.1 200 OK
Transfer-Encoding: chunked      ← no Content-Length

1E                              ← chunk size in hex
I could go for a cup of coffee  ← exactly that many bytes
C
But not Java
0                               ← zero-size chunk = end of body
                                ← empty line
```

Writer methods:

```go
func (w *Writer) WriteChunkedBody(body []byte) (int, error) {
	// state must be body; empty body -> skip (a 0 chunk would end the stream)
	// "%x\r\n" size line, then data + "\r\n"; returns total bytes written
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	return w.WriteBody([]byte("0\r\n\r\n"))
}
```

- `%x` prints hex (30 -> `1e`)
- returning `len(body)` is the `io.Writer` convention (caller's bytes only); total wire bytes is the course's choice, both work here

`headers.Remove` -> `delete(h, strings.ToLower(key))`; must lowercase like `Set`, or `Content-Length` is never found

Proxy `/httpbin/x` -> `https://httpbingo.org/x`:

```text
http.Get(url) → error? → 500 page
defer resp.Body.Close()
200 status line → default headers - Content-Length + Transfer-Encoding: chunked
loop: n, err := resp.Body.Read(buf[:1024])
	n > 0      → WriteChunkedBody(buf[:n])   (write failed → return, client is gone)
	io.EOF     → break
	other err  → log, return (missing 0 chunk tells the client it was cut)
WriteChunkedBodyDone()
```

- `switch {` with no value -> each `case` is any condition, so `strings.HasPrefix` works
- write `n` bytes before checking `err`: data can come with `io.EOF` (same as the request parser)
- `buf[:n]`, not `buf`: the rest is old data
- after headers are sent, the status can't change -> a mid-stream error can only log and stop

Run:

```bash
go run ./cmd/httpserver
printf 'GET /httpbin/stream/2 HTTP/1.1\r\nHost: localhost:42069\r\nConnection: close\r\n\r\n' | nc localhost 42069
curl --raw localhost:42069/httpbin/stream/2   # curl hides chunks unless --raw
```

### Step 27 - Trailers (`internal/response`, `cmd/httpserver`)

Headers sent **after** a chunked body, for values only known once the body is done (e.g. a hash)

```text
HTTP/1.1 200 OK
Transfer-Encoding: chunked
Trailer: X-Content-SHA256, X-Content-Length   ← announce trailer names up front

400
...1024 bytes...
0                                             ← end of chunks
X-Content-SHA256: bc45051a...                 ← trailers go between "0\r\n"
X-Content-Length: 4096                        ←   and the final "\r\n"

```

That's why the end of chunked encoding is `0\r\n\r\n`: the empty line closes an (empty) trailer section

Split the end marker in the writer:

```go
func (w *Writer) WriteChunkedBodyDone() (int, error) {
	// "0\r\n" only, then state -> writerStateTrailer
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	// state must be writerStateTrailer
	// "key: value\r\n" each, then the final "\r\n" (always, even with no trailers)
}
```

- state moves only after a successful write
- a chunked response must always end with `WriteTrailers`, or the final `\r\n` is missing

Proxy (`/httpbin/range/4096`):

```text
headers: + Trailer (two Set calls join to "X-Content-SHA256, X-Content-Length")
loop:    write chunk → body = append(body, buf[:n]...)
after:   Done → trailers: sha256.Sum256(body) as "%x", strconv.Itoa(len(body)) → WriteTrailers
```

- `sha256.Sum256` returns `[32]byte` -> `%x` makes the 64-char hex string
- `Read` doesn't always fill the buffer (`400 400 400 31a e6`) -> chunk size is `n`, not 1024
- keeping `body` holds the whole response in memory; fine for 4 KB, for big responses hash while streaming:

```go
hasher := sha256.New()     // an io.Writer
hasher.Write(buf[:n])      // in the loop
hasher.Sum(nil)            // same hash, ~100 bytes of state
```

Run:

```bash
go run ./cmd/httpserver
curl --raw -i localhost:42069/httpbin/range/4096          # chunks + trailers (plain curl hides trailers)
curl -s https://httpbingo.org/range/4096 | shasum -a 256  # must match x-content-sha256
```

### Step 28 - Binary data (`cmd/httpserver`)

HTTP is text-based, but the body can be any bytes; `Content-Type` tells the client how to read them

```text
HTTP/1.1 200 OK
Content-Type: video/mp4      ← browser plays it instead of showing text
Content-Length: 20183615

<raw mp4 bytes>
```

- nothing new in `response`: the writer already sends `[]byte`, binary or not

Get the video (kept out of git: `assets/` is in the root `.gitignore`, 20 MB):

```bash
mkdir assets
curl -o assets/vim.mp4 https://storage.googleapis.com/qvault-webapp-dynamic-assets/lesson_videos/vim-vs-neovim-prime.mp4
```

Handler for `GET /video`:

```text
os.ReadFile("assets/vim.mp4") → error? log + 500
200 status line → default headers with len(file) + Replace Content-Type video/mp4 → body
```

- relative paths resolve from the **working directory** (where you start the program), not from `main.go` -> run from `http-protocol/`
- same as Node: `fs.readFile('./x')` uses `process.cwd()`, not `__dirname`
- check the read error **before** the status line, so a 500 can still be sent

`os.ReadFile` loads the whole file into RAM per request (fine for the demo). For big files, stream it:

```text
f := os.Open(path) → defer f.Close() → f.Stat().Size() for Content-Length (no read)
loop: n := f.Read(buf[:32KB]) → WriteBody(buf[:n]) → EOF stops
```

- file size is known -> `Content-Length` + many `WriteBody` calls; chunked is for unknown sizes (like the proxy)
- ignoring `os.Open`'s error -> nil file -> panic in the handler goroutine -> whole server dies

Run:

```bash
go run ./cmd/httpserver
curl -s -D - -o /dev/null localhost:42069/video   # headers only (curl refuses to print binary)
open http://localhost:42069/video                 # plays in the browser
```
