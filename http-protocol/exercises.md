# HTTP Protocol

## Welcome to "Learn the HTTP Protocol"

Or, as I like to call it, HTTP from TCP.

In this course, we'll build our own HTTP 1.1 server from scratch in Go.

Click to hide video

for Windows Users
Prerequisites
Understanding of the Go programming language. If you're fuzzy on that, have we got a course for you.

What binary is, which is covered in our Learn Python for Beginners course.

Understanding of how to use HTTP, because in this course we want to build it. We have an HTTP Clients course and an HTTP Servers course that can help with that.

Learning Goals
Understand the big ideas of HTTP, and implement the HTTP/1.1 protocol. (Look, the RFC is long, but the main points are fairly straightforward). You'll understand from a high level what happens when you fetch("google.com").

To feel like a wizard, building the protocol of the internet from scratch.

To gain more challenging programming practice, and a deeper understanding of how web applications work.

To have a good time.

Story Time
I still remember sitting in class, fall of 2007, as I watched my first data structure coded in Java. The magic I felt seeing a class reference itself...

class Node<T> {
    public Node prev;
    public Node next;
    public T data;
    ...
}

In that moment, I knew I was a computer scientist through and through. This feeling reached a pinnacle when I had to create a video transfer protocol for a government robot.

Packet ordering? Nope.

Reliable transport? Ackshually yes. (pikachu shocked face)

Corrupt Data? Regularly.

But did I create it? You're darn tootin'.

I felt empowered. And the best part? It was all in C.

Were there security issues? Yep. Memory leaks? Probably. I wouldn't know. Did it successfully transfer video while the other teams struggled to get basic hardware components to even work? Yes. I felt like a wizard. And I want you to feel like a wizard too.

Welcome to TCP to HTTP.

Boot.dev CLI
Throughout this course, you'll be using the Boot.dev CLI to run our tests (which are just CLI commands) against your local environment. Install it now if you don't already have it. All the instructions and troubleshooting info are on the GitHub page.

Make sure the Boot.dev CLI install worked:

bootdev --version

Once the bootdev command is working, log in and follow the instructions:

bootdev login

Assignment
Once you have the CLI installed and you're logged in, copy and paste the run command from the right into your terminal and execute it. If it's doing what you'd expect (printing bootdev cli is ready!), then use the submit command.

## TheStartup™

Welcome to TheStartup™! There are few days in your life more magical than your first day at TheStartup™, my best days (in order) have been:

My first day at TheStartup™

My wedding day / The birth of my first child

Here at TheStartup™, your first task is to build an HTTP server from scratch. A multi-billion dollar exit hangs in the balance.

TheChallenge™
But before you begin, TheStartup™ has to finalize your hiring first. We screen all our newbies by asking them to build a much simpler protocol first. We'll start with reading text from a file and printing it to the console.

Assignment
Create a new project directory for this course, I called mine httpfromtcp.

Download TheStartup™'s hiring questions as messages.txt by running this command from the project root:

curl -L "https://storage.googleapis.com/qvault-webapp-dynamic-assets/course_assets/thestartup-hiring-questions.txt" -o messages.txt

Initialize a new Go module for your project: go mod init MODULE_NAME

Create a new main.go file at the root. For now, it should simply print:

I hope I get the job!

Run and submit the CLI tests.

## 8 Bytes

This first challenge is all about testing our new hires' ability to read and write data to and from data streams.

You'd be surprised what some React Andy's can't do...

Assignment
Remove the printing of "I hope I get the job!".

Instead, your program will now read messages.txt 8 bytes at a time and print that data back to stdout in 8 byte chunks. Here's some pseudocode:

os.Open messages.txt for reading.

While there is still data in the file:

Read 8 bytes from the file into a slice of bytes.

Print the 8 bytes as text to stdout in this format: read: %s\n

When you finally get an io.EOF error, exit the program.

Run and submit the CLI tests.

## Newlines

Reading 8 bytes at a time is a good start, but 8 byte chunks aren't how people tend to communicate... you probably noticed that it was hard to read the individual messages through your program.

Trust me, this all leads up to HTTP. I promise.

Assignment
Let's update our code to continue to read 8 bytes at a time, but now let's format the output line by line. It should now print the data in the same format:

read: %s\n

But now %s represents an entire line of the input file. We're decoupling how we present and parse (full lines) the data from how we read it (8 bytes at a time).

Here's what I did:

Create a string variable to hold the contents of the "current line" of the file. It needs to persist between reads (loop iterations).

After reading 8 bytes, split the data on newlines (\n) to create a slice of strings - let's call these split sections "parts". There will typically only be one or two "parts" because we're only reading 8 bytes at a time.

For each part except the last one, print a line to the console in this format:

read: LINE

Where LINE is the "current line" we've aggregated so far plus the current "part". Then reset the "current line" variable to an empty string. Note that if we only have one "part", we don't need to print, as we have not reached a new line yet.

Add the last "part" to the "current line" variable. Repeat until you reach the end of the file.

Once you're done reading the file, if there's anything left in the "current line" variable, print it in the same read: LINE format.

Run and submit the CLI tests.

## Channel Refactor

If you wrote your code like mine, there's a good chance that you've got a little state machine going on directly inside your main function.

Let's refactor our code so that we have a nice reusable function that reads lines from a TCP connection.

Assignment
Create a new function with this signature:

func getLinesChannel(f io.ReadCloser) <-chan string

It should contain all the logic you've already written that keeps track of the current line's contents, reads 8 bytes at a time, etc. The differences are that now:

It creates a channel of strings

It does the reading loop inside a goroutine

It does not prefix the lines with "read: " or add a newline character at the end. Instead, it sends one line at a time to the channel.

The goroutine exits when it reaches the end of the file, and the channel is closed.

The function returns the channel for immediate use by the caller

The function closes the file when it's done reading (don't close it when the channel is returned, that's too early!)

Update your code to use this new function:

os.File implements io.ReadCloser, so you can pass your file directly to your new function.

Range over the returned channel, and print each line in the same format as before, prefixed with "read: " and followed by a newline.

Your code should behave the same way as before, but now the logic for reading lines is encapsulated in a reusable function.

Run and submit the CLI tests.

## TCP

Transmission Control Protocol (TCP) is a primary communication protocol of the internet, though that is changing with HTTP3 (which is not built on TCP) gaining adoption.

TCP is great because it allows ordered data to be safely sent across the internet. For example, let's say we want to send the message "i am live":

text	binary
i	01101001
a	01100001
m	01101101
l	01101100
i	01101001
v	01110110
e	01100101
When data is sent over a network, it is sent in packets. Each message is split into packets, the packets are sent, they arrive (potentially) out of order, and they are reassembled on the other side. And without a protocol like TCP, you can't guarantee that the order is correct...

You might end up with "i am evil" instead of "i am live"! TCP solves this problem.

