package session

import (
	"fmt"
	"geeorm/log"
	"geeorm/schema"
	"reflect"
	"strings"
)

func (s *Session) Model(value interface{}) *Session {
	// nil or different model, update refTable
	if s.refTable == nil || reflect.TypeOf(value) != reflect.TypeOf(s.refTable.Model) {
		s.refTable = schema.Parse(value, s.dialect)
	}
	return s
}

func (s *Session) RefTable() *schema.Schema {
	if s.refTable == nil {
		log.Error("Model is not set")
	}
	return s.refTable
}

func (s *Session) CreateTable() error {
	table := s.RefTable()
	if table == nil {
		return fmt.Errorf("geeorm: Model not set")
	}
	var columns []string
	for _, field := range table.Fields {
		col := fmt.Sprintf("%s %s", field.Name, field.Type)
		if field.Tag != "" {
			col += " " + field.Tag
		}
		columns = append(columns, col)
	}
	desc := strings.Join(columns, ", ")
	_, err := s.Raw(fmt.Sprintf("CREATE TABLE %s (%s);", table.Name, desc)).Exec()
	return err
}

func (s *Session) DropTable() error {
	table := s.RefTable()
	if table == nil {
		return fmt.Errorf("geeorm: Model not set")
	}
	_, err := s.Raw(fmt.Sprintf("DROP TABLE IF EXISTS %s", table.Name)).Exec()
	return err
}

func (s *Session) HasTable() bool {
	table := s.RefTable()
	if table == nil {
		return false
	}
	sql, values := s.dialect.TableExistSQL(table.Name)
	row := s.Raw(sql, values...).QueryRow()
	var tmp string
	if err := row.Scan(&tmp); err != nil {
		return false
	}
	return tmp == table.Name
}
