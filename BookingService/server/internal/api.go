package internal

import (
	"encoding/json"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func correctClassroom(classroom string) bool {
	if !strings.HasPrefix(classroom, "R") || len(classroom) != 4 {
		return false
	}
	roomNumber, err := strconv.Atoi(classroom[1:])
	if err != nil {
		return false
	}
	return roomNumber >= 100 && roomNumber < 500 && ((roomNumber-1)/10)%10 == 0
}

func (h *Handler) HomePage(w http.ResponseWriter, req *http.Request) error {
	tmpl := template.Must(template.ParseFiles("web/main_page.html"))
	if err := tmpl.Execute(w, ""); err != nil {
		w.WriteHeader(500)
		return err
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) GetClassrooms(w http.ResponseWriter, req *http.Request) error {
	res, err := h.Classrooms.GetRows()
	if err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("query to database failed\n"))
		return err
	}
	resp, _ := json.Marshal(res)
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(resp)
	if err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("error while writing data"))
		return &WritingErr{
			err,
		}
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) HtmlClassrooms(w http.ResponseWriter, req *http.Request) error {
	res, err := h.Classrooms.GetRows()
	if err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("query to database failed\n"))
		return err
	}
	tmpl := template.Must(template.ParseFiles("web/classrooms.html"))
	if err = tmpl.Execute(w, res); err != nil {
		w.WriteHeader(500)
		return err
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) GetClassroom(w http.ResponseWriter, req *http.Request) error {
	room := req.PathValue("room")
	if !correctClassroom(room) {
		w.WriteHeader(400)
		w.Write([]byte("no such room in the university\n"))
		return UnknownRoomErr
	}
	row, err := h.Classrooms.GetRow("classroom", room)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("query to database failed\n"))
		return err
	}
	resp, _ := json.Marshal(row)
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(resp)
	if err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("couldn't write data\n"))
		return &WritingErr{
			err,
		}
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) Healthz(w http.ResponseWriter, req *http.Request) error {
	resp, _ := json.Marshal(map[string]string{
		"message": "server works",
	})
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(resp); err != nil {
		w.WriteHeader(500)
		return &WritingErr{
			err,
		}
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) AddClassroom(w http.ResponseWriter, req *http.Request) error {
	var data struct {
		Classroom string  `json:"classroom"`
		RoomType  *string `json:"roomType"`
		Size      int     `json:"size"`
	}
	err := json.NewDecoder(req.Body).Decode(&data)
	if err != nil {
		w.WriteHeader(400)
		_, _ = w.Write([]byte("incorrect input"))
		return IncorrectInput
	}
	if !correctClassroom(data.Classroom) {
		w.WriteHeader(400)
		w.Write([]byte("incorrect room\n"))
		return UnknownRoomErr
	}
	err = h.Classrooms.AddRow(map[string]any{
		"classroom": data.Classroom,
		"roomType":  data.RoomType,
		"size":      data.Size,
	})
	if err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("couldn't add data to database\n"))
		return err
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) DeleteClassroom(w http.ResponseWriter, req *http.Request) error {
	data, err := io.ReadAll(req.Body)
	if err != nil {
		w.WriteHeader(400)
		_, _ = w.Write([]byte("incorrect input\n"))
		return IncorrectInput
	}
	var id int
	id, err = strconv.Atoi(string(data))
	if err = h.Classrooms.DeleteRow(id); err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("couldn't delete data from database\n"))
		return err
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) GetHosts(w http.ResponseWriter, req *http.Request) error {
	res, err := h.Hosts.GetRows()
	if err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("query to database failed\n"))
		return err
	}
	resp, _ := json.Marshal(res)
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(resp)
	if err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("error while writing data\n"))
		return &WritingErr{
			err,
		}
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) HtmlHosts(w http.ResponseWriter, req *http.Request) error {
	res, err := h.Hosts.GetRows()
	if err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("query to database failed\n"))
		return err
	}
	tmpl := template.Must(template.ParseFiles("web/hosts.html"))
	if err = tmpl.Execute(w, res); err != nil {
		w.WriteHeader(500)
		return err
	}
	w.WriteHeader(200)
	return nil
}

func (h *Handler) GetHost(w http.ResponseWriter, req *http.Request) error {
	room := req.PathValue("room")
	if !correctClassroom(room) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte("incorrect room\n"))
		return UnknownRoomErr
	}
	row, err := h.Classrooms.GetRow("classroom", room)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("query to database failed\n"))
		return err
	}
	hostId := row["host_id"]
	row, err = h.Hosts.GetRow("id", hostId)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("query to database failed\n"))
		return err
	}
	resp, _ := json.Marshal(row)
	w.Header().Set("Content-Type", "application/json")
	if _, err = w.Write(resp); err != nil {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("couldn't write data\n"))
		return &WritingErr{
			err,
		}
	}
	w.WriteHeader(200)
	return nil
}
