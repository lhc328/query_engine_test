package driver

// QueryTranslator 查询翻译器接口
// 将通用查询请求转换为各引擎特定的查询请求
type QueryTranslator interface {
	Translate(universal *UniversalQueryRequest) (*QueryRequest, error)
}
