package doris

import (
	"fmt"
	"olap-gateway/pkg/driver"
	"strconv"
	"strings"
)

// Translator Doris 查询翻译器
type Translator struct{}

func NewTranslator() *Translator {
	return &Translator{}
}

func (t *Translator) Translate(universal *driver.UniversalQueryRequest) (*driver.QueryRequest, error) {
	if universal.From.Table == "" {
		return nil, fmt.Errorf("from table is required")
	}

	sql, err := t.buildSQL(universal)
	if err != nil {
		return nil, err
	}

	return &driver.QueryRequest{
		Engine:  "doris",
		SQL:     sql,
		Timeout: universal.Timeout,
	}, nil
}

func (t *Translator) buildSQL(req *driver.UniversalQueryRequest) (string, error) {
	var sb strings.Builder

	// SELECT 子句
	sb.WriteString("SELECT ")
	if len(req.Select) == 0 {
		sb.WriteString("*")
	} else {
		for i, item := range req.Select {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(escapeFieldWithAlias(item.Field))
			if item.Alias != "" {
				sb.WriteString(" AS ")
				sb.WriteString(escapeIdentifier(item.Alias))
			}
		}
	}

	// FROM 子句
	sb.WriteString(" FROM ")
	sb.WriteString(escapeIdentifier(req.From.Table))
	if req.From.Alias != "" {
		sb.WriteString(" AS ")
		sb.WriteString(escapeIdentifier(req.From.Alias))
	}

	// JOIN 子句
	for _, join := range req.Joins {
		switch join.Type {
		case driver.JoinInner:
			sb.WriteString(" INNER JOIN ")
		case driver.JoinLeft:
			sb.WriteString(" LEFT JOIN ")
		case driver.JoinRight:
			sb.WriteString(" RIGHT JOIN ")
		default:
			sb.WriteString(" INNER JOIN ")
		}
		sb.WriteString(escapeIdentifier(join.Table.Table))
		if join.Table.Alias != "" {
			sb.WriteString(" AS ")
			sb.WriteString(escapeIdentifier(join.Table.Alias))
		}
		// ON 条件
		if len(join.On) > 0 {
			sb.WriteString(" ON ")
			for i, on := range join.On {
				if i > 0 {
					sb.WriteString(" AND ")
				}
				sb.WriteString(escapeFieldWithAlias(on.Left))
				sb.WriteString(" = ")
				sb.WriteString(escapeFieldWithAlias(on.Right))
			}
		}
	}

	// WHERE 子句
	if len(req.Filters) > 0 {
		sb.WriteString(" WHERE ")
		whereClause, err := t.buildWhere(req.Filters)
		if err != nil {
			return "", err
		}
		sb.WriteString(whereClause)
	}

	// ORDER BY 子句
	if len(req.OrderBy) > 0 {
		sb.WriteString(" ORDER BY ")
		for i, order := range req.OrderBy {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(escapeFieldWithAlias(order.Field))
			if order.Desc {
				sb.WriteString(" DESC")
			} else {
				sb.WriteString(" ASC")
			}
		}
	}

	// LIMIT/OFFSET 子句
	if req.Limit > 0 {
		sb.WriteString(" LIMIT ")
		sb.WriteString(strconv.Itoa(req.Limit))
		if req.Offset > 0 {
			sb.WriteString(" OFFSET ")
			sb.WriteString(strconv.Itoa(req.Offset))
		}
	}

	return sb.String(), nil
}

func (t *Translator) buildWhere(filters []driver.Filter) (string, error) {
	var conditions []string

	for _, filter := range filters {
		cond, err := t.buildCondition(filter)
		if err != nil {
			return "", err
		}
		conditions = append(conditions, cond)
	}

	return strings.Join(conditions, " AND "), nil
}

func (t *Translator) buildCondition(filter driver.Filter) (string, error) {
	field := escapeFieldWithAlias(filter.Field)

	switch filter.Operator {
	case driver.OpEqual:
		return fmt.Sprintf("%s = %s", field, escapeValue(filter.Value)), nil
	case driver.OpNotEqual:
		return fmt.Sprintf("%s != %s", field, escapeValue(filter.Value)), nil
	case driver.OpGreater:
		return fmt.Sprintf("%s > %s", field, escapeValue(filter.Value)), nil
	case driver.OpGreaterEqual:
		return fmt.Sprintf("%s >= %s", field, escapeValue(filter.Value)), nil
	case driver.OpLess:
		return fmt.Sprintf("%s < %s", field, escapeValue(filter.Value)), nil
	case driver.OpLessEqual:
		return fmt.Sprintf("%s <= %s", field, escapeValue(filter.Value)), nil
	case driver.OpIn:
		values, ok := filter.Value.([]interface{})
		if !ok {
			return "", fmt.Errorf("'in' operator requires array value")
		}
		inClause := t.buildInClause(values)
		return fmt.Sprintf("%s IN (%s)", field, inClause), nil
	case driver.OpNotIn:
		values, ok := filter.Value.([]interface{})
		if !ok {
			return "", fmt.Errorf("'not_in' operator requires array value")
		}
		inClause := t.buildInClause(values)
		return fmt.Sprintf("%s NOT IN (%s)", field, inClause), nil
	case driver.OpLike:
		val, ok := filter.Value.(string)
		if !ok {
			return "", fmt.Errorf("'like' operator requires string value")
		}
		return fmt.Sprintf("%s LIKE '%s'", field, escapeString(val)), nil
	case driver.OpIsNull:
		return fmt.Sprintf("%s IS NULL", field), nil
	case driver.OpIsNotNull:
		return fmt.Sprintf("%s IS NOT NULL", field), nil
	case driver.OpBetween:
		values, ok := filter.Value.([]interface{})
		if !ok || len(values) != 2 {
			return "", fmt.Errorf("'between' operator requires array with 2 values")
		}
		return fmt.Sprintf("%s BETWEEN %s AND %s", field, escapeValue(values[0]), escapeValue(values[1])), nil
	default:
		return "", fmt.Errorf("unsupported operator: %s", filter.Operator)
	}
}

func (t *Translator) buildInClause(values []interface{}) string {
	var parts []string
	for _, v := range values {
		parts = append(parts, escapeValue(v))
	}
	return strings.Join(parts, ", ")
}

func escapeIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

func escapeFieldWithAlias(field string) string {
	parts := strings.SplitN(field, ".", 2)
	if len(parts) == 2 {
		return escapeIdentifier(parts[0]) + "." + escapeIdentifier(parts[1])
	}
	return escapeIdentifier(field)
}

func escapeString(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func escapeValue(v interface{}) string {
	switch val := v.(type) {
	case string:
		return "'" + escapeString(val) + "'"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%f", val)
	case bool:
		if val {
			return "1"
		}
		return "0"
	case nil:
		return "NULL"
	default:
		return fmt.Sprintf("'%v'", val)
	}
}
