package server

type Row map[string]any

type DataFrame interface {
	GetRows() ([]Row, error)
	GetRow(string, any) (Row, error)
	AddRow(Row) error
	DeleteRow(int) error
}
