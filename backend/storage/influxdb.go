package storage

import (
	"context"
	"fmt"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"hardware-monitor/collector"
)

type InfluxDBStorage struct {
	client   influxdb2.Client
	writeAPI api.WriteAPI
	queryAPI api.QueryAPI
	bucket   string
	org      string
}

func NewInfluxDBStorage(url, token, org, bucket string) *InfluxDBStorage {
	client := influxdb2.NewClient(url, token)
	return &InfluxDBStorage{
		client:   client,
		writeAPI: client.WriteAPI(org, bucket),
		queryAPI: client.QueryAPI(org),
		bucket:   bucket,
		org:      org,
	}
}

func (s *InfluxDBStorage) Write(metrics *collector.SystemMetrics) error {
	p := influxdb2.NewPointWithMeasurement("system_metrics").
		AddTag("host", metrics.System.Hostname).
		AddField("cpu_usage", metrics.CPU.UsagePercent).
		AddField("memory_used_percent", metrics.Memory.UsedPercent).
		AddField("memory_used", float64(metrics.Memory.Used)).
		AddField("memory_total", float64(metrics.Memory.Total)).
		AddField("disk_used_percent", metrics.Disk.UsedPercent).
		AddField("disk_used", float64(metrics.Disk.Used)).
		AddField("disk_total", float64(metrics.Disk.Total)).
		AddField("disk_read_bytes", float64(metrics.Disk.ReadBytes)).
		AddField("disk_write_bytes", float64(metrics.Disk.WriteBytes)).
		AddField("disk_read_speed", metrics.Disk.ReadSpeed).
		AddField("disk_write_speed", metrics.Disk.WriteSpeed).
		AddField("net_bytes_sent", float64(metrics.Network.BytesSent)).
		AddField("net_bytes_recv", float64(metrics.Network.BytesRecv)).
		AddField("net_upload_speed", metrics.Network.UploadSpeed).
		AddField("net_download_speed", metrics.Network.DownloadSpeed).
		SetTime(metrics.Timestamp)

	s.writeAPI.WritePoint(p)
	s.writeAPI.Flush()
	return nil
}

func (s *InfluxDBStorage) QueryRange(start, end time.Time) ([]*collector.SystemMetrics, error) {
	query := fmt.Sprintf(`
		from(bucket: "%s")
		|> range(start: %d, stop: %d)
		|> filter(fn: (r) => r._measurement == "system_metrics")
		|> pivot(rowKey:["_time"], columnKey: ["_field"], valueColumn: "_value")
		|> keep(columns: ["_time", "cpu_usage", "memory_used_percent", "memory_used", "memory_total", "disk_used_percent", "disk_used", "disk_total", "disk_read_bytes", "disk_write_bytes", "disk_read_speed", "disk_write_speed", "net_bytes_sent", "net_bytes_recv", "net_upload_speed", "net_download_speed"])
		|> sort(columns: ["_time"])
	`, s.bucket, start.Unix(), end.Unix())

	result, err := s.queryAPI.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	var metricsList []*collector.SystemMetrics

	for result.Next() {
		record := result.Record()
		m := &collector.SystemMetrics{
			Timestamp: record.Time(),
		}

		if v, ok := record.ValueByKey("cpu_usage").(float64); ok {
			m.CPU.UsagePercent = v
		}
		if v, ok := record.ValueByKey("memory_used_percent").(float64); ok {
			m.Memory.UsedPercent = v
		}
		if v, ok := record.ValueByKey("memory_used").(float64); ok {
			m.Memory.Used = uint64(v)
		}
		if v, ok := record.ValueByKey("memory_total").(float64); ok {
			m.Memory.Total = uint64(v)
		}
		if v, ok := record.ValueByKey("disk_used_percent").(float64); ok {
			m.Disk.UsedPercent = v
		}
		if v, ok := record.ValueByKey("disk_used").(float64); ok {
			m.Disk.Used = uint64(v)
		}
		if v, ok := record.ValueByKey("disk_total").(float64); ok {
			m.Disk.Total = uint64(v)
		}
		if v, ok := record.ValueByKey("disk_read_bytes").(float64); ok {
			m.Disk.ReadBytes = uint64(v)
		}
		if v, ok := record.ValueByKey("disk_write_bytes").(float64); ok {
			m.Disk.WriteBytes = uint64(v)
		}
		if v, ok := record.ValueByKey("disk_read_speed").(float64); ok {
			m.Disk.ReadSpeed = v
		}
		if v, ok := record.ValueByKey("disk_write_speed").(float64); ok {
			m.Disk.WriteSpeed = v
		}
		if v, ok := record.ValueByKey("net_bytes_sent").(float64); ok {
			m.Network.BytesSent = uint64(v)
		}
		if v, ok := record.ValueByKey("net_bytes_recv").(float64); ok {
			m.Network.BytesRecv = uint64(v)
		}
		if v, ok := record.ValueByKey("net_upload_speed").(float64); ok {
			m.Network.UploadSpeed = v
		}
		if v, ok := record.ValueByKey("net_download_speed").(float64); ok {
			m.Network.DownloadSpeed = v
		}

		metricsList = append(metricsList, m)
	}

	if result.Err() != nil {
		return nil, result.Err()
	}

	return metricsList, nil
}

