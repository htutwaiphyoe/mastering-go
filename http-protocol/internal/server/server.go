package server

import (
	"fmt"
	"http-protocol/internal/request"
	"http-protocol/internal/response"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	listener net.Listener
	closed   atomic.Bool
	handler  Handler
}

type Handler func(w *response.Writer, req *request.Request)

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

	// create response writer from connection
	writer := response.NewWriter(connection)

	// if err
	if readerErr != nil {
		// return bad request
		body := readerErr.Error()
		if err := writer.WriteStatusLine(response.StatusCodeBadRequest); err != nil {
			log.Printf("write status line failed: %v", err)
			return
		}
		if err := writer.WriteHeaders(response.GetDefaultHeaders(len(body))); err != nil {
			log.Printf("write headers failed: %v", err)
			return
		}
		if _, err := writer.WriteBody([]byte(body)); err != nil {
			log.Printf("write body failed: %v", err)
		}
		return
	}

	// call user's handler with response writer and request data
	server.handler(writer, req)

}
