package server

import (
	"database/sql"
	"fmt"
	"strings"
)

type Connection struct {
	source string
	Name   string
	DB     *sql.DB
}

func Init(source, name string) (c Connection, err error) {
	c.source, c.Name = source, name
	c.DB, err = sql.Open("sqlite3", source)
	return c, err
}

func readRow(rows *sql.Rows) (map[string]any, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	ans := make(map[string]any)
	data := make([]any, len(columns))
	if err = rows.Scan(&data); err != nil {
		return nil, err
	}
	for i, column := range columns {
		ans[column] = data[i]
	}
	return ans, nil
}

func (c Connection) GetRows() (res []Row, err error) {
	resp, err := c.DB.Query(`
		SELECT * FROM ?
	`, c.Name)
	if err != nil {
		return nil, err
	}
	defer resp.Close()
	res = make([]Row, 0)
	for resp.Next() {
		newRow, err := readRow(resp)
		if err != nil {
			return nil, err
		}
		res = append(res, newRow)
	}
	return res, nil
}

func (c Connection) GetRow(column string, value any) (res Row, err error) {
	resp, err := c.DB.Query(`
		SELECT * FROM ? WHERE ? = ?
	`, c.Name, column, value)
	if err != nil {
		return nil, err
	}
	defer resp.Close()
	data := make([]Row, 0)
	for resp.Next() {
		newRow, err := readRow(resp)
		if err != nil {
			return nil, err
		}
		data = append(data, newRow)
	}
	if len(data) != 1 {
		return nil, fmt.Errorf("incorrect query")
	}
	return data[0], nil
}

func (c Connection) AddRow(row Row) error {
	query := strings.Builder{}
	query.WriteString("INSERT INTO ")
	query.WriteString(c.Name)
	query.WriteString(" ( ")
	flag := false
	for column, _ := range row {
		if flag {
			query.WriteString(", ")
		}
		flag = true
		query.WriteString(column)
	}
	query.WriteString(") VALUES (")
	flag = false
	for range row {
		if flag {
			query.WriteString(", ")
		}
		flag = true
		query.WriteString("?")
	}
	query.WriteString(")")
	_, err := c.DB.Exec(query.String())
	return err
}

func (c Connection) DeleteRow(id int) error {
	_, err := c.DB.Exec(`
		DELETE FROM ? WHERE id=?
	`, c.Name, id)
	return err
}
