package stats

import (
	"sort"
	"time"

	"hardware-monitor/collector"
)

type MetricStats struct {
	Count    int       `json:"count"`
	Min      float64   `json:"min"`
	Max      float64   `json:"max"`
	Avg      float64   `json:"avg"`
	Median   float64   `json:"median"`
	P95      float64   `json:"p95"`
	P99      float64   `json:"p99"`
	StdDev   float64   `json:"std_dev"`
	Sum      float64   `json:"sum"`
	First    float64   `json:"first"`
	Last     float64   `json:"last"`
	Delta    float64   `json:"delta"`
}

type TimePoint struct {
	Time  time.Time `json:"time"`
	Value float64   `json:"value"`
}

type TimeRangeStats struct {
	Start             time.Time            `json:"start"`
	End               time.Time            `json:"end"`
	DurationSeconds   float64              `json:"duration_seconds"`
	SampleCount       int                  `json:"sample_count"`
	CPU               MetricStats          `json:"cpu"`
	Memory            MetricStats          `json:"memory"`
	DiskReadSpeed     MetricStats          `json:"disk_read_speed"`
	DiskWriteSpeed    MetricStats          `json:"disk_write_speed"`
	NetUpload         MetricStats          `json:"net_upload"`
	NetDownload       MetricStats          `json:"net_download"`
	TopCPUPeaks       []TimePoint          `json:"top_cpu_peaks"`
	TopMemoryPeaks    []TimePoint          `json:"top_memory_peaks"`
	AnomalyCount      map[string]int       `json:"anomaly_count"`
}

func percentile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	idx := float64(n-1) * p
	lo := int(idx)
	hi := lo + 1
	if hi >= n {
		return sorted[n-1]
	}
	frac := idx - float64(lo)
	return sorted[lo] + (sorted[hi]-sorted[lo])*frac
}

func computeStats(values []float64) MetricStats {
	s := MetricStats{Count: len(values)}
	if len(values) == 0 {
		return s
	}

	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)

	s.Min = sorted[0]
	s.Max = sorted[len(sorted)-1]
	s.First = values[0]
	s.Last = values[len(values)-1]
	s.Delta = s.Last - s.First

	var sum float64
	for _, v := range values {
		sum += v
	}
	s.Sum = sum
	s.Avg = sum / float64(len(values))
	s.Median = percentile(sorted, 0.5)
	s.P95 = percentile(sorted, 0.95)
	s.P99 = percentile(sorted, 0.99)

	var variance float64
	for _, v := range values {
		d := v - s.Avg
		variance += d * d
	}
	s.StdDev = 0
	if len(values) > 1 {
		s.StdDev = sqrt(variance / float64(len(values)))
	}

	return s
}

func sqrt(x float64) float64 {
	z := x
	for i := 0; i < 100; i++ {
		if z == 0 {
			break
		}
		next := (z + x/z) / 2
		if next == z {
			break
		}
		z = next
	}
	return z
}

func ComputeRangeStats(start, end time.Time, metrics []*collector.SystemMetrics) *TimeRangeStats {
	stats := &TimeRangeStats{
		Start:           start,
		End:             end,
		DurationSeconds: end.Sub(start).Seconds(),
		SampleCount:     len(metrics),
		AnomalyCount:    make(map[string]int),
	}

	var cpuVals, memVals, diskReadVals, diskWriteVals, upVals, downVals []float64
	var cpuPeaks, memPeaks []TimePoint

	for _, m := range metrics {
		if m.CPU.UsagePercent > 0 {
			cpuVals = append(cpuVals, m.CPU.UsagePercent)
			cpuPeaks = append(cpuPeaks, TimePoint{Time: m.Timestamp, Value: m.CPU.UsagePercent})
		}
		if m.Memory.UsedPercent > 0 {
			memVals = append(memVals, m.Memory.UsedPercent)
			memPeaks = append(memPeaks, TimePoint{Time: m.Timestamp, Value: m.Memory.UsedPercent})
		}
		if m.Disk.ReadSpeed >= 0 {
			diskReadVals = append(diskReadVals, m.Disk.ReadSpeed)
		}
		if m.Disk.WriteSpeed >= 0 {
			diskWriteVals = append(diskWriteVals, m.Disk.WriteSpeed)
		}
		if m.Network.UploadSpeed >= 0 {
			upVals = append(upVals, m.Network.UploadSpeed)
		}
		if m.Network.DownloadSpeed >= 0 {
			downVals = append(downVals, m.Network.DownloadSpeed)
		}
	}

	stats.CPU = computeStats(cpuVals)
	stats.Memory = computeStats(memVals)
	stats.DiskReadSpeed = computeStats(diskReadVals)
	stats.DiskWriteSpeed = computeStats(diskWriteVals)
	stats.NetUpload = computeStats(upVals)
	stats.NetDownload = computeStats(downVals)

	sort.Slice(cpuPeaks, func(i, j int) bool {
		return cpuPeaks[i].Value > cpuPeaks[j].Value
	})
	if len(cpuPeaks) > 5 {
		cpuPeaks = cpuPeaks[:5]
	}
	stats.TopCPUPeaks = cpuPeaks

	sort.Slice(memPeaks, func(i, j int) bool {
		return memPeaks[i].Value > memPeaks[j].Value
	})
	if len(memPeaks) > 5 {
		memPeaks = memPeaks[:5]
	}
	stats.TopMemoryPeaks = memPeaks

	return stats
}
