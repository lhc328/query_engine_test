package driver

// QueryTranslator 查询翻译器接口
type QueryTranslator interface {
	Translate(universal *UniversalQueryRequest) (*QueryRequest, error)
}
