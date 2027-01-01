package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/m/internal"
)

func main() {
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	scanner := bufio.NewScanner(os.Stdin)
	var err error
loop:
	for scanner.Scan() {
		data := scanner.Text()
		args := strings.Split(data, " ")
		if len(args) < 2 {
			fmt.Println("input is too small")
			continue
		}
		if args[0] != "./client" {
			fmt.Println("incorrect input, first item should be ./client but is", args[0])
			continue
		}
		processAnswer := func(statusCode int, resp string, queryErr error) {
			if queryErr != nil {
				fmt.Println("failed to make query to server, error=", err)
			} else {
				fmt.Println("query finished with status code", statusCode)
				fmt.Println("answer:", resp)
			}
		}
		switch {
		case len(args) == 2 && args[1] == "healthcheck":
			statusCode, resp, queryErr := internal.HealthCheck(&client)
			processAnswer(statusCode, resp, queryErr)
		case len(args) == 2 && args[1] == "classrooms_list":
			statusCode, resp, queryErr := internal.GetAllClassrooms(&client)
			processAnswer(statusCode, resp, queryErr)
		case len(args) == 3 && args[1] == "get_classroom":
			statusCode, resp, queryErr := internal.GetParticularClassroom(&client, args[2])
			processAnswer(statusCode, resp, queryErr)
		case len(args) == 4 && args[1] == "delete":
			var id int
			id, err = strconv.Atoi(args[3])
			if err != nil {
				fmt.Println("unknown id =", args[3])
				continue loop
			}
			statusCode, resp, queryErr := internal.DeleteClassroom(&client, args[2], id)
			processAnswer(statusCode, resp, queryErr)
		case len(args) == 5 && args[1] == "add":
			var size int
			size, err = strconv.Atoi(args[4])
			if err != nil {
				fmt.Println("unknown value for size", size)
				continue loop
			}
			statusCode, resp, queryErr := internal.AddNewClassroom(&client, args[2], args[3], size)
			processAnswer(statusCode, resp, queryErr)
		case len(args) == 2 && args[1] == "hosts_list":
			statusCode, resp, queryErr := internal.GetAllHosts(&client)
			processAnswer(statusCode, resp, queryErr)
		case len(args) == 3 && args[1] == "get_classroom_host":
			statusCode, resp, queryErr := internal.GetHostForClassroom(&client, args[2])
			processAnswer(statusCode, resp, queryErr)
		default:
			fmt.Println("unknown query")
		}
	}
	if err = scanner.Err(); err != nil {
		fmt.Println("error while reading:", err)
	}
}