func (s *InfluxDBStorage) GetLatest() (*collector.SystemMetrics, error) {
	query := fmt.Sprintf(`
		from(bucket: "%s")
		|> range(start: -1h)
		|> filter(fn: (r) => r._measurement == "system_metrics")
		|> pivot(rowKey:["_time"], columnKey: ["_field"], valueColumn: "_value")
		|> sort(columns: ["_time"], desc: true)
		|> limit(n: 1)
	`, s.bucket)

	result, err := s.queryAPI.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	if result.Next() {
		record := result.Record()
		m := &collector.SystemMetrics{
			Timestamp: record.Time(),
		}

		if v, ok := record.ValueByKey("cpu_usage").(float64); ok {
			m.CPU.UsagePercent = v
		}
		if v, ok := record.ValueByKey("memory_used_percent").(float64); ok {
			m.Memory.UsedPercent = v
		}
		if v, ok := record.ValueByKey("memory_used").(float64); ok {
			m.Memory.Used = uint64(v)
		}
		if v, ok := record.ValueByKey("memory_total").(float64); ok {
			m.Memory.Total = uint64(v)
		}
		if v, ok := record.ValueByKey("disk_used_percent").(float64); ok {
			m.Disk.UsedPercent = v
		}
		if v, ok := record.ValueByKey("disk_used").(float64); ok {
			m.Disk.Used = uint64(v)
		}
		if v, ok := record.ValueByKey("disk_total").(float64); ok {
			m.Disk.Total = uint64(v)
		}
		if v, ok := record.ValueByKey("disk_read_speed").(float64); ok {
			m.Disk.ReadSpeed = v
		}
		if v, ok := record.ValueByKey("disk_write_speed").(float64); ok {
			m.Disk.WriteSpeed = v
		}
		if v, ok := record.ValueByKey("net_upload_speed").(float64); ok {
			m.Network.UploadSpeed = v
		}
		if v, ok := record.ValueByKey("net_download_speed").(float64); ok {
			m.Network.DownloadSpeed = v
		}

		return m, nil
	}

	return nil, result.Err()
}

func (s *InfluxDBStorage) Close() {
	s.client.Close()
}

func (s *InfluxDBStorage) CompareTwoPoints(time1, time2 time.Time) (map[string]interface{}, error) {
	metrics, err := s.QueryRange(time1.Add(-1*time.Minute), time2.Add(1*time.Minute))
	if err != nil {
		return nil, err
	}

	if len(metrics) < 2 {
		return nil, fmt.Errorf("not enough data points")
	}

	var first, last *collector.SystemMetrics
	minDiff1 := time.Hour * 24
	minDiff2 := time.Hour * 24

	for _, m := range metrics {
		diff1 := m.Timestamp.Sub(time1).Abs()
		if diff1 < minDiff1 {
			minDiff1 = diff1
			first = m
		}
		diff2 := m.Timestamp.Sub(time2).Abs()
		if diff2 < minDiff2 {
			minDiff2 = diff2
			last = m
		}
	}

	if first == nil || last == nil {
		return nil, fmt.Errorf("could not find data points for comparison")
	}

	result := map[string]interface{}{
		"point1": map[string]interface{}{
			"time":           first.Timestamp,
			"cpu_usage":      first.CPU.UsagePercent,
			"memory_percent": first.Memory.UsedPercent,
			"memory_used":    first.Memory.Used,
			"disk_percent":   first.Disk.UsedPercent,
			"disk_used":      first.Disk.Used,
			"disk_read_speed":  first.Disk.ReadSpeed,
			"disk_write_speed": first.Disk.WriteSpeed,
			"net_upload":     first.Network.UploadSpeed,
			"net_download":   first.Network.DownloadSpeed,
		},
		"point2": map[string]interface{}{
			"time":           last.Timestamp,
			"cpu_usage":      last.CPU.UsagePercent,
			"memory_percent": last.Memory.UsedPercent,
			"memory_used":    last.Memory.Used,
			"disk_percent":   last.Disk.UsedPercent,
			"disk_used":      last.Disk.Used,
			"disk_read_speed":  last.Disk.ReadSpeed,
			"disk_write_speed": last.Disk.WriteSpeed,
			"net_upload":     last.Network.UploadSpeed,
			"net_download":   last.Network.DownloadSpeed,
		},
		"diff": map[string]interface{}{
			"cpu_usage_diff":      last.CPU.UsagePercent - first.CPU.UsagePercent,
			"memory_percent_diff": last.Memory.UsedPercent - first.Memory.UsedPercent,
			"memory_used_diff":    int64(last.Memory.Used) - int64(first.Memory.Used),
			"disk_percent_diff":   last.Disk.UsedPercent - first.Disk.UsedPercent,
			"disk_used_diff":      int64(last.Disk.Used) - int64(first.Disk.Used),
			"disk_read_speed_diff":  last.Disk.ReadSpeed - first.Disk.ReadSpeed,
			"disk_write_speed_diff": last.Disk.WriteSpeed - first.Disk.WriteSpeed,
			"net_upload_diff":     last.Network.UploadSpeed - first.Network.UploadSpeed,
			"net_download_diff":   last.Network.DownloadSpeed - first.Network.DownloadSpeed,
		},
	}

	return result, nil
}
