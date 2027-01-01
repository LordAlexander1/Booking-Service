package internal

import (
	"errors"
	"net/http"
)

type WritingErr struct {
	Err error
}

func (w *WritingErr) Error() string {
	return w.Err.Error()
}

func (w *WritingErr) Unwrap() error {
	return w.Err
}

var (
	UnknownRoomErr = errors.New("no such room in the university")
	IncorrectInput = errors.New("incorrect input")
)

type Handler struct {
	Classrooms Connection
	Hosts      Connection
}

type AppHandler func(r http.ResponseWriter, req *http.Request) error
