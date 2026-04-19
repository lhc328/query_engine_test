package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"olap-gateway/pkg/driver"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

// Driver Elasticsearch 驱动
type Driver struct{}

func NewDriver() *Driver {
	return &Driver{}
}

func (d *Driver) Name() string {
	return "elasticsearch"
}

func (d *Driver) Connect(config driver.EngineConfig) (driver.EngineConn, error) {
	cfg := elasticsearch.Config{
		Addresses: config.Addresses,
		Username:  config.User,
		Password:  config.Password,
	}

	esClient, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("create es client failed: %w", err)
	}

	conn := &Conn{
		client: esClient,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping es failed: %w", err)
	}

	return conn, nil
}

// Conn Elasticsearch 连接
type Conn struct {
	client *elasticsearch.Client
}

func (c *Conn) Query(ctx context.Context, request driver.QueryRequest) (*driver.QueryResult, error) {
	if request.Index == "" {
		return nil, fmt.Errorf("index is required")
	}

	start := time.Now()

	var reqBody io.Reader
	if request.DSL != nil {
		dslBytes, err := json.Marshal(request.DSL)
		if err != nil {
			return nil, fmt.Errorf("marshal dsl failed: %w", err)
		}
		reqBody = bytes.NewReader(dslBytes)
	}

	req := esapi.SearchRequest{
		Index: []string{request.Index},
		Body:  reqBody,
	}

	if request.Timeout > 0 {
		req.Timeout = request.Timeout
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("es error: %s", res.String())
	}

	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	var esResult ESResponse
	if err := json.Unmarshal(bodyBytes, &esResult); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	columns, rows := c.transformResult(&esResult)

	return &driver.QueryResult{
		Columns: columns,
		Rows:    rows,
		Count:   esResult.Hits.Total.Value,
		Took:    time.Since(start),
		Raw:     &esResult,
	}, nil
}

func (c *Conn) Ping(ctx context.Context) error {
	req := esapi.InfoRequest{}
	res, err := req.Do(ctx, c.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("ping failed: %s", res.Status())
	}
	return nil
}

func (c *Conn) Close() error {
	return nil
}

func (c *Conn) transformResult(esResult *ESResponse) ([]string, [][]interface{}) {
	if len(esResult.Hits.Hits) == 0 {
		return []string{}, [][]interface{}{}
	}

	columns := make(map[string]bool)
	for _, hit := range esResult.Hits.Hits {
		for k := range hit.Source {
			columns[k] = true
		}
	}

	columnList := make([]string, 0, len(columns))
	for k := range columns {
		columnList = append(columnList, k)
	}

	rows := make([][]interface{}, 0, len(esResult.Hits.Hits))
	for _, hit := range esResult.Hits.Hits {
		row := make([]interface{}, len(columnList))
		for i, col := range columnList {
			row[i] = hit.Source[col]
		}
		rows = append(rows, row)
	}

	return columnList, rows
}

// ESResponse Elasticsearch 搜索响应
type ESResponse struct {
	Took int64 `json:"took"`
	Hits struct {
		Total struct {
			Value int64 `json:"value"`
		} `json:"total"`
		Hits []struct {
			Source map[string]interface{} `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}
