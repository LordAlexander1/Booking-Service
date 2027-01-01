package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func processQuery(client *http.Client, path string) (statusCode int, body string, err error) {
	var resp *http.Response
	resp, err = client.Get(path)
	if err != nil {
		return 404, "", err
	}
	defer func() {
		closingErr := resp.Body.Close()
		if err == nil {
			err = closingErr
		}
	}()
	var data []byte
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return 404, "", err
	}
	statusCode, body = resp.StatusCode, string(data)
	return statusCode, body, err
}

func HealthCheck(client *http.Client) (statusCode int, body string, err error) {
	return processQuery(client, "http://localhost:8080/health")
}

func GetAllClassrooms(client *http.Client) (statusCode int, body string, err error) {
	return processQuery(client, "http://localhost:8080/classrooms")
}

func GetParticularClassroom(client *http.Client, room string) (statusCode int, body string, err error) {
	return processQuery(client, "http://localhost:8080/classrooms/{room}")
}

func AddNewClassroom(client *http.Client, classroom string, roomType string,
	size int) (statusCode int, body string, err error) {
	var jsonData []byte
	jsonData, err = json.Marshal(map[string]any{
		"classroom": classroom,
		"roomType":  roomType,
		"size":      size,
	})
	if err != nil {
		return 404, "", err
	}
	var resp *http.Response
	resp, err = client.Post("http://localhost:8080/classrooms", "encoding/json",
		bytes.NewBuffer(jsonData))
	if err != nil {
		return 404, "", err
	}
	defer func() {
		closingErr := resp.Body.Close()
		if err == nil {
			err = closingErr
		}
	}()
	var outputData []byte
	outputData, err = io.ReadAll(resp.Body)
	if err != nil {
		return 404, "", err
	}
	return resp.StatusCode, string(outputData), nil
}

func DeleteClassroom(client *http.Client, room string, id int) (statusCode int, body string, err error) {
	var resp *http.Response
	resp, err = client.Post(fmt.Sprintf("http://localhost:8080/classrooms/%s", room), "text/plain",
		strings.NewReader(strconv.Itoa(id)))
	if err != nil {
		return 500, "", err
	}
	defer func() {
		closingErr := resp.Body.Close()
		if err == nil {
			err = closingErr
		}
	}()
	var data []byte
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return 404, "", err
	}
	return resp.StatusCode, string(data), nil
}

func GetAllHosts(client *http.Client) (statusCode int, body string, err error) {
	return processQuery(client, "http://localhost:8080/hosts")
}

func GetHostForClassroom(client *http.Client, room string) (statusCode int, body string, err error) {
	return processQuery(client, fmt.Sprintf("http://localhost:8080/classrooms/%s/hosts", room))
}
