// Package search Elasticsearch 搜索引擎管理package search

package search

import (
	"fmt"

	"github.com/ZhaoZ3y/feedvideo/internal/config"
	"github.com/elastic/go-elasticsearch/v8"
)

// InitElasticsearch 初始化 Elasticsearch 客户端
func InitElasticsearch(cfg *config.ESConfig) (*elasticsearch.Client, error) {
	esConfig := elasticsearch.Config{
		Addresses: cfg.Addresses,
		Username:  cfg.Username,
		Password:  cfg.Password,
	}

	client, err := elasticsearch.NewClient(esConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create elasticsearch client: %w", err)
	}

	return client, nil
}

// Close 关闭 Elasticsearch 连接（通常不需要显式关闭）
func Close(client *elasticsearch.Client) error {
	return nil
}
