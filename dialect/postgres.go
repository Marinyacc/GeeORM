package dialect

import (
	"fmt"
	"reflect"
	"time"
)

type postgres struct{}

var _ Dialect = (*postgres)(nil)

func init() {
	RegisterDialect("postgres", &postgres{})
}

func (p *postgres) DataTypeOf(typ reflect.Value) string {
	switch typ.Kind() {
	case reflect.Bool:
		return "BOOLEAN"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		return "INTEGER"
	case reflect.Int64:
		return "BIGINT"
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		return "INTEGER"
	case reflect.Uint64:
		return "BIGINT"
	case reflect.Float32:
		return "REAL"
	case reflect.Float64:
		return "DOUBLE PRECISION"
	case reflect.String:
		return "TEXT"
	case reflect.Array, reflect.Slice:
		return "BYTEA"
	case reflect.Struct:
		if _, ok := typ.Interface().(time.Time); ok {
			return "TIMESTAMP"
		}
	}
	panic(fmt.Sprintf("invalid sql type %s (%s)", typ.Type().Name(), typ.Kind()))
}

func (p *postgres) TableExistSQL(tableName string) (string, []interface{}) {
	args := []interface{}{tableName}
	return "SELECT tablename FROM pg_catalog.pg_tables WHERE schemaname = 'public' AND tablename = $1", args
}
