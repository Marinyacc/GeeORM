package clause

import (
	"fmt"
	"strings"
)

type generator func(values ...interface{}) (string, []interface{})

var generators map[Type]generator

func init() {
	generators = make(map[Type]generator)
	generators[INSERT] = _insert
	generators[VALUES] = _values
	generators[SELECT] = _select
	generators[LIMIT] = _limit
	generators[WHERE] = _where
	generators[ORDERBY] = _orderBy
	generators[UPDATE] = _update
	generators[DELETE] = _delete
	generators[COUNT] = _count
	generators[JOIN] = _join
	generators[GROUPBY] = _groupBy
	generators[HAVING] = _having
}

func _update(values ...interface{}) (string, []interface{}) {
	tableName := values[0].(string)
	m, ok := values[1].(map[string]interface{})
	if !ok {
		panic(fmt.Sprintf("clause: _update expects map[string]interface{} as second argument, got %T", values[1]))
	}
	var keys []string
	var vars []interface{}
	for k, v := range m {
		keys = append(keys, k+" = ?")
		vars = append(vars, v)
	}
	return fmt.Sprintf("UPDATE %s SET %s", tableName, strings.Join(keys, ", ")), vars
}

func _delete(values ...interface{}) (string, []interface{}) {
	return fmt.Sprintf("DELETE FROM %s", values[0]), []interface{}{}
}

func _count(values ...interface{}) (string, []interface{}) {
	return _select(values[0], []string{"count(*)"})
}

func genBindVars(num int) string {
	var vars []string
	for i := 0; i < num; i++ {
		vars = append(vars, "?")
	}
	return strings.Join(vars, ", ")
}

func _insert(values ...interface{}) (string, []interface{}) {
	// INSERT INTO $tableName ($fields)
	tableName := values[0].(string)
	fields := strings.Join(values[1].([]string), ",")
	return fmt.Sprintf("INSERT INTO %s (%v)", tableName, fields), []interface{}{}
}

func _values(values ...interface{}) (string, []interface{}) {
	// VALUES ($v1), ($v2), ...
	var bindStr string
	var sql strings.Builder
	var vars []interface{}
	sql.WriteString("VALUES ")
	for i, value := range values {
		v, ok := value.([]interface{})
		if !ok {
			panic(fmt.Sprintf("clause: _values expects []interface{} at position %d, got %T", i, value))
		}
		if bindStr == "" {
			bindStr = genBindVars(len(v))
		}
		sql.WriteString(fmt.Sprintf("(%v)", bindStr))
		if i+1 != len(values) {
			sql.WriteString(", ")
		}
		vars = append(vars, v...)
	}
	return sql.String(), vars

}

func _select(values ...interface{}) (string, []interface{}) {
	// SELECT $fields FROM $tableName
	tableName := values[0].(string)
	fields := strings.Join(values[1].([]string), ",")
	return fmt.Sprintf("SELECT %v FROM %s", fields, tableName), []interface{}{}
}

func _limit(values ...interface{}) (string, []interface{}) {
	// LIMIT $num
	return "LIMIT ?", values
}

func _where(values ...interface{}) (string, []interface{}) {
	// WHERE $desc
	desc, vars := values[0], values[1:]
	return fmt.Sprintf("WHERE %s", desc), vars
}

func _orderBy(values ...interface{}) (string, []interface{}) {
	return fmt.Sprintf("ORDER BY %s", values[0]), []interface{}{}
}

func _join(values ...interface{}) (string, []interface{}) {
	// JOIN $joinType $tableName ON $onClause
	joinType := values[0].(string)
	tableName := values[1].(string)
	onClause := values[2].(string)
	return fmt.Sprintf("%s JOIN %s ON %s", joinType, tableName, onClause), []interface{}{}
}

func _groupBy(values ...interface{}) (string, []interface{}) {
	// GROUP BY $columns...
	cols := make([]string, 0, len(values))
	for _, v := range values {
		cols = append(cols, v.(string))
	}
	return fmt.Sprintf("GROUP BY %s", strings.Join(cols, ", ")), []interface{}{}
}

func _having(values ...interface{}) (string, []interface{}) {
	// HAVING $desc
	desc, vars := values[0], values[1:]
	return fmt.Sprintf("HAVING %s", desc), vars
}
