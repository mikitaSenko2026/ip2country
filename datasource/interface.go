package datasource

import (
	"context"
	"fmt"
	"ip2country/config"
	"ip2country/entities"
)

type Ip2Country interface {
	GetData(ctx context.Context, ip string) (entities.IpData, error)
}

func New(cfg config.Config) (Ip2Country, error) {
	if cfg.DataSourcePath == "" {
		return nil, fmt.Errorf("datasource path is required")
	}

	switch cfg.DataSourceType {
	case config.TypeCSV:
		return newCSVDataSource(cfg.DataSourcePath, cfg)
	default:
		return nil, fmt.Errorf("unknown datasource type: %s", config.TypeCSV)
	}
}
