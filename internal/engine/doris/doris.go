package doris

import (
	"context"
	"database/sql"
	"fmt"
	"olap-gateway/pkg/driver"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// Driver Doris 驱动
type Driver struct{}

func NewDriver() *Driver {
	return &Driver{}
}

func (d *Driver) Name() string {
	return "doris"
}

func (d *Driver) Connect(config driver.EngineConfig) (driver.EngineConn, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql failed: %w", err)
	}

	if config.MaxOpenConns > 0 {
		db.SetMaxOpenConns(config.MaxOpenConns)
	}
	if config.MaxIdleConns > 0 {
		db.SetMaxIdleConns(config.MaxIdleConns)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping doris failed: %w", err)
	}

	return &Conn{
		db: db,
	}, nil
}

// Conn Doris 连接
type Conn struct {
	db *sql.DB
}

func (c *Conn) Query(ctx context.Context, request driver.QueryRequest) (*driver.QueryResult, error) {
	if request.SQL == "" {
		return nil, fmt.Errorf("sql is required")
	}

	start := time.Now()

	rows, err := c.db.QueryContext(ctx, request.SQL)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("get columns failed: %w", err)
	}

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("get column types failed: %w", err)
	}

	var resultRows [][]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("scan row failed: %w", err)
		}

		row := make([]interface{}, len(columns))
		for i, v := range values {
			row[i] = convertValue(v, columnTypes[i])
		}
		resultRows = append(resultRows, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return &driver.QueryResult{
		Columns: columns,
		Rows:    resultRows,
		Count:   int64(len(resultRows)),
		Took:    time.Since(start),
		Raw:     nil,
	}, nil
}

func (c *Conn) Ping(ctx context.Context) error {
	return c.db.PingContext(ctx)
}

func (c *Conn) Close() error {
	return c.db.Close()
}

func convertValue(v interface{}, ct *sql.ColumnType) interface{} {
	if v == nil {
		return nil
	}

	switch b := v.(type) {
	case []byte:
		return string(b)
	default:
		return v
	}
}
