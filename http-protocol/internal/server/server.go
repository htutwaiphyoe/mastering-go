package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	listener net.Listener
	closed   atomic.Bool
}

// server function for creating server
func Serve(port int) (*Server, error) {
	// create tcp listener with user-defined port
	listener, listenerErr := net.Listen("tcp", fmt.Sprintf(":%d", port))

	// if err, return err
	if listenerErr != nil {
		return nil, listenerErr
	}

	// create server instance with the listener
	server := &Server{listener: listener}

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

	// response to connection with writer
	response := "HTTP/1.1 200 OK\r\n" + // Status line
		"Content-Type: text/plain\r\n" + // Example header
		"Content-Length: 13\r\n" + // Content length header
		"\r\n" + // Blank line to separate headers from the body
		"Hello World!\n" // Body
	connection.Write([]byte(response))
	return

}
