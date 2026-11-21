package server

import (
	"bytes"
	"fmt"
	"http-protocol/internal/request"
	"http-protocol/internal/response"
	"io"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	listener net.Listener
	closed   atomic.Bool
	handler  Handler
}

type Handler func(w io.Writer, req *request.Request) *HandlerError

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

// generic write function for full HTTP response
func (handlerError *HandlerError) Write(w io.Writer) {
	response.WriteStatusLine(w, handlerError.StatusCode)
	response.WriteHeaders(w, response.GetDefaultHeaders(len(handlerError.Message)))
	w.Write([]byte(handlerError.Message))
}

// server function for creating server
func Serve(port int, handler Handler) (*Server, error) {
	// create tcp listener with user-defined port
	listener, listenerErr := net.Listen("tcp", fmt.Sprintf(":%d", port))

	// if err, return err
	if listenerErr != nil {
		return nil, listenerErr
	}

	// create server instance with the listener and handler
	server := &Server{listener: listener, handler: handler}

	// listen requests in goroutine
	go server.listen()

	// return server
	return server, nil
}

// listen function in server struct
func (server *Server) listen() {
	// infinite loop for listening forever
	for {
		// accept any new connection from listener
		connection, err := server.listener.Accept()

		// check error or server closed
		if err != nil {
			if server.closed.Load() {
				// stop the loop
				return
			}
			// log the error and accept next connection
			log.Printf("accept error: %v", err)
			continue
		}

		// handle connection in goroutine
		go server.handle(connection)
	}
}

// close function in server struct
func (server *Server) Close() error {
	// change closed state
	server.closed.Store(true)

	// close the listener
	err := server.listener.Close()

	return err
}

// handler function in server struct
func (server *Server) handle(connection net.Conn) {

	// close the connection
	defer connection.Close()

	// parse the request data from connection
	req, readerErr := request.RequestFromReader(connection)

	// if err
	if readerErr != nil {
		// return bad request
		handlerError := &HandlerError{StatusCode: response.StatusCodeBadRequest, Message: readerErr.Error()}
		handlerError.Write(connection)
		return
	}

	// create io buffer for server handler to write user's body data
	var buffer bytes.Buffer

	// call user's handler with io buffer and request data
	serverHandlerError := server.handler(&buffer, req)

	// if user's handler return error
	if serverHandlerError != nil {
		serverHandlerError.Write(connection)
		return
	}

	// get default headers with user's handler's body data
	defaultHeaders := response.GetDefaultHeaders(buffer.Len())

	// send status line response
	if err := response.WriteStatusLine(connection, response.StatusCodeSuccess); err != nil {
		log.Printf("write status line failed: %v", err)
		return
	}

	// send headers response
	if err := response.WriteHeaders(connection, defaultHeaders); err != nil {
		log.Printf("write header failed: %v", err)
		return
	}

	// send body response
	if _, err := connection.Write(buffer.Bytes()); err != nil {
		log.Printf("write body failed: %v", err)
		return
	}

}
