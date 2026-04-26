package translator

import (
	"fmt"
	"olap-gateway/internal/translator/doris"
	"olap-gateway/internal/translator/elasticsearch"
	"olap-gateway/pkg/driver"
)

// GetTranslator 获取指定引擎的翻译器
func GetTranslator(engine string) (driver.QueryTranslator, error) {
	switch engine {
	case "doris":
		return doris.NewTranslator(), nil
	case "elasticsearch":
		return elasticsearch.NewTranslator(), nil
	default:
		return nil, fmt.Errorf("unsupported engine: %s", engine)
	}
}