Assignment
We're building our own HTTP, not our own TCP. We'll use the Go standard library's TCP implementation. Luckily Go doesn't have a built-in HTTP package or TheStartup™ would be out of business... /s

Instead of reading lines from a file, our program will now read lines from a TCP connection.

Remove all logic that reads from a file. Instead, use net.Listen to set up a TCP listener on port :42069.

Don't forget to .Close() the listener when the program exits.

With the listener created, start an infinite loop that:

Starts by waiting to .Accept a connection.

Prints a message to the console that a connection has been accepted.

Uses our getLinesChannel function to read lines from the connection.

Prints each line to the console with no additional formatting (aside from a terminating newline).

Prints a message to the console that the connection has been closed when the channel is closed.

You can terminate the program by pressing Ctrl+C.

Run the server again and tee the output (copies the stdout) to a new temporary file called tcp.txt.

When printing lines to the console, use fmt.Println() rather than log.Println(). The log package writes to stderr by default, which won't be captured by the tee command used in testing.

go run . | tee /tmp/tcp.txt

Run and submit the CLI tests while the server is running.

For linux users, the tests expect openbsd-netcat, not gnu-netcat.

We haven't shipped a way to customize the port on these CLI shell-command lesson types... admittedly, Prime is probably the only person that might have conflicts on port 42069, so it should be fine.

## TCP vs. UDP

User Datagram Protocol (UDP) is often compared to TCP, as they are both transport layer protocols. Here are the high-level differences between the two:

TCP	UDP
Connection	Yes	No
Handshake	Yes	No
In Order	Yes	No
Blazingly Fast	No	Yes
TCP establishes a connection between sender and receiver with a handshake, and ensures that all the data is sent in order. UDP yeets the data to the receiver and hopes they can make sense of it.

There are a lot of good TCP/UDP memes...

Two-photo meme: under TCP, a woman calmly drinks from a water bottle; under UDP, water is poured straight onto a man's face.

Two-panel meme: under TCP, a woman labeled Sender carefully hands a baby labeled Data to a man labeled Receiver; under UDP, a cartoon woman labeled Sender flings the Data baby into the air with no receiver.

Assignment
Move your main.go file into a cmd/tcplistener directory. We're going to have a few different programs in this course, so we need to keep things organized.

Run your TCP listener, this time you'll probably want to use go run ./cmd/tcplistener

In a separate terminal run nc -v localhost 42069. You should see a "connection accepted" message.

Kill both programs with Ctrl+C.

Run nc -v localhost 42069 again, this time with your server turned off. You should see a "connection refused" message.

That's because TCP requires a connection to be established before data can be sent! UDP has no such requirement.

Run your program again and redirect the output to a temporary file:

go run ./cmd/tcplistener | tee /tmp/tcplistener.txt

Run and submit the CLI tests.

## UDP Sender

So we've seen that a TCP sender (in our case nc, or netcat) requires a connection to be established before data can be sent. Let's build our own UDP sender to see how it differs.

Assignment
Create a new program that yeets UDP packets at a server. We want to fully understand the difference between TCP and UDP.

Create a new main.go in a new cmd/udpsender directory that can be run with go run ./cmd/udpsender

The program should start by using net.ResolveUDPAddr with the "udp" network to resolve the address localhost:42069

Use net.DialUDP to prepare a UDP connection, and defer the closing of the connection.

Create a new bufio.Reader that reads from os.Stdin

Start an infinite loop that:

Prints a > character to the console (to indicate that the program is ready for user input)

Reads a line from the bufio.Reader using reader.ReadString, and log any errors

Writes the line to the UDP connection using conn.Write, and log any errors

In a separate terminal, run nc -u -l 42069 to listen for UDP packets and log them to the console.

On some systems you may need to add the -k flag to keep the listener running after the first packet is received: nc -u -l -k 42069

Use go run ./cmd/udpsender to run your program. Type in some messages and hit Enter. You should see the messages appear in the netcat terminal.

Turn off the netcat listener by hitting Ctrl+C in the terminal.

Restart your program, and try to send a message. You should not see any errors, because UDP doesn't care if the receiver is listening or not!

However, your OS might yeet you like UDP yeets packets.

## Files vs. Network

Files and network connections behave very similarly - that's why we started by simply reading and writing to files, then updated our code to be a bit more abstract (the getLinesChannel function) so that it can handle both. From the perspective of your code, files and network connections are both just streams of bytes that you can read from and write to.

All of a sudden, Go's io.Reader (and the very similar io.ReadCloser) and io.Writer interfaces make a lot more sense, right? They're designed to work with any type of stream, whether it's a file, a network connection, or something else entirely.

Pull vs. Push
When you read from a file, you're in control of the reading process. You decide:

When to read

How much to read

When to stop reading.

You pull data from the file.

When you read from a network connection, the data is pushed to you by the remote server. You don't have control over when the data arrives, how much arrives, or when it stops arriving. Your code has to be ready to receive it when it comes.

## TCP to HTTP

HTTP/1.1 is a text based protocol that works over TCP.

Hey, kinda like our tcplistener code...

HTTP works because plain text is binary. Because HTTP uses TCP, if the HTTP request or response is too big to fit into a single TCP packet it can be broken up into many packets and reconstructed in the correct order on the other side. TCP guarantees that the data is in order and complete.

At the heart of HTTP is the HTTP-message: the format that the text in an HTTP request or response must use. From RFC 9112 Section 2.1:

start-line CRLF
*( field-line CRLF )
CRLF
[ message-body ]

CRLF (written in plain text as \r\n) is a carriage return followed by a line feed. It's a Microsoft Windows (and HTTP) style newline character.

I call \r\n "Registered Nurse"... it helps me remember the order of the characters

Let's break down each part:

Part	Example	Description
start-line CRLF	POST /users/primeagen HTTP/1.1	The request (for a request) or status (for a response) line
*( field-line CRLF )	Host: google.com	Zero or more lines of HTTP headers. These are key-value pairs.
CRLF		A blank line that separates the headers from the body.
[ message-body ]	{"name": "TheHTTPagen"}	The body of the message. This is optional.
Both HTTP requests and responses follow this same format, though the contents of each section will differ, we'll get to that!

Assignment
Run your tcplistener program and redirect the output to a temporary file:

go run ./cmd/tcplistener | tee /tmp/rawget.http

In another shell, send a GET request to it:

curl http://localhost:42069/coffee

