package session

import (
	"errors"
	"geeorm/clause"
	"reflect"
)

// ErrNotFound is returned when a query finds no matching record.
var ErrNotFound = errors.New("geeorm: record not found")

func (s *Session) Insert(values ...interface{}) (int64, error) {
	recordValues := make([]interface{}, 0)
	for _, value := range values {
		table := s.Model(value).RefTable()
		s.clause.Set(clause.INSERT, table.Name, table.FieldNames)
		recordValues = append(recordValues, table.RecordValues(value))
	}

	s.clause.Set(clause.VALUES, recordValues...)
	sql, vars := s.clause.Build(clause.INSERT, clause.VALUES)
	result, err := s.Raw(sql, vars...).Exec()
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func (s *Session) Find(values interface{}) error {
	destSlice := reflect.Indirect(reflect.ValueOf(values))
	destType := destSlice.Type().Elem()
	table := s.Model(reflect.New(destType).Elem().Interface()).RefTable()

	s.clause.Set(clause.SELECT, table.Name, table.FieldNames)
	sql, vars := s.clause.Build(clause.SELECT, clause.WHERE, clause.ORDERBY, clause.LIMIT, clause.GROUPBY, clause.HAVING)
	rows, err := s.Raw(sql, vars...).QueryRows()
	if err != nil {
		return err
	}

	for rows.Next() {
		dest := reflect.New(destType).Elem()
		var values []interface{}
		for _, name := range table.FieldNames {
			values = append(values, dest.FieldByName(name).Addr().Interface())
		}
		if err := rows.Scan(values...); err != nil {
			return err
		}
		destSlice.Set(reflect.Append(destSlice, dest))
	}
	return rows.Close()
}

// support map[string]interface{} or alternating key-value pairs
// e.g.: Update("Name", "Tom", "Age", 18) or Update(map[string]interface{}{"Name": "Tom", "Age": 18})
func (s *Session) Update(kv ...interface{}) (int64, error) {
	if len(kv) == 0 {
		return 0, errors.New("geeorm: Update called with no arguments")
	}
	m, ok := kv[0].(map[string]interface{})
	if !ok {
		m = make(map[string]interface{})
		for i := 0; i < len(kv); i += 2 {
			if i+1 >= len(kv) {
				return 0, errors.New("geeorm: Update requires an even number of key-value arguments")
			}
			key, keyOk := kv[i].(string)
			if !keyOk {
				return 0, errors.New("geeorm: Update key must be a string")
			}
			m[key] = kv[i+1]
		}
	}
	s.clause.Set(clause.UPDATE, s.RefTable().Name, m)
	sql, vars := s.clause.Build(clause.UPDATE, clause.WHERE)
	result, err := s.Raw(sql, vars...).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Delete records with where clause
func (s *Session) Delete() (int64, error) {
	s.clause.Set(clause.DELETE, s.RefTable().Name)
	sql, vars := s.clause.Build(clause.DELETE, clause.WHERE)
	result, err := s.Raw(sql, vars...).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Count records with optional where clause
func (s *Session) Count() (int64, error) {
	s.clause.Set(clause.COUNT, s.RefTable().Name)
	sql, vars := s.clause.Build(clause.COUNT, clause.WHERE)
	row := s.Raw(sql, vars...).QueryRow()
	var tmp int64
	if err := row.Scan(&tmp); err != nil {
		return 0, err
	}
	return tmp, nil
}

// Limit adds limit condition to clause
func (s *Session) Limit(num int) *Session {
	s.clause.Set(clause.LIMIT, num)
	return s
}

// Where adds where condition to clause. Supports parameterized queries:
//
//	s.Where("name = ? AND age > ?", "Tom", 18)
func (s *Session) Where(desc string, args ...interface{}) *Session {
	var vars []interface{}
	s.clause.Set(clause.WHERE, append(append(vars, desc), args...)...)
	return s
}

// OrderBy adds order by condition to clause:
//
//	s.OrderBy("age DESC")
func (s *Session) OrderBy(desc string) *Session {
	s.clause.Set(clause.ORDERBY, desc)
	return s
}

// Join adds a JOIN clause:
//
//	s.Join("LEFT", "Orders", "User.Id = Orders.UserId")
func (s *Session) Join(joinType, tableName, onClause string) *Session {
	s.clause.Set(clause.JOIN, joinType, tableName, onClause)
	return s
}

// GroupBy adds a GROUP BY clause:
//
//	s.GroupBy("city", "age")
func (s *Session) GroupBy(cols ...string) *Session {
	args := make([]interface{}, len(cols))
	for i, c := range cols {
		args[i] = c
	}
	s.clause.Set(clause.GROUPBY, args...)
	return s
}

// Having adds a HAVING clause:
//
//	s.Having("count(*) > ?", 5)
func (s *Session) Having(desc string, args ...interface{}) *Session {
	var vars []interface{}
	s.clause.Set(clause.HAVING, append(append(vars, desc), args...)...)
	return s
}

// First retrieves the first record matching the given conditions.
// Returns ErrNotFound if no record is found.
func (s *Session) First(value interface{}) error {
	dest := reflect.Indirect(reflect.ValueOf(value))
	destSlice := reflect.New(reflect.SliceOf(dest.Type())).Elem()
	if err := s.Limit(1).Find(destSlice.Addr().Interface()); err != nil {
		return err
	}
	if destSlice.Len() == 0 {
		return ErrNotFound
	}
	dest.Set(destSlice.Index(0))
	return nil
}
