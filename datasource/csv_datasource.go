package datasource

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"ip2country/config"
	"log/slog"
	"net"
	"os"
	"sort"

	"ip2country/entities"
)

var ErrIPNotFound = errors.New("ip not found")

type ipRange struct {
	StartIP uint32
	EndIP   uint32
	Data    entities.IpData
}

type CSVDataSource struct {
	ranges []ipRange
}

func newCSVDataSource(filePath string, cfg config.Config) (*CSVDataSource, error) {
	if cfg.DataSourcePath == "" {
		return nil, fmt.Errorf("datasource path is required")
	}
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	ranges, err := parseCSV(file)
	if err != nil {
		return nil, err
	}

	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].StartIP < ranges[j].StartIP
	})

	return &CSVDataSource{ranges: ranges}, nil
}

func (ds CSVDataSource) GetData(ctx context.Context, ip string) (entities.IpData, error) {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return entities.IpData{}, errors.New("invalid ip address")
	}

	ipv4 := parsedIP.To4()
	if ipv4 == nil {
		return entities.IpData{}, errors.New("only ipv4 is supported")
	}

	ipNum := ipToUint32(ipv4)

	idx := sort.Search(len(ds.ranges), func(i int) bool {
		return ds.ranges[i].EndIP >= ipNum
	})

	if idx < len(ds.ranges) && ds.ranges[idx].StartIP <= ipNum {
		return ds.ranges[idx].Data, nil
	}

	return entities.IpData{}, ErrIPNotFound
}

func parseCSV(r io.Reader) ([]ipRange, error) {
	reader := csv.NewReader(r)

	_, err := reader.Read()
	if err != nil {
		return nil, err
	}

	ranges := make([]ipRange, 0)
	lineNum := 1 // header already read

	for {
		lineNum++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		if len(record) < 4 {
			continue
		}

		startIP := net.ParseIP(record[0])
		endIP := net.ParseIP(record[1])
		if startIP == nil || endIP == nil {
			slog.Warn("skipping invalid IP range in CSV", "start", record[0], "end", record[1], "line", lineNum)
			continue
		}

		startIPv4 := startIP.To4()
		endIPv4 := endIP.To4()
		if startIPv4 == nil || endIPv4 == nil {
			slog.Warn("skipping non-IPv4 range in CSV", "start", record[0], "end", record[1], "line", lineNum)
			continue
		}

		ranges = append(ranges, ipRange{
			StartIP: ipToUint32(startIPv4),
			EndIP:   ipToUint32(endIPv4),
			Data: entities.IpData{
				Country: record[2],
				City:    record[3],
			},
		})
	}

	return ranges, nil
}

func ipToUint32(ip net.IP) uint32 {
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}
