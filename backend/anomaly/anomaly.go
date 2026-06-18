package anomaly

import (
	"math"
	"sort"
	"time"

	"hardware-monitor/collector"
)

type MetricBaseline struct {
	Median    float64 `json:"median"`
	StdDev    float64 `json:"std_dev"`
	Upper     float64 `json:"upper"`
	Lower     float64 `json:"lower"`
	Min       float64 `json:"min"`
	Max       float64 `json:"max"`
	SampleCnt int     `json:"sample_count"`
}

type Baselines struct {
	CPU             MetricBaseline `json:"cpu"`
	Memory          MetricBaseline `json:"memory"`
	DiskReadSpeed   MetricBaseline `json:"disk_read_speed"`
	DiskWriteSpeed  MetricBaseline `json:"disk_write_speed"`
	NetUpload       MetricBaseline `json:"net_upload"`
	NetDownload     MetricBaseline `json:"net_download"`
	LastUpdate      time.Time      `json:"last_update"`
	WindowHours     int            `json:"window_hours"`
}

type AnomalyFlags struct {
	CPU            bool    `json:"cpu"`
	Memory         bool    `json:"memory"`
	DiskReadSpeed  bool    `json:"disk_read_speed"`
	DiskWriteSpeed bool    `json:"disk_write_speed"`
	NetUpload      bool    `json:"net_upload"`
	NetDownload    bool    `json:"net_download"`
	CPUDeviation   float64 `json:"cpu_deviation"`
	MemoryDeviation float64 `json:"memory_deviation"`
	HasAny         bool    `json:"has_any"`
}

type RealtimeWithAnomaly struct {
	Metrics   *collector.SystemMetrics `json:"metrics"`
	Baselines *Baselines               `json:"baselines"`
	Anomaly   *AnomalyFlags            `json:"anomaly"`
}

const defaultK = 2.5

func Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)
	n := len(sorted)
	if n%2 == 0 {
		return (sorted[n/2-1] + sorted[n/2]) / 2
	}
	return sorted[n/2]
}

func StdDevMedian(values []float64, median float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		diff := v - median
		sum += diff * diff
	}
	return math.Sqrt(sum / float64(len(values)))
}

func computeBaseline(values []float64, k float64) MetricBaseline {
	if len(values) == 0 {
		return MetricBaseline{}
	}
	median := Median(values)
	stdDev := StdDevMedian(values, median)
	upper := median + k*stdDev
	lower := median - k*stdDev
	if lower < 0 {
		lower = 0
	}

	min, max := values[0], values[0]
	for _, v := range values {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	return MetricBaseline{
		Median:    median,
		StdDev:    stdDev,
		Upper:     upper,
		Lower:     lower,
		Min:       min,
		Max:       max,
		SampleCnt: len(values),
	}
}

func ComputeBaselines(metricsList []*collector.SystemMetrics) *Baselines {
	if len(metricsList) == 0 {
		return &Baselines{WindowHours: 24}
	}

	var cpuVals, memVals, diskReadVals, diskWriteVals, upVals, downVals []float64

	for _, m := range metricsList {
		if m.CPU.UsagePercent > 0 {
			cpuVals = append(cpuVals, m.CPU.UsagePercent)
		}
		if m.Memory.UsedPercent > 0 {
			memVals = append(memVals, m.Memory.UsedPercent)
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

	return &Baselines{
		CPU:            computeBaseline(cpuVals, defaultK),
		Memory:         computeBaseline(memVals, defaultK),
		DiskReadSpeed:  computeBaseline(diskReadVals, defaultK),
		DiskWriteSpeed: computeBaseline(diskWriteVals, defaultK),
		NetUpload:      computeBaseline(upVals, defaultK),
		NetDownload:    computeBaseline(downVals, defaultK),
		LastUpdate:     time.Now(),
		WindowHours:    24,
	}
}

func isAnomaly(value float64, b MetricBaseline) (bool, float64) {
	if b.SampleCnt < 10 || b.StdDev == 0 {
		return false, 0
	}
	deviation := 0.0
	if b.StdDev > 0 {
		deviation = (value - b.Median) / b.StdDev
	}
	anomaly := value > b.Upper || value < b.Lower
	return anomaly, deviation
}

func DetectAnomaly(metrics *collector.SystemMetrics, baselines *Baselines) *AnomalyFlags {
	if metrics == nil || baselines == nil {
		return &AnomalyFlags{}
	}

	flags := &AnomalyFlags{}
	flags.CPU, flags.CPUDeviation = isAnomaly(metrics.CPU.UsagePercent, baselines.CPU)
	flags.Memory, flags.MemoryDeviation = isAnomaly(metrics.Memory.UsedPercent, baselines.Memory)
	flags.DiskReadSpeed, _ = isAnomaly(metrics.Disk.ReadSpeed, baselines.DiskReadSpeed)
	flags.DiskWriteSpeed, _ = isAnomaly(metrics.Disk.WriteSpeed, baselines.DiskWriteSpeed)
	flags.NetUpload, _ = isAnomaly(metrics.Network.UploadSpeed, baselines.NetUpload)
	flags.NetDownload, _ = isAnomaly(metrics.Network.DownloadSpeed, baselines.NetDownload)

	flags.HasAny = flags.CPU || flags.Memory || flags.DiskReadSpeed ||
		flags.DiskWriteSpeed || flags.NetUpload || flags.NetDownload

	return flags
}
