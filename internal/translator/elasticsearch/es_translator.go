package elasticsearch

import (
	"fmt"
	"olap-gateway/pkg/driver"
)

// Translator Elasticsearch 查询翻译器
type Translator struct{}

func NewTranslator() *Translator {
	return &Translator{}
}

func (t *Translator) Translate(universal *driver.UniversalQueryRequest) (*driver.QueryRequest, error) {
	if universal.From.Table == "" {
		return nil, fmt.Errorf("table/index is required")
	}

	if len(universal.Joins) > 0 {
		return nil, fmt.Errorf("elasticsearch does not support join queries")
	}

	dsl, err := t.buildDSL(universal)
	if err != nil {
		return nil, err
	}

	return &driver.QueryRequest{
		Engine:  "elasticsearch",
		Index:   universal.From.Table,
		DSL:     dsl,
		Timeout: universal.Timeout,
	}, nil
}

func (t *Translator) buildDSL(req *driver.UniversalQueryRequest) (map[string]interface{}, error) {
	dsl := make(map[string]interface{})

	if len(req.Select) > 0 {
		fields := make([]string, 0, len(req.Select))
		for _, item := range req.Select {
			fields = append(fields, item.Field)
		}
		dsl["_source"] = fields
	}

	if len(req.Filters) > 0 {
		boolQuery := make(map[string]interface{})
		mustClauses := make([]map[string]interface{}, 0)

		for _, filter := range req.Filters {
			clause, err := t.buildFilter(filter)
			if err != nil {
				return nil, err
			}
			mustClauses = append(mustClauses, clause)
		}

		boolQuery["must"] = mustClauses
		dsl["query"] = map[string]interface{}{
			"bool": boolQuery,
		}
	}

	if len(req.OrderBy) > 0 {
		sortArr := make([]map[string]interface{}, 0, len(req.OrderBy))
		for _, order := range req.OrderBy {
			orderMap := make(map[string]interface{})
			sortOrder := "asc"
			if order.Desc {
				sortOrder = "desc"
			}
			orderMap[order.Field] = map[string]string{
				"order": sortOrder,
			}
			sortArr = append(sortArr, orderMap)
		}
		dsl["sort"] = sortArr
	}

	if req.Limit > 0 {
		dsl["size"] = req.Limit
	} else {
		dsl["size"] = 10
	}

	if req.Offset > 0 {
		dsl["from"] = req.Offset
	}

	return dsl, nil
}

func (t *Translator) buildFilter(filter driver.Filter) (map[string]interface{}, error) {
	switch filter.Operator {
	case driver.OpEqual:
		return map[string]interface{}{
			"term": map[string]interface{}{
				filter.Field: filter.Value,
			},
		}, nil
	case driver.OpNotEqual:
		return map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"term": map[string]interface{}{
						filter.Field: filter.Value,
					},
				},
			},
		}, nil
	case driver.OpGreater:
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"gt": filter.Value,
				},
			},
		}, nil
	case driver.OpGreaterEqual:
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"gte": filter.Value,
				},
			},
		}, nil
	case driver.OpLess:
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"lt": filter.Value,
				},
			},
		}, nil
	case driver.OpLessEqual:
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"lte": filter.Value,
				},
			},
		}, nil
	case driver.OpIn:
		values, ok := filter.Value.([]interface{})
		if !ok {
			return nil, fmt.Errorf("'in' operator requires array value")
		}
		return map[string]interface{}{
			"terms": map[string]interface{}{
				filter.Field: values,
			},
		}, nil
	case driver.OpNotIn:
		values, ok := filter.Value.([]interface{})
		if !ok {
			return nil, fmt.Errorf("'not_in' operator requires array value")
		}
		return map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"terms": map[string]interface{}{
						filter.Field: values,
					},
				},
			},
		}, nil
	case driver.OpLike:
		val, ok := filter.Value.(string)
		if !ok {
			return nil, fmt.Errorf("'like' operator requires string value")
		}
		return map[string]interface{}{
			"wildcard": map[string]interface{}{
				filter.Field: val,
			},
		}, nil
	case driver.OpIsNull:
		return map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": map[string]interface{}{
					"exists": map[string]interface{}{
						"field": filter.Field,
					},
				},
			},
		}, nil
	case driver.OpIsNotNull:
		return map[string]interface{}{
			"exists": map[string]interface{}{
				"field": filter.Field,
			},
		}, nil
	case driver.OpBetween:
		values, ok := filter.Value.([]interface{})
		if !ok || len(values) != 2 {
			return nil, fmt.Errorf("'between' operator requires array with 2 values")
		}
		return map[string]interface{}{
			"range": map[string]interface{}{
				filter.Field: map[string]interface{}{
					"gte": values[0],
					"lte": values[1],
				},
			},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported operator: %s", filter.Operator)
	}
}