Your curl command will hang (because your TCP listeners just listens, it doesn't respond). But you should see the request come in on your tcplistener terminal!

Kill both programs. Your rawget.http file should contain the raw HTTP request from curl.

Run and submit the CLI tests.

[rfc9110](https://www.rfc-editor.org/info/rfc9110/)

[rfc9112 message-format](https://datatracker.ietf.org/doc/html/rfc9112#name-message-format)

## The RFCs

To be clear, here at TheStartup we will build HTTP/1.1.

Up-to-date technology at a serious software org? Impossible.

To understand HTTP it may behoove you to become familiar with the RFCs ("requests for comment"). At the moment, there are several key RFCs for HTTP/1.1:

RFC 7231 – Widely referenced, but obsoleted by RFC 9110.

RFC 9112 – Easier to read than RFC 7231, relies on understanding from RFC 9110.

RFC 9110 – Covers HTTP "semantics."

RFC 2616 – Deprecated by RFC 7231.

We will be referring to 9110 and 9112 as they have better separation of information. 7231 can be a bit verbose whereas 9112 is much more to the point, but makes a lot of assumptions that you understand a decent amount of 9110.

## HTTP Post

You probably already figured this out (or knew), but curl is a command line tool for making HTTP requests. If you cat the /tmp/rawget.http file that we created, you should have something very similar to this:

GET /goodies HTTP/1.1
Host: localhost:42069
User-Agent: curl/8.6.0
Accept: */*

This is what a raw HTTP message looks like - specifically a raw HTTP GET request.

Request line: GET /goodies HTTP/1.1

Headers: Host: localhost:42069, User-Agent: curl/8.6.0, Accept: */*

Body: (empty)

Let's see what a raw HTTP POST request (with a body) looks like...

Assignment
Run your tcplistener program from the root of your project and redirect the output to a temporary file:

go run ./cmd/tcplistener | tee /tmp/rawpost.http

In another shell, send a POST request to it:

curl -X POST -H "Content-Type: application/json" -d '{"flavor":"dark mode"}' http://localhost:42069/coffee

Again, this time your cURL command will hang, but this time, you might notice that the body ({"flavor":"dark mode"}) isn't showing up yet in the tcplistener output... and that's because it doesn't end with a newline.

Kill the cURL command and your tcplistener should finally flush the rest of the request to the terminal.

Kill your tcplistener program.

Run and submit the CLI tests.

## cURL

You probably already figured this out (or knew), but curl is a command line tool for making HTTP requests. Take a good look at the raw HTTP requests that we just sent to our tcplistener program.

GET /goodies HTTP/1.1       # start-line CRLF
Host: localhost:42069       # *( field-line CRLF )
User-Agent: curl/7.81.0     # *( field-line CRLF )
Accept: */*                 # *( field-line CRLF )
                            # CRLF
                            # [ message-body ] (empty)

POST /coffee HTTP/1.1            # start-line CRLF
Host: localhost:42069            # *( field-line CRLF )
User-Agent: curl/8.6.0           # *( field-line CRLF )
Accept: */*                      # *( field-line CRLF )
Content-Type: application/json   # *( field-line CRLF )
Content-Length: 22               # *( field-line CRLF )
                                 # CRLF
{"flavor":"dark mode"}          # [ message-body ]

I've annotated the parts for you. Remember, there are really just four parts to an HTTP message:

start-line CRLF
*( field-line CRLF )
CRLF
[ message-body ]

Answer the question(s).

## Parsing the Request Line

Now it's time for the best part of any project, the string parsing! By building on top of TCP, we already have code that handles plain-text data, now we just need to take that plain text and turn it into structured data, ensuring that it follows the HTTP protocol.

For example, given:

POST /coffee HTTP/1.1
Host: localhost:42069
User-Agent: curl/7.81.0
Accept: */*
Content-Length: 22

{"flavor":"dark mode"}

We want our HTTP parser to return a struct that looks like this:

type Request struct {
    RequestLine RequestLine
    Headers     map[string]string
    Body        []byte
}

That way our application logic (the server code) has nicely structured HTTP data to work with.

Our goal is to take the server we created in the last section and have it parse out the start-line according to the RFC message parsing section.

The Request-Line
Remember how HTTP messages start with a start-line? Well, if it's a request (not a response), then the start-line is called the request-line and has a specific format.

HTTP-version  = HTTP-name "/" DIGIT "." DIGIT
HTTP-name     = %s"HTTP"
request-line  = method SP request-target SP HTTP-version

Which is a bit hairy to read (because its accounting for all the possible options), but for HTTP/1.1 it's pretty simple, an example request-line looks like this:

GET /coffee HTTP/1.1

Assignment
For now, we're only going to parse the request-line.

Here we are, using test-driven-development, Uncle Bob would be proud.

On a real note, when it comes to blackbox RFCs like this, good tests help us move (blazingly) faster and avoid bugs.

Remove your useless assert from the request_test.go file.

Add the following structs to request.go:

type Request struct {
    RequestLine RequestLine
}

type RequestLine struct {
    HttpVersion   string
    RequestTarget string
    Method        string
}

Don't forget to capitalize your exports smh...

Hey, it's still better than public static void main...

Stub out a new function with this signature: func RequestFromReader(reader io.Reader) (*Request, error). The Request struct represents a full parsed HTTP request, but for now, we'll just be working on the RequestLine part.

Add the following tests to request_test.go:

// Test: Good GET Request line
r, err := RequestFromReader(strings.NewReader("GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
require.NoError(t, err)
require.NotNil(t, r)
assert.Equal(t, "GET", r.RequestLine.Method)
assert.Equal(t, "/", r.RequestLine.RequestTarget)
assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

// Test: Good GET Request line with path
r, err = RequestFromReader(strings.NewReader("GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
require.NoError(t, err)
require.NotNil(t, r)
assert.Equal(t, "GET", r.RequestLine.Method)
assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

// Test: Invalid number of parts in request line
_, err = RequestFromReader(strings.NewReader("/coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
require.Error(t, err)

Implement the RequestFromReader function to parse the request-line from the reader. Here are some things to keep in mind:

For now, you can slurp the entire request into memory using io.ReadAll and work with the entire thing as a string.

Create a parseRequestLine function to do the parsing.

Remember that newlines in HTTP are \r\n, not just \n.

You can discard everything that comes after the request-line for now.

There are always just 3 parts to the request line: strings.Split is your friend here.

Verify that the "method" part only contains capital alphabetic characters.

Verify that the http version part is 1.1, extracted from the literal HTTP/1.1 format, as we only support HTTP/1.1 for now.

Here are some additional references that might help (but don't overthink it, this step should be pretty straightforward):

2.3

3.1

3.2

Add more test cases to request_test.go to cover any edge cases you can think of. Here are the names of all the tests I wrote:

Good Request line

Good Request line with path

Good POST Request with path

Invalid number of parts in request line

Invalid method (out of order) Request line

Invalid version in Request line

When you're done with each lesson, look at the tests in the solution files to see if I did anything you didn't think of.

Don't worry about connecting the request package to any application (cmd) code yet - let's just get our tests passing first.

Run and submit the CLI tests.

## Parsing a Stream

Unfortunately parsing code tends to be just one edge case after another. Remember how I said TCP guarantees data to be in order? That's true, but I never said it had to be complete. TCP (and by extension, HTTP) is a streaming protocol, which means we receive data in chunks and should be able to parse it as it comes in.

So, instead of a full HTTP request, we might just get the first few characters, like this:

GE

We need to manage the state of our parser to handle incomplete reads. For example, maybe in the first pass, our parser only gets:

GE

It needs to be smart enough to know that it's not done yet and keep reading until it gets the full request line:

GET /coffee HTTP/1.1

Assignment
Paste this code into your request_test.go file:

type chunkReader struct {
    data            string
    numBytesPerRead int
    pos             int
}

// Read reads up to len(p) or numBytesPerRead bytes from the string per call
// its useful for simulating reading a variable number of bytes per chunk from a network connection
func (cr *chunkReader) Read(p []byte) (n int, err error) {
    if cr.pos >= len(cr.data) {
        return 0, io.EOF
    }
    endIndex := cr.pos + cr.numBytesPerRead
    if endIndex > len(cr.data) {
        endIndex = len(cr.data)
    }
    n = copy(p, cr.data[cr.pos:endIndex])
    cr.pos += n

    return n, nil
}

Update your test suite to use the chunkReader type and test for different numbers of bytes read per chunk:

// Test: Good GET Request line
reader := &chunkReader{
    data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
    numBytesPerRead: 3,
}
r, err := RequestFromReader(reader)
require.NoError(t, err)
require.NotNil(t, r)
assert.Equal(t, "GET", r.RequestLine.Method)
assert.Equal(t, "/", r.RequestLine.RequestTarget)
assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

// Test: Good GET Request line with path
reader = &chunkReader{
    data:            "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
    numBytesPerRead: 1,
}
r, err = RequestFromReader(reader)
require.NoError(t, err)
require.NotNil(t, r)
assert.Equal(t, "GET", r.RequestLine.Method)
assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

Be sure to test values as low as 1 and as high as the length of the request string. Our code should work under all conditions.

Update your parseRequestLine to return the number of bytes it consumed. If it can't find an \r\n (this is important!) it should return 0 and no error. This just means that it needs more data before it can parse the request line.

Add a new internal "enum" (I just used an int) to your Request struct to track the state of the parser. For now, you just need 2 states:

"initialized"

"done".

Implement a new func (r *Request) parse(data []byte) (int, error) method.

It accepts all currently unparsed bytes from the buffer

It updates the "state" of the parser, and the parsed RequestLine field.

It returns the number of bytes it consumed (meaning successfully parsed) and an error if it encountered one.

If you want additional help, see the Tips section below.

Update the RequestFromReader function to keep incomplete bytes between reads, pass them to parse, and discard only the bytes successfully parsed.

Instead of reading all the bytes, and then parsing the request line, it should use a loop to continually read from the reader and parse new chunks using the parse method.

The loop should continue until the parser is in the "done" state.

You'll need to keep track of:

A buffer to read data into ([]byte). I started with a size of 8 and grew it as needed. I also shifted data in and out of it so I don't need to keep storing already-parsed data.

How many bytes you've read from the reader

How many bytes you've parsed from the buffer

The end result is the same (aside from the fact that it properly handles chunks as they arrive) in that it returns a parsed Request struct once the reader is exhausted.

Run and submit the CLI tests.

Tips
Implementation help for func (r *Request) parse(data []byte) (int, error):

If the state of the parser is "initialized", it should call parseRequestLine.

If there is an error, it should just return the error.

If zero bytes are parsed, but no error is returned, it should return 0 and nil: it needs more data.

If bytes are consumed successfully, it should update the .RequestLine field and change the state to "done".

If the state of the parser is "done", it should return an error that says something like "error: trying to read data in a done state"

If the state is anything else, it should return an error that says something like "error: unknown state"

Implementation help for RequestFromReader:

It shouldn't call io.ReadAll anymore. Instead, it should create a new buffer: buf := make([]byte, bufferSize, bufferSize). Set bufferSize as a constant at the top of the file, and for now, just a size of 8. We want to test with small buffers to make sure our parser can handle it.

Create a new readToIndex variable and set it to 0. This will keep track of how much data we've read from the io.Reader into the buffer.

Create a new Request struct and set the state to "initialized".

While the state of the parser is not "done":

If the buffer is full (we've read data into the entire buffer), grow it. Create a new slice that's twice the size and copy the old data into the new slice.

Read from the io.Reader into the buffer starting at readToIndex.

If you hit the end of the reader (io.EOF) set the state to "done" and break out of the loop.

Update readToIndex with the number of bytes you actually read

Call r.parse passing the slice of the buffer that has data that you've actually read so far

Remove the data that was parsed successfully from the buffer (this keeps our buffer small and memory efficient). I used the copy function and a new slice to do this.

Decrement the readToIndex by the number of bytes that were parsed so that it matches the new length of the buffer.

## Connect the Parsing

We've got all the tests passing, now it's time to actually use our parser in our tcplistener! By the end of this lesson, you'll have a tcplistener that can parse the request line from a curl request!

Assignment
Believe it or not, this step is super easy... we already did the hard parts.

Delete your getLinesChannel function - we're working with HTTP now, not just newlines. Similarly, delete the resulting logic that prints the text coming back across its channel.

Instead, call RequestFromReader. Assuming it's successful, print out the RequestLine in this format (with the dynamic data of course):

Request line:
- Method: GET
- Target: /
- Version: 1.1

Run your tcplistener program again from the root of your project and redirect the output to a temporary file:

go run ./cmd/tcplistener | tee /tmp/requestline.txt

In another shell, send this request to it:

curl http://localhost:42069/prime/agen

Kill both programs. Your requestline.txt file should contain the output of your tcplistener program.

Run and submit the CLI tests.

## Headers

We've got the request line, now it's time to parse the request headers.

Now, when we say "headers" it's important to note that the RFC doesn't call them that.... The RFC uses the term field-line, but it's basically the same thing. From 5. Field Syntax

Each field line consists of a case-insensitive field name followed by a colon (":"), optional leading whitespace, the field line value, and optional trailing whitespace.

     field-line   = field-name ":" OWS field-value OWS

One important point to note: there can be an unlimited amount of whitespace before and after the field-value (Header value). However, when parsing a field-name, there must be no spaces before the field name, nor betwixt the colon and the field name. In other words, these are valid:

'Host: localhost:42069'
'Host:           localhost:42069    '

But this is not:

Host : localhost:42069

Assignment
Create a new package in your internal directory called headers.

I made it a separate package because we'll use the headers package both for parsing requests and for sending responses. This is a stylistic choice rather than a Design (with A Capital D™) choice.

Create a headers.go file in the headers package and add the following new type:

type Headers map[string]string

Create a constructor function for the Headers type:

func NewHeaders() Headers {
    return make(Headers)
}

Create a new method for parsing request data into the Headers map:

func (h Headers) Parse(data []byte) (n int, done bool, err error)

Create a new headers_test.go file in the headers package. Here are two simple tests I wrote:

// Test: Valid single header
headers := NewHeaders()
data := []byte("Host: localhost:42069\r\n\r\n")
n, done, err := headers.Parse(data)
require.NoError(t, err)
require.NotNil(t, headers)
assert.Equal(t, "localhost:42069", headers["Host"])
assert.Equal(t, 23, n)
assert.False(t, done)

// Test: Invalid spacing header
headers = NewHeaders()
data = []byte("       Host: localhost:42069\r\n\r\n")
n, done, err = headers.Parse(data)
require.Error(t, err)
assert.Equal(t, 0, n)
assert.False(t, done)

Update your parse method to pass this single test. It should:

Mutate the Headers by adding newly parsed key-value pairs

Return n (the number of bytes consumed), done (whether or not it has finished parsing headers), and err (if it encountered an error)

Look for a CRLF, if it doesn't find one, assume you haven't been given enough data yet. Consume no data, return false for done, and nil for err.

If you do find a CRLF, but it's at the start of the data, you've found the end of the headers, so return the proper values immediately.

Remove any extra whitespace from the key and value, but ensure there are no spaces between the colon and the key.

Assuming the format was valid (if it isn't return an error), add the key/value pair to the Headers map and return the number of bytes consumed. Note: The Parse function should only return done=true when the data starts with a CRLF, which can't happen when it finds a new key/value pair.

It's important to understand that this function will be called over and over until all the headers are parsed, and it can only parse one key/value pair at a time.

Add more tests to account for all the edge cases described above. Here are the names of my tests:

"Valid single header"

"Valid single header with extra whitespace"

"Valid 2 headers with existing headers"

"Valid done"

"Invalid spacing header"

Run and submit the CLI tests.

## Constraints

We've got our header parsing mostly working, but we're actually not being as strict as we should be to match the RFC. Let's fix that.

Case Insensitivity
Ever wonder why there's usually a .Get method on a header object to get header values? It's because these darned keys (not necessarily values) are case insensitive! If you use the hash map directly, you'll have to account for Content-Length and content-length being the same on your own.

Valid Characters
Interestingly, definitions can be spread across multiple RFCs.field-name has an implicit definition of a token as defined by RFC 9110.

5.1. Field Names
A field name labels the corresponding field value as having the semantics defined by that name. For example, the Date header field is defined in Section 6.6.1 as containing the origination timestamp for the message in which it appears.

  field-name     = token

And then in 5.6.2:

  token          = 1*tchar

  tchar          = "!" / "#" / "$" / "%" / "&" / "'" / "*"
                 / "+" / "-" / "." / "^" / "_" / "`" / "|" / "~"
                 / DIGIT / ALPHA
                 ; any VCHAR, except delimiters

In other words, a field-name must contain only:

Uppercase letters: A-Z

Lowercase letters: a-z

Digits: 0-9

Special characters: !, #, $, %, &, ', *, +, -, ., ^, _, `, |, ~

and at least a length of 1.

Assignment
Update your tests to include some capital letters in the header keys, and be sure to account for the resulting map keys to be lowercase.

Add a test with an invalid character in header key (like H©st: localhost:42069\r\n\r\n).

Update your Parse method to:

Always lowercase the key before adding it to the map

Return an error if the key contains an invalid character.

Run and submit the CLI tests.

## Multiple Values

We have one more bug in our implementation. To new web developers, this can come as a shock, but it's actually perfectly valid (see RFC 9110 5.2) to have multiple values for a single header key. For example:

Set-Person: lane-loves-go
Set-Person: prime-loves-zig
Set-Person: tj-loves-ocaml

Is perfectly valid. The way we should handle this case is to combine the values into a single string, separated by a comma:

Set-Person: lane-loves-go, prime-loves-zig, tj-loves-ocaml

Assignment
Add a test with a starting header that matches the header in the data to be parsed.

Update your Parse method to check if a header key already exists in the map before inserting one. If it does, append the new value to the existing value, separated by a comma.

Run and submit the CLI tests.

## Add to Parse

All our tests are passing! Now let's hook it up to the state machine and watch it parse the full set of headers.

Assignment
Back in the request package, we're going to update our (r *Request) parse method to parse the headers in addition to the request line. Let's start with some new tests.

Create a new test function. This one will focus on parsing headers correctly. Here are a couple of test cases:

// Test: Standard Headers
reader := &chunkReader{
    data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
    numBytesPerRead: 3,
}
r, err := RequestFromReader(reader)
require.NoError(t, err)
require.NotNil(t, r)
assert.Equal(t, "localhost:42069", r.Headers["host"])
assert.Equal(t, "curl/7.81.0", r.Headers["user-agent"])
assert.Equal(t, "*/*", r.Headers["accept"])

// Test: Malformed Header
reader = &chunkReader{
    data:            "GET / HTTP/1.1\r\nHost localhost:42069\r\n\r\n",
    numBytesPerRead: 3,
}
r, err = RequestFromReader(reader)
require.Error(t, err)

Add some more cases of your own to test for various edge cases with the headers. Here are the names of some of my additional test cases:

"Standard Headers"

"Empty Headers"

"Malformed Header"

"Duplicate Headers"

"Case Insensitive Headers"

"Missing End of Headers"

Add a new requestStateParsingHeaders to our "enum" of states.

In the (r *Request) parse method, when you're done parsing the request line, switch to the new requestStateParsingHeaders instead of the done state.

In the (r *Request) parse method, when in the requestStateParsingHeaders state, parse the headers.

There's a big change here that can be tricky: parsing the headers may need to happen successfully multiple times, unlike the request line, which we always parse in one go. This is also true of the request body, which we'll cover later. So, because both the headers and the body will need to support multiple "parses" for each "read", I did a little refactor.

I did not change my .parse method signature, but I did move a lot of the functionality to a new method. My .parse now keeps track of the totalBytesParsed, and then starts a loop:

totalBytesParsed := 0
for r.state != requestStateDone {
    n, err := r.parseSingle(data[totalBytesParsed:])
    // ...

Again, I'm doing this because the header parsing may need to happen multiple times for the same chunk of data because we can have multiple headers in the same chunk. So, I moved the switch/case logic that handles the actual parsing based on the state and moved it into a new nested method called parseSingle.

When you're done parsing all the headers, set the state to requestStateDone and return the total number of bytes parsed, just like before.

Run and submit the CLI tests.

## Live Headers

Let's test our request line and headers parsing live with the tcplistener

Assignment
Again, we already did the hard parts!

Update your application to print the RequestLine and Headers to the console in this format:

Request line:
- Method: METHOD
- Target: TARGET
- Version: VERSION
Headers:
- KEY: VALUE
- KEY: VALUE
...

Run your tcplistener program again from the root of your project and redirect the output to a temporary file:

go run ./cmd/tcplistener | tee /tmp/headers.txt

In another shell, send this request to it:

curl http://localhost:42069/use-neovim-btw

Kill both programs. Your headers.txt file should contain the output of your tcplistener program.

Run and submit the CLI tests.

## Parsing the Body

We're almost done parsing the request! (Which, frankly, is the hardest part of an HTTP server imo.)

Remember, an HTTP-message has this format:

     HTTP-message   = start-line CRLF
                      *( field-line CRLF )
                      CRLF
                      [ message-body ]

Our current code parses the

start-line (request line for requests)

field-line (headers)

extra CRLF between headers and the body

Let's tackle the [ message-body ]: but beware, it still has an edge case...

Kylo Ren yelling in a meme captioned moar edge cases!!, with http labeled above his head.

According to RFC9110 8.6:

A user agent SHOULD send Content-Length in a request...

And "should" has a specific meaning in RFCs per RFC2119:

This word, or the adjective "RECOMMENDED", mean that there may exist valid reasons in particular circumstances to ignore a particular item, but the full implications must be understood and carefully weighed before choosing a different course.

All this to say, for our implementation we're going to assume that if there is no Content-Length header, there is no body present. This is a safe assumption for our purposes, though it might not be true in all cases in the wild.

Assignment
In the request package, update your (r *Request) parse method to parse the body in addition to the request line.

Add a .Body field to the Request struct. It should be a []byte. This is where we'll store the raw body bytes.

Create a new test function. This one will focus on parsing the body correctly. Here are my first test cases:

// Test: Standard Body
reader := &chunkReader{
    data: "POST /submit HTTP/1.1\r\n" +
        "Host: localhost:42069\r\n" +
        "Content-Length: 13\r\n" +
        "\r\n" +
        "hello world!\n",
    numBytesPerRead: 3,
}
r, err := RequestFromReader(reader)
require.NoError(t, err)
require.NotNil(t, r)
assert.Equal(t, "hello world!\n", string(r.Body))

// Test: Body shorter than reported content length
reader = &chunkReader{
    data: "POST /submit HTTP/1.1\r\n" +
        "Host: localhost:42069\r\n" +
        "Content-Length: 20\r\n" +
        "\r\n" +
        "partial content",
    numBytesPerRead: 3,
}
r, err = RequestFromReader(reader)
require.Error(t, err)

Add some more test cases. Here are the names of some of my additional test cases:

"Standard Body" (valid)

"Empty Body, 0 reported content length" (valid)

"Empty Body, no reported content length" (valid)

"Body shorter than reported content length" (should error)

"No Content-Length but Body Exists" (shouldn't error; we're assuming Content-Length will be present if a body exists)

Update the header parsing to move the state machine to a new "parsing body" state when it's done instead of the done state.

Add a new .Get method to the Headers struct; it should take a key and return the value for that key, keeping case insensitivity in mind.

Add a case for the new state in the state machine:

If there isn't a Content-Length header, move to the done state – nothing to parse.

Append all the data to the requests .Body field.

If the length of the body is greater than the Content-Length header, return an error.

If the length of the body is equal to the Content-Length header, move to the done state.

Report that you've consumed the entire length of the data you were given.

Run and submit the CLI tests.

Live Body
It's finally time to end-to-end test our full HTTP request parsing!

Assignment
Again, we already did the hard parts!

Update your application to print the RequestLine and Headers to the console in this format:

Request line:
- Method: METHOD
- Target: TARGET
- Version: VERSION
Headers:
- KEY: VALUE
- KEY: VALUE
Body:
BODY_STRING
...

Be sure to stringify the body for printing.

Run your tcplistener program again from the root of your project and redirect the output to a temporary file:

go run ./cmd/tcplistener | tee /tmp/body.txt

In another shell, send this request to it:

curl -X POST http://localhost:42069/coffee \
-H 'Content-Type: application/json' \
-d '{"type": "dark mode", "size": "medium"}'

Kill both programs. Your body.txt file should contain the output of your tcplistener program.

Run and submit the CLI tests.

## Server

Click to hide video

Congratulations! You made an HTTP request parser and, honestly, that's the hardest part of this course. But of course, we're not done yet. Now let's build the actual server interface that handles the requests and sends responses.

I Like Bun's Approach
In Bun (JavaScript, I know, sorry), they have a very simple server implementation that looks like this in code:

const server = Bun.serve({
  port: 8080,
  async fetch(req) {
    return new Response("Bun!");
  },
});

It's fairly similar to Go's http.ListenAndServe:

server := &http.Server{
    Addr: ":8080",
    Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Go!")
    }),
}
server.ListenAndServe()

We're going to follow a similar pattern, with a few differences that I'll point out as we get to them.

Assignment
In this step we'll be upgrading from a tcplistener to an actual httpserver! It will accept valid requests and send valid responses. That said, for now, no matter what request is sent, the response will always be the same.

Create a new main.go file in a new cmd/httpserver directory.

Create a new server package in your internal directory. This is where our version of Go's http.Server or Bun's serve will live.

Copy/paste the following code into your cmd/httpserver/main.go file:

const port = 42069

func main() {
    server, err := server.Serve(port)
    if err != nil {
        log.Fatalf("Error starting server: %v", err)
    }
    defer server.Close()
    log.Println("Server started on port", port)

    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan
    log.Println("Server gracefully stopped")
}

As you can see, we've settled on a server.Serve function. This is where all the magic happens. It accepts a port and starts handling requests that come in. In a future step we'll allow it to accept a handler function, but for now, we're going to hardcode the response.

Notice the sigChan code. This is a common pattern in Go for gracefully shutting down a server. Because server.Serve returns immediately (it handles requests in the background in goroutines) if we exit main immediately, the server will just stop. We want to wait for a signal (like Ctrl+C) before we stop the server.

In your new server package, implement the following methods and types (I won't hold your hand too much here):

type Server struct - Contains the state of the server

func Serve(port int) (*Server, error) - Creates a net.Listener and returns a new Server instance. Starts listening for requests inside a goroutine.

func (s *Server) Close() error - Closes the listener and the server

func (s *Server) listen() - Uses a loop to .Accept new connections as they come in, and handles each one in a new goroutine. I used an atomic.Bool to track whether the server is closed or not so that I can ignore connection errors after the server is closed.

func (s *Server) handle(conn net.Conn) - Handles a single connection by writing the following response and then closing the connection:

HTTP/1.1 200 OK
Content-Type: text/plain
Content-Length: 13

Hello World!

The body includes the trailing newline after Hello World!, so it's 13 bytes.

Run and submit the CLI tests with your server running.

## Response

While there isn't an official list of all the headers that should be in most responses, there are a few that are common enough that we should include them. Namely:

Content-Length (The size of the response body)

Connection (Whether the connection should be kept alive or closed)

Content-Type (The MIME type of the response body)

So, let's build some more of the pieces we'll need to send valid dynamic responses. Remember that HTTP responses follow the same HTTP message format:

 HTTP-message   = start-line CRLF
                  *( field-line CRLF )
                  CRLF
                  [ message-body ]

The only difference is that the start-line is a status-line instead of a request-line. From RFC 9112:

status-line = HTTP-version SP status-code SP [ reason-phrase ]

For example:

HTTP/1.1 200 OK

Or perhaps:

HTTP/1.1 404 Not Found

Some interesting tidbits about the reason-phrase, from Section 4,

A client SHOULD ignore the reason-phrase content because it is not a reliable channel for information (it might be translated for a given locale, overwritten by intermediaries, or discarded when the message is forwarded via other versions of HTTP). A server MUST send the space that separates the status-code from the reason-phrase even when the reason-phrase is absent (i.e., the status-line would end with the space).

So, while reason phrases are typically included (and match one to one with the status code), they are not required and should be ignored by clients. Kinda funny.

Assignment
Create a new internal/response package.

Create a new StatusCode "enum" type (you know, the fake Go enums). Define constants for the only 3 codes we're going to worry about:

200

400

500

Implement a func WriteStatusLine(w io.Writer, statusCode StatusCode) error function. It should map the given status code to the correct reason phrase, if it's one of the 3 that we support:

200 should return HTTP/1.1 200 OK

400 should return HTTP/1.1 400 Bad Request

500 should return HTTP/1.1 500 Internal Server Error

Any other code should just leave the reason phrase blank.

Implement a func GetDefaultHeaders(contentLen int) headers.Headers function, it should set the following headers that we always want to include in our responses:

Content-Length (Set to the given size)

Connection (Set to close because we're not doing keep-alive's yet)

Content-Type (Set to text/plain)

Implement a func WriteHeaders(w io.Writer, headers headers.Headers) error that does exactly what you'd expect.

Update the handle method in your server package to use these new functions and methods to return our "default" response:

HTTP/1.1 200 OK
Content-Length: 0
Connection: close
Content-Type: text/plain

To keep things simple for this course, we'll only use the mimetype, e.g. text/plain in the Content-Type header. Don't add a charset or you'll fail the exact-match tests.

Restart your server.

Run and submit the CLI tests with your server running.

## Handler

Now that we've got a lot of the boilerplate stuff out of the way, let's define our handler function. This will allow the users of our server package to define their own logic for handling requests. Here's the function signature we're going to use:

type Handler func(w io.Writer, req *request.Request) *HandlerError

Remember, the official Go stdlib uses this:

type HandlerFunc func(w http.ResponseWriter, r *http.Request)

The main differences between ours and the official one are:

We'll use the more general io.Writer instead of http.ResponseWriter

We'll use our own request.Request type that we just built.

We'll return a *HandlerError. It's just a structured error type that makes it easy to always return a proper status code and error message.

Assignment
Create a Handler function type and HandlerError struct type in your server package. My HandlerError simply contains a status code and a message.

Update server.Serve to accept a Handler function as an argument.

Create some logic that writes a HandlerError to an io.Writer. This will make it easy for us to keep our error handling consistent and DRY.

Update the handle method to:

Parse the request from the connection

Create a new empty bytes.Buffer for the handler to write to

Call the handler function

If the handler errors, write the error to the connection

If the handler succeeds:

Create new default response headers

Write the status line

Write the headers

Write the response body from the handler's buffer

Back in main, create a handler function. Let's be sure to test our error handling:

If the request target (path) is /yourproblem return a 400 and the message "Your problem is not my problem\n"

If the request target (path) is /myproblem return a 500 and the message "Woopsie, my bad\n"

Otherwise, it should just write the string "All good, frfr\n" to the response body.

Remember, our Handler is responsible for reporting errors or writing the body. Our server implementation takes care of the rest for now.

Run and submit the CLI tests.

## Code Review

I just want to point out a few of the ways I implemented some of this, and talk through some of the decisions. First the Serve and listen functions:

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	s := &Server{
		handler:  handler,
		listener: listener,
	}
	go s.listen()
	return s, nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed.Load() {
				return
			}
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

You'll notice they're very similar to our original TCP listener, with the added handler to actually handle and respond to the HTTP request. In fact, the interesting part is that handle method:

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	req, err := request.RequestFromReader(conn)
	if err != nil {
		hErr := &HandlerError{
			StatusCode: response.StatusCodeBadRequest,
			Message:    err.Error(),
		}
		hErr.Write(conn)
		return
	}
	buf := bytes.NewBuffer([]byte{})
	hErr := s.handler(buf, req)
	if hErr != nil {
		hErr.Write(conn)
		return
	}
	b := buf.Bytes()
	response.WriteStatusLine(conn, response.StatusCodeSuccess)
	headers := response.GetDefaultHeaders(len(b))
	response.WriteHeaders(conn, headers)
	conn.Write(b)
	return
}

Some interesting things to note:

I used a "raw" net.Conn it implements both the io.Reader and io.Writer interfaces, so it works perfectly with our request.RequestFromReader and response.WriteX functions.

Our user supplied handler functions are kinda wonky: in the event of an error, they return a *HandlerError and don't write to the io.Writer themselves, but in the event of success, they do write to the io.Writer themselves and don't return an error.

## Refactor

I'm not very happy with our current implementation. It constrains the user of our library (our main package for now, but hey, TheStartup™ is gonna monetize it eventually) in a few ways:

Errors are always handled as plain text responses

Headers are always the same

Let's fix that! We're going to need a more flexible function signature for custom handlers. Instead of this:

type Handler func(w io.Writer, req *request.Request) *HandlerError

I'm thinking something more like this:

type Handler func(w *response.Writer, req *request.Request)

We'll create a new response.Writer struct that will allow the user to modify the headers, status code, and body of the response as they see fit. This will give them control to respond to HTTP requests in any way they want, while still encapsulating some of the boilerplate logic.

Assignment
The goal here is to change our handler in the httpserver's main package to respond with HTML instead of plain text. To do this, we'll need to:

Ensure that the handler function can write a raw []byte to the response body, even in the event of an error.

Give the handler function control over response headers (to set Content-Type to text/html).

Update your response package to export the following (and go implement the innards):

type Writer struct

func (w *Writer) WriteStatusLine(statusCode StatusCode) error

func (w *Writer) WriteHeaders(headers headers.Headers) error

func (w *Writer) WriteBody(p []byte) (int, error)

Okay, this part is optional, but I thought it was a nice touch. I added a writerState field to my Writer struct that ensures that the user of my library calls WriteStatusLine, WriteHeaders, and WriteBody in the correct order. It just gives them a nice explicit error if they do stuff out of order.

Update the handler in your httpserver's main package to use the new package. Use HTML instead of plain text. Here's the HTML to use:

<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>

<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>

<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>

You might need to expose a new method from your headers package so that you can override the default headers for a key instead of adding to them.

Run and submit the CLI tests.

## Chunked Encoding

Click to hide video

Up to this point, we've assumed that HTTP messages are parsed and sent byte by byte, but we've still treated the message body as a single block of data. This works great for many use cases, but what happens if we want to send updates bit by bit? Well, remember our fundamental unit of HTTP, the HTTP-message:

     HTTP-message   = start-line CRLF
                      *( field-line CRLF )
                      CRLF
                      [ message-body ]

Turns out, [ message-body ] can be a bit deceiving... it's a rather flexible field that can contain a variable length of data, known only as its sent by making use of the Transfer-Encoding header rather than the Content-Length header. Here's the format:

HTTP/1.1 200 OK
Content-Type: text/plain
Transfer-Encoding: chunked

<n>\r\n
<data of length n>\r\n
<n>\r\n
<data of length n>\r\n
<n>\r\n
<data of length n>\r\n
<n>\r\n
<data of length n>\r\n
... repeat ...
0\r\n
\r\n

Where <n> is just a hexadecimal number indicating the size of the chunk in bytes and <data of length n> is the actual data for that chunk. That pattern can be repeated as many times as necessary to send the entire message body. Here's a concrete example with plain text:

HTTP/1.1 200 OK
Content-Type: text/plain
Transfer-Encoding: chunked

1E
I could go for a cup of coffee
C
But not Java
12
Never go full Java
0

Chunked encoding is most often used for:

Streaming large amounts of data (like big files)

Real-time updates (like a chat-style application)

Sending data of unknown size (like a live feed)

Assignment
We need our server to support chunked responses because occasionally our server acts as a proxy for another server. Any requests to the /httpbin/<path> endpoint will be proxied to the amazing httpbingo.org service: a wonderful online tool for testing HTTP stuff. So, for example, this request:

GET localhost:42069/httpbin/stream/100 will trigger a handler on our server that sends a request to https://httpbingo.org/stream/100 and then forwards the response back to the client chunk by chunk.

The https://httpbingo.org/stream/100 URL streams 100 JSON responses, making it a great way for us to test our chunked response implementation.

Add two new methods to your response package that do what you'd expect based on your knowledge of chunked encoding:

func (w *Writer) WriteChunkedBody(p []byte) (int, error)

func (w *Writer) WriteChunkedBodyDone() (int, error)

Chunk sizes should be the sizes in bytes of the data, and should be in hexadecimal format.

Add a new proxy handler to your server that maps /httpbin/x to https://httpbingo.org/x, supporting both proxying and chunked responses.

I used the strings.HasPrefix and strings.TrimPrefix functions to handle routing and route parsing.

Be sure to remove the Content-Length header from the response, and add the Transfer-Encoding: chunked header.

I used http.Get to make the request to httpbingo.org and resp.Body.Read to read the response body. I used a buffer size of 1024 bytes, and then printed n on every call to Read so that I could see how much data was being read. Use n as your chunk size and write that chunk data back to the client as soon as you get it from httpbingo.org. It's pretty cool to see how the data can be forwarded in real-time!

I recommend using netcat to test your chunked responses. Curl will abstract away the chunking for you, so you won't see your hex and cr and lf characters in your terminal if you use curl. I used this command to see my raw chunked response:

echo -e "GET /httpbin/stream/100 HTTP/1.1\r\nHost: localhost:42069\r\nConnection: close\r\n\r\n" | nc localhost 42069

I actually also dropped my buffer size while debugging so that I could have more deterministic (32 byte) chunks. But I then raised it once everything was working properly.

I also literally ran into a bug with curl -v (you heard me) while working on this. If you're on curl 8.6, it might tell you that you have "leftovers after chunking", but you don't. To be sure, use nc to see the raw response or just upgrade to curl 8.12.

Run and submit the CLI tests with your server running.

## Trailers

Did you think it was a bit odd that we had to write 0\r\n\r\n (two registered nurses) to signal the end of the chunked encoding?

There's actually a good reason for it – you can have additional headers at the end of chunked encoding, called (of course) Trailers. They work the same way that headers do with one catch: you have to specify the names of the trailers in a Trailer header. For example:

HTTP/1.1 200 OK
Content-Type: text/plain
Transfer-Encoding: chunked
Trailer: Lane, Prime, TJ

1E
I could go for a cup of coffee
C
But not Java
12
Never go full Java
0
Lane: goober
Prime: chill-guy
TJ: 1-indexer

They go between the two \r\n sequences in our original chunked encoding example.

Why Trailers?
Trailers are often used to send information about the message body that can't be known until the message body is fully sent. For example, the hash of the message body... in fact, let's do that.

Assignment
Add a new method to your response package that does what you'd expect based on your knowledge of trailers. I used func (w *Writer) WriteTrailers(h headers.Headers) error.

Remember, trailers are formatted just like headers.

In your proxy handler (the httpbingo.org one):

Ensure that a request to /httpbin/range/4096 on your server will proxy https://httpbingo.org/range/4096 instead of the streaming endpoint we used before. We'll be using that endpoint for this assignment.

Announce X-Content-SHA256 and X-Content-Length as trailers in the Trailer header.

Remove the Content-Length header.

Keep track of the full response body as you read it in chunks from the upstream server.

Once you're done writing the chunks, calculate the hash of the full response body using sha256.Sum256.

Add the following headers:

X-Content-SHA256: <hash>

X-Content-Length: <length of raw body in bytes>

Run your server, and debug your code with curl --raw.

HTTP header names are case-insensitive by specification. Some servers and clients may canonicalize header names in certain ways (e.g., X-Content-Sha256), so don't be surprised if you notice discrepancies. It's best not to rely on any particular casing when working with headers.

Run and submit the CLI tests with your server running.

## Binary Data

As we've covered, HTTP is a text-based protocol, but that doesn't mean it can't send binary data. In fact, HTTP is quite good at sending binary data, and it does so by using the Content-Type header to indicate the type of data being sent. For example, if you're sending an image, you might use Content-Type: image/png, and if you're sending a video, you might use Content-Type: video/mp4.

That way, the client knows how to interpret the body. Rather than reading it as raw text, it can expect a specific format of video data, for example.

Assignment
The beauty of our current abstraction is that we already have all the tools we need to respond with binary data! Let's add a handler that responds with a video.

Use curl to download this video file:

mkdir assets
curl -o assets/vim.mp4 https://storage.googleapis.com/qvault-webapp-dynamic-assets/lesson_videos/vim-vs-neovim-prime.mp4

Add the assets folder to .gitignore, so you don't accidentally commit it.

Add a new handler that responds to the GET /video endpoint with the video file. Use the Content-Type: video/mp4 header. I used os.ReadFile to just read the whole file into memory (probably not the most efficient, but works for our demo).

Navigate to http://localhost:42069/video in your browser... does it work?

Pretty cool right! This stuff's not so scary.

Run and submit the CLI tests.