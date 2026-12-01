package main

import (
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

type itemProperties struct {
	timestamp int64
	expires   int64
}
type cacheItem struct {
	value      string
	properties itemProperties
}

type listItem struct {
	size       int
	list       []string
	properties itemProperties
}

var cacheStr = make(map[string]cacheItem)

var cacheList = make(map[string]listItem)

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
		//this code is blocking
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {

	writer := createResponseWriter(conn)
	buf := make([]byte, 1024)
	for {
		bufferSize, err := conn.Read(buf)
		if err != nil {
			break
		}

		input := parseCommand(buf, bufferSize)

		switch input.command.value {
		case "PING":
			writer.simple("PONG")
		case "QUIT":
			conn.Close()
			return
		case "ECHO":
			echo(input, writer)
		case "SET":
			setItem(input, writer)
		case "GET":
			getItem(input, writer)
		case "RPUSH":
			rpush(input, writer)
		case "LPUSH":
			lpush(input, writer)
		case "LRANGE":
			lrange(input, writer)
		case "LLEN":
			llen(input, writer)
		case "LPOP":
			lpop(input, writer)
		case "BLPOP":
			blpop(input, writer)
		default:
			writer.wrongNumberOfArgsError()
		}

	}
}

func blpop(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 1 {
		writer.wrongNumberOfArgsError()
		return
	}

	now := time.Now().UnixNano()
	timeout := int64(0)
	if len(input.args) > 1 && input.args[1].value != "0" {
		converted, _ := strconv.ParseFloat(input.args[1].value, 64)
		converted = converted * float64(time.Second)
		timeout = now + int64(converted)
	}

	var item listItem

	for {
		item, _ = cacheList[input.args[0].value]
		now = time.Now().UnixNano()
		if len(item.list) < 1 {
			if now > timeout && timeout != 0 {
				writer.nullArray()
				return
			}
			time.Sleep(1 * time.Second)
			continue
		}
		break
	}

	element := ""

	element = item.list[0]
	item.list = item.list[1:]
	item.size = item.size - 1

	cacheList[input.args[0].value] = item

	writer.array([]string{input.args[0].value, element})

}

func lpop(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 1 {
		writer.wrongNumberOfArgsError()
		return
	}

	item, _ := cacheList[input.args[0].value]

	response := []string{}
	size := 1
	if len(input.args) > 1 {
		size, _ = strconv.Atoi(input.args[1].value)
		size = min(size, len(item.list))
	}

	element := ""
	for i := 0; i < size; i++ {

		if len(item.list) > 0 {

			element = item.list[0]
			item.list = item.list[1:]
			item.size = item.size - 1

			cacheList[input.args[0].value] = item
		}
		response = append(response, element)
	}
	if size <= 1 {
		writer.response(element)
	} else {
		writer.array(response)
	}
}

func llen(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 1 {
		writer.wrongNumberOfArgsError()
		return
	}

	item, _ := cacheList[input.args[0].value]

	writer.int(len(item.list))
}

func echo(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 1 {
		writer.write("-ERR wrong number of arguments for 'echo' command\r\n")
	} else {
		writer.response(input.args[0].value)
	}
}

func lrange(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 3 {
		writer.wrongNumberOfArgsError()
		return
	}

	item, present := cacheList[input.args[0].value]

	list := []string{}

	if present {
		begin := input.args[1].int()
		if begin < 0 {
			begin = (len(item.list)) + begin
			begin = max(0, begin)
		}

		end := input.args[2].int()
		if end < 0 {
			end = (len(item.list)) + end
		}
		end = min(end+1, len(item.list))

		list = item.list[begin:end]
	}

	writer.array(list)
}

func lpush(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 2 {
		writer.wrongNumberOfArgsError()
		return
	}

	item, present := cacheList[input.args[0].value]

	if !present {
		item = listItem{
			size: 0,
			list: []string{},
			properties: itemProperties{
				timestamp: time.Now().Unix(),
			},
		}
	}

	elements := input.args[1:]

	for i := 0; i < len(elements); i++ {

		item.list = slices.Insert(item.list, 0, elements[i].value)
		item.size = len(item.list)

		cacheList[input.args[0].value] = item
	}

	writer.int(item.size)

}

func rpush(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 2 {
		writer.wrongNumberOfArgsError()
		return
	}

	item, present := cacheList[input.args[0].value]

	if !present {
		item = listItem{
			size: 0,
			list: []string{},
			properties: itemProperties{
				timestamp: time.Now().Unix(),
			},
		}
	}

	elements := input.args[1:]

	for i := 0; i < len(elements); i++ {

		item.list = append(item.list, elements[i].value)
		item.size = len(item.list)

		cacheList[input.args[0].value] = item
	}

	writer.int(item.size)

}

func getItem(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 1 {
		writer.wrongNumberOfArgsError()
	} else {
		item, present := cacheStr[input.args[0].value]
		if !present {
			writer.null()
		} else {
			now := time.Now().UnixMilli()
			if item.properties.expires != 0 && item.properties.expires < now {
				delete(cacheStr, input.args[0].value)
				writer.null()
			} else {
				writer.write(parseResponse(item.value))
			}
		}
	}
}

func setItem(input bulkArray, writer ResponseWriter) {
	if len(input.args) < 2 {
		writer.wrongNumberOfArgsError()
	} else {
		item := cacheItem{
			value: input.args[1].value,
			properties: itemProperties{
				timestamp: time.Now().UnixMilli(),
			},
		}

		item = handleSetOptions(input, writer, item)

		cacheStr[input.args[0].value] = item
		writer.ok()
	}
}

func handleSetOptions(input bulkArray, writer ResponseWriter, item cacheItem) cacheItem {
	if len(input.args) > 2 {
		args := input.args[2:]

		for i := 0; i < len(args); i++ {
			if cleanCommand(args[i].value) == "PX" {
				exp, err := strconv.ParseInt(args[i+1].value, 10, 64)
				if err != nil {
					writer.wrongNumberOfArgsError()
				}
				item.properties.expires = item.properties.timestamp + exp
				return item
			}

			if cleanCommand(args[i].value) == "EX" {
				exp, err := strconv.ParseInt(args[i+1].value, 10, 64)
				if err != nil {
					writer.wrongNumberOfArgsError()
				}
				item.properties.expires = item.properties.timestamp + (exp * 1000)
				return item
			}
		}
	}
	return item
}

type ResponseWriter struct {
	conn net.Conn
}

func createResponseWriter(conn net.Conn) ResponseWriter {
	return ResponseWriter{conn}
}

func (r ResponseWriter) write(response string) {
	r.conn.Write([]byte(response))
}

func (r ResponseWriter) int(response int) {
	r.write(parseIntegerResponse(strconv.Itoa(response)))
}

func (r ResponseWriter) response(response string) {
	r.write(parseResponse(response))
}

func (r ResponseWriter) simple(response string) {
	r.write(parseResponseSimpleString(response))
}

func (r ResponseWriter) ok() {
	r.write(parseResponseSimpleString("OK"))
}

func (r ResponseWriter) array(list []string) {
	r.write(parseArray(list))
}

func (r ResponseWriter) writeSimpleError(response string) {
	r.write(parseResponseSimpleStringError(response))
}

func (r ResponseWriter) null() {
	r.write(parseNullResponse())
}

func (r ResponseWriter) nullArray() {
	r.write(parseNullArray())
}

func (r ResponseWriter) wrongNumberOfArgsError() {
	r.writeSimpleError("ERR wrong number of arguments for command")
}

func cleanCommand(command string) string {
	command = strings.TrimSpace(command)
	command = strings.ToUpper(command)
	command = strings.NewReplacer("\r", "", "\n", "").Replace(command)

	return command
}

type bulkArray struct {
	size    int
	command bulkElement
	args    []bulkElement
}

type bulkElement struct {
	size  int
	value string
}

func (element bulkElement) int() int {
	value, _ := strconv.Atoi(element.value)
	return value
}

func parseCommand(commandBuffer []byte, bufferSize int) bulkArray {
	line := strings.Split(string(commandBuffer[:bufferSize]), "\r\n")

	var input bulkArray

	input.size, _ = getArraySize(line[0])
	input.command.size, _ = getElementSize(line[1])

	input.command.value = cleanCommand(line[2])

	if input.size > 1 {
		args := line[3 : input.size*2+1]
		input.args = make([]bulkElement, input.size-1)
		argCount := 0
		for i, value := range args {
			if i%2 == 0 {
				input.args[argCount].size, _ = getElementSize(value)
			} else {
				input.args[argCount].value = value
				argCount++
			}
		}
	}

	return input
}

func getArraySize(size string) (int, error) {
	return getSize(size, "*")
}

func getElementSize(size string) (int, error) {
	return getSize(size, "$")
}

func getSize(size string, replaceableString string) (int, error) {
	return strconv.Atoi(strings.Replace(size, replaceableString, "", 1))
}

func parseResponse(response string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(response), response)
}

func parseResponseSimpleString(response string) string {
	return fmt.Sprintf("+%s\r\n", response)
}

func parseResponseSimpleStringError(response string) string {
	return fmt.Sprintf("-%s\r\n", response)
}

func parseNullResponse() string {
	return "$-1\r\n"
}

func parseNullArray() string {
	return "*-1\r\n"
}

func parseArray(list []string) string {
	response := fmt.Sprintf("*%d\r\n", len(list))
	for _, item := range list {
		response = fmt.Sprintf("%s$%d\r\n%s\r\n", response, len(item), item)
	}
	return response
}

func parseIntegerResponse(response string) string {
	return fmt.Sprintf(":%s\r\n", response)
}
