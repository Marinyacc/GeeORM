package geeorm

import (
	"database/sql"
	"fmt"
	"strings"

	"geeorm/dialect"
	"geeorm/log"
	"geeorm/session"
)

// Engine is the main component of geeorm. It manages the database connection
// and the dialect for translating Go types to SQL types.
type Engine struct {
	db      *sql.DB
	dialect dialect.Dialect
}

// TxFunc is the callback function signature for Engine.Transaction.
// The function receives a Session and should return a result and an error.
// If the function returns a non-nil error or panics, the transaction will be
// automatically rolled back. Otherwise, the transaction will be committed.
type TxFunc func(*session.Session) (interface{}, error)

// Transaction executes the given function within a database transaction.
// It handles Begin, Commit, and Rollback automatically. If the callback
// panics or returns an error, the transaction is rolled back.
func (engine *Engine) Transaction(f TxFunc) (result interface{}, err error) {
	s := engine.NewSession()
	if err := s.Begin(); err != nil {
		return nil, err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = s.Rollback()
			panic(p) // re-throw panic after Rollback
		} else if err != nil {
			_ = s.Rollback() // err is non-nil; don't change it
		} else {
			err = s.Commit() // err is nil; if Commit returns error update err
		}
	}()

	return f(s)
}

// NewEngine creates a new Engine instance. It opens a database connection
// using the given driver and data source name, pings the database to verify
// the connection, and validates that the dialect for the driver is registered.
//
// Supported drivers: "sqlite3", "mysql", "postgres"
func NewEngine(driver, source string) (e *Engine, err error) {
	db, err := sql.Open(driver, source)
	if err != nil {
		log.Error(err)
		return
	}
	// Send a ping to make sure the database connection is alive.
	if err = db.Ping(); err != nil {
		log.Error(err)
		return
	}
	// make sure the specific dialect exists
	dial, ok := dialect.GetDialect(driver)
	if !ok {
		log.Errorf("dialect %s Not Found", driver)
		return
	}
	e = &Engine{db: db, dialect: dial}
	log.Info("Connect database success")
	return
}

// NewSession creates a new Session bound to this Engine. Sessions are
// lightweight and not goroutine-safe; create one per goroutine as needed.
func (engine *Engine) NewSession() *session.Session {
	return session.New(engine.db, engine.dialect)
}

// Close closes the underlying database connection.
func (engine *Engine) Close() error {
	log.Info("Close database connection")
	return engine.db.Close()
}

// difference returns elements in a that are not in b (a - b).
func difference(a []string, b []string) (diff []string) {
	mapB := make(map[string]bool)
	for _, v := range b {
		mapB[v] = true
	}
	for _, v := range a {
		if _, ok := mapB[v]; !ok {
			diff = append(diff, v)
		}
	}
	return
}

// Migrate automatically migrates the database table to match the given struct.
// It will add new columns that exist in the struct but not in the table, and
// remove columns that exist in the table but not in the struct.
//
// Note: column removal is done by recreating the table, which may be
// destructive to data in removed columns. Use with caution in production.
func (engine *Engine) Migrate(value interface{}) error {
	_, err := engine.Transaction(func(s *session.Session) (result interface{}, err error) {
		if !s.Model(value).HasTable() {
			log.Infof("table %s doesn't exist", s.RefTable().Name)
			return nil, s.CreateTable()
		}
		table := s.RefTable()
		rows, _ := s.Raw(fmt.Sprintf("SELECT * FROM %s LIMIT 1", table.Name)).QueryRows()
		columns, _ := rows.Columns()
		addCols := difference(table.FieldNames, columns)
		delCols := difference(columns, table.FieldNames)
		log.Infof("added cols %v, deleted cols %v", addCols, delCols)

		for _, col := range addCols {
			f := table.GetField(col)
			sqlStr := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s;", table.Name, f.Name, f.Type)
			if _, err = s.Raw(sqlStr).Exec(); err != nil {
				return
			}
		}

		if len(delCols) == 0 {
			return
		}
		tmp := "tmp_" + table.Name
		fieldStr := strings.Join(table.FieldNames, ", ")
		s.Raw(fmt.Sprintf("CREATE TABLE %s AS SELECT %s from %s;", tmp, fieldStr, table.Name))
		s.Raw(fmt.Sprintf("DROP TABLE %s;", table.Name))
		s.Raw(fmt.Sprintf("ALTER TABLE %s RENAME TO %s;", tmp, table.Name))
		_, err = s.Exec()
		return
	})
	return err
}
