package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func getLinesChannel(file io.ReadCloser) <-chan string {
	line := make(chan string)

	go func() {
		defer file.Close()
		defer close(line)

		buffer := make([]byte, 8)
		part := ""

		for {
			n, err := file.Read(buffer)

			if err != nil {
				if err == io.EOF {
					if part != "" {
						line <- part
					}
					break
				}
				log.Fatal(err)
			}

			if n > 0 {
				chunk := string(buffer[:n])
				if strings.ContainsAny(chunk, "\n") {
					parts := strings.Split(chunk, "\n")
					for _, p := range parts[:len(parts)-1] {
						line <- part + p
						part = ""
					}
					part = parts[len(parts)-1]
				} else {
					part = part + chunk
				}
			}

		}
	}()

	return line
}

func main() {
	file, err := os.Open("./messages.txt")

	if err != nil {
		log.Fatal(err)
	}

	for line := range getLinesChannel(file) {
		fmt.Printf("read: %s\n", line)
	}

}
