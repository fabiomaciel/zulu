package main

import (
	"fmt"
	"net"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	//start listening on port 6379
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	//wait for accept new connections
	//each connection dispatch to go routine to threat commands
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {

	buf := make([]byte, 1024)
	for {
		buffer_size, err := conn.Read(buf)
		if err != nil {
			break
		}
		line := strings.Split(string(buf[:buffer_size]), "\r\n")

		//elements_number := line[0]
		//command_size := line[1]

		command := line[2]
		command = cleanCommand(command)

		var args []string
		if len(line) > 3 {
			args = line[3:]
		}

		switch command {
		case "QUIT":
			conn.Close()
			return
		case "ECHO":
			if len(args) < 1 {
				conn.Write([]byte("-ERR wrong number of arguments for 'echo' command\r\n"))
			} else {
				resp := fmt.Sprintf("%s\r\n%s\r\n", args[0], args[1])
				conn.Write([]byte(resp))
			}
		default:
			conn.Write([]byte("+PONG\r\n"))
		}

	}
}

func cleanCommand(command string) string {
	command = strings.TrimSpace(command)
	command = strings.ToUpper(command)
	command = strings.NewReplacer("\r", "", "\n", "").Replace(command)

	return command
}
