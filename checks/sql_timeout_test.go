package checks

import (
	gocontext "context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/flanksource/canary-checker/api/context"
	v1 "github.com/flanksource/canary-checker/api/v1"
	dutyCtx "github.com/flanksource/duty/context"
)

const sqlTimeoutTestDriver = "canary-checker-sql-timeout-test"

func init() {
	sql.Register(sqlTimeoutTestDriver, blockingDriver{})
}

type blockingDriver struct{}

func (blockingDriver) Open(mode string) (driver.Conn, error) {
	return blockingConn{blockOnRows: mode == "rows"}, nil
}

type blockingConn struct {
	blockOnRows bool
}

func (blockingConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (blockingConn) Close() error                        { return nil }
func (blockingConn) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }
func (c blockingConn) QueryContext(ctx gocontext.Context, _ string, _ []driver.NamedValue) (driver.Rows, error) {
	if c.blockOnRows {
		return &blockingRows{ctx: ctx}, nil
	}
	<-ctx.Done()
	return nil, ctx.Err()
}

type blockingRows struct {
	ctx         gocontext.Context
	returnedRow bool
}

func (*blockingRows) Columns() []string { return []string{"value"} }
func (*blockingRows) Close() error      { return nil }

func (r *blockingRows) Next(dest []driver.Value) error {
	if !r.returnedRow {
		dest[0] = int64(1)
		r.returnedRow = true
		return nil
	}
	<-r.ctx.Done()
	return r.ctx.Err()
}

func TestQuerySQLAppliesTimeout(t *testing.T) {
	check := &v1.SQLCheck{Timeout: 1}
	timeout := check.GetQueryTimeout()

	ctx := context.New(dutyCtx.New(), v1.Canary{})
	done := make(chan error, 1)
	go func() {
		_, err := querySQL(ctx, sqlTimeoutTestDriver, "", "SELECT 1", timeout)
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, gocontext.DeadlineExceeded) {
			t.Fatalf("expected a deadline error, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("query timeout of 1s was not applied")
	}
}

func TestQuerySQLTimeoutWhileReadingRows(t *testing.T) {
	ctx := context.New(dutyCtx.New(), v1.Canary{})
	check := &v1.SQLCheck{Timeout: 1}

	details, err := querySQL(ctx, sqlTimeoutTestDriver, "rows", "SELECT 1", check.GetQueryTimeout())
	if !errors.Is(err, gocontext.DeadlineExceeded) {
		t.Fatalf("expected a deadline error after reading a row, got %v (details: %+v)", err, details)
	}
	if len(details.Rows) != 1 {
		t.Fatalf("expected one row before the deadline, got %d", len(details.Rows))
	}
}
