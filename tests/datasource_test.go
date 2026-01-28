package tests

import (
	"context"
	"os"
	"testing"

	"ip2country/config"
	"ip2country/datasource"
	"ip2country/entities"

	"github.com/stretchr/testify/require"
)

const testCSVContent = `start_ip,end_ip,country,city
1.0.0.0,1.0.0.255,AU,Sydney
2.22.0.0,2.22.255.255,GB,London
8.8.8.0,8.8.8.255,US,Mountain View`

func setupTestDataSource(t *testing.T, csvContent string) datasource.Ip2Country {
	t.Helper()

	tmpFile, err := os.CreateTemp("", "ip_test_*.csv")
	require.NoError(t, err)
	t.Cleanup(func() { os.Remove(tmpFile.Name()) })

	_, err = tmpFile.WriteString(csvContent)
	require.NoError(t, err)
	tmpFile.Close()

	cfg := config.Config{
		DataSourceType: config.TypeCSV,
		DataSourcePath: tmpFile.Name(),
	}

	ds, err := datasource.New(cfg)
	require.NoError(t, err)

	return ds
}

func TestCSVDataSource_GetData(t *testing.T) {
	ds := setupTestDataSource(t, testCSVContent)
	ctx := context.Background()

	tests := []struct {
		name        string
		ip          string
		want        entities.IpData
		wantErr     error
		wantErrText string
	}{
		{
			name: "valid_AU",
			ip:   "1.0.0.100",
			want: entities.IpData{Country: "AU", City: "Sydney"},
		},
		{
			name: "valid_GB",
			ip:   "2.22.233.255",
			want: entities.IpData{Country: "GB", City: "London"},
		},
		{
			name: "valid_US",
			ip:   "8.8.8.8",
			want: entities.IpData{Country: "US", City: "Mountain View"},
		},
		{
			name:    "ip_not_found",
			ip:      "99.99.99.99",
			wantErr: datasource.ErrIPNotFound,
		},
		{
			name:        "invalid_ip",
			ip:          "invalid-ip",
			wantErrText: "invalid ip address",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := ds.GetData(ctx, tt.ip)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			if tt.wantErrText != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tt.wantErrText)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want.Country, data.Country)
			require.Equal(t, tt.want.City, data.City)
		})
	}
}

func TestCSVDataSource_ContextCancellation(t *testing.T) {
	ds := setupTestDataSource(t, testCSVContent)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := ds.GetData(ctx, "1.0.0.100")
	require.NoError(t, err, "datasource should still work with cancelled context for in-memory lookup")
}
