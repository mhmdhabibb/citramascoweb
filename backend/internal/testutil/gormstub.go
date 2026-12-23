// Package testutil provides a lightweight in-memory database/sql/driver stub
// so repository unit tests can exercise GORM queries, transactions, and error
// paths without a live PostgreSQL instance or external mock libraries.
package testutil

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"sync"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// StubResult holds canned columns and rows returned by a stubbed SELECT query.
type StubResult struct {
	Columns []string
	Rows    [][]driver.Value
}

// StubState controls responses and records activity for a stubbed *gorm.DB.
type StubState struct {
	mu           sync.Mutex
	err          error
	rowsAffected int64
	result       StubResult
	errorQueue   []error
	resultQueue  []StubResult
	queries      []string
	txBegins     int
	txCommits    int
	txRollbacks  int
}

// NewStubDB returns a *gorm.DB backed by an in-memory sql/driver stub and the
// StubState used to configure results/errors and inspect executed SQL.
func NewStubDB() (*gorm.DB, *StubState, error) {
	state := &StubState{rowsAffected: 1}
	sqlDB := sql.OpenDB(&stubConnector{state: state})
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger:                 logger.Default.LogMode(logger.Silent),
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, nil, err
	}
	return db, state, nil
}

// SetError forces all subsequent queries and execs to return err until cleared.
func (s *StubState) SetError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

// QueueError enqueues a one-shot error for the next query or exec call.
func (s *StubState) QueueError(errs ...error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.errorQueue = append(s.errorQueue, errs...)
}

// SetResult sets the default columns and rows returned for all SELECT queries.
func (s *StubState) SetResult(cols []string, rows [][]driver.Value) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.result = StubResult{Columns: cols, Rows: rows}
}

// QueueResult enqueues a one-shot result set for the next SELECT query.
func (s *StubState) QueueResult(cols []string, rows [][]driver.Value) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resultQueue = append(s.resultQueue, StubResult{Columns: cols, Rows: rows})
}

// SetRowsAffected sets the row count returned by subsequent Exec calls.
func (s *StubState) SetRowsAffected(n int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rowsAffected = n
}

// Queries returns a snapshot of all executed SQL statements.
func (s *StubState) Queries() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.queries))
	copy(out, s.queries)
	return out
}

// LastQuery returns the most recently executed SQL statement, or "" if none.
func (s *StubState) LastQuery() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queries) == 0 {
		return ""
	}
	return s.queries[len(s.queries)-1]
}

// Reset clears recorded queries, queued results/errors, and default error.
func (s *StubState) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = nil
	s.rowsAffected = 1
	s.result = StubResult{}
	s.errorQueue = nil
	s.resultQueue = nil
	s.queries = nil
	s.txBegins = 0
	s.txCommits = 0
	s.txRollbacks = 0
}

func (s *StubState) recordAndPopErr(query string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queries = append(s.queries, query)
	if len(s.errorQueue) > 0 {
		err := s.errorQueue[0]
		s.errorQueue = s.errorQueue[1:]
		return err
	}
	return s.err
}

func (s *StubState) popResult() StubResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.resultQueue) > 0 {
		res := s.resultQueue[0]
		s.resultQueue = s.resultQueue[1:]
		return res
	}
	return s.result
}

func (s *StubState) affected() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rowsAffected
}

type stubConnector struct{ state *StubState }

func (c *stubConnector) Connect(context.Context) (driver.Conn, error) {
	return &stubConn{state: c.state}, nil
}

func (c *stubConnector) Driver() driver.Driver { return stubDriver{state: c.state} }

type stubDriver struct{ state *StubState }

func (d stubDriver) Open(string) (driver.Conn, error) { return &stubConn{state: d.state}, nil }

type stubConn struct{ state *StubState }

func (c *stubConn) Prepare(query string) (driver.Stmt, error) {
	return &stubStmt{state: c.state, query: query}, nil
}

func (c *stubConn) Close() error { return nil }

func (c *stubConn) Begin() (driver.Tx, error) {
	c.state.mu.Lock()
	c.state.txBegins++
	c.state.mu.Unlock()
	return &stubTx{state: c.state}, nil
}

func (c *stubConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	if err := c.state.recordAndPopErr(query); err != nil {
		return nil, err
	}
	return stubExecResult{affected: c.state.affected()}, nil
}

func (c *stubConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if err := c.state.recordAndPopErr(query); err != nil {
		return nil, err
	}
	res := c.state.popResult()
	return &stubRows{cols: res.Columns, rows: res.Rows}, nil
}

type stubTx struct{ state *StubState }

func (t *stubTx) Commit() error {
	t.state.mu.Lock()
	t.state.txCommits++
	t.state.mu.Unlock()
	return nil
}

func (t *stubTx) Rollback() error {
	t.state.mu.Lock()
	t.state.txRollbacks++
	t.state.mu.Unlock()
	return nil
}

type stubStmt struct {
	state *StubState
	query string
}

func (s *stubStmt) Close() error  { return nil }
func (s *stubStmt) NumInput() int { return -1 }

func (s *stubStmt) Exec(_ []driver.Value) (driver.Result, error) {
	if err := s.state.recordAndPopErr(s.query); err != nil {
		return nil, err
	}
	return stubExecResult{affected: s.state.affected()}, nil
}

func (s *stubStmt) Query(_ []driver.Value) (driver.Rows, error) {
	if err := s.state.recordAndPopErr(s.query); err != nil {
		return nil, err
	}
	res := s.state.popResult()
	return &stubRows{cols: res.Columns, rows: res.Rows}, nil
}

type stubExecResult struct{ affected int64 }

func (r stubExecResult) LastInsertId() (int64, error) { return 0, nil }
func (r stubExecResult) RowsAffected() (int64, error) { return r.affected, nil }

type stubRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *stubRows) Columns() []string { return r.cols }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	row := r.rows[r.idx]
	r.idx++
	for i := range dest {
		if i < len(row) {
			dest[i] = row[i]
		}
	}
	return nil
}
