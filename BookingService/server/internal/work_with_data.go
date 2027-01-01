package internal

type Row map[string]any

type DataFrame interface {
	GetRows() ([]Row, error)
	GetRow(string, any) (Row, error)
	AddRow(Row) error
	DeleteRow(int) error
}

type DFError struct {
	Err error
}

func (e *DFError) Error() string {
	return e.Err.Error()
}

func (e *DFError) Unwrap() error {
	return e.Err
}
