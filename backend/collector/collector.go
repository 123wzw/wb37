package collector

import (
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

type SystemMetrics struct {
	Timestamp   time.Time    `json:"timestamp"`
	CPU         CPUMetrics   `json:"cpu"`
	Memory      MemoryMetrics `json:"memory"`
	Disk        DiskMetrics   `json:"disk"`
	Network     NetworkMetrics `json:"network"`
	System      SystemInfo   `json:"system"`
}

type CPUMetrics struct {
	UsagePercent float64 `json:"usage_percent"`
	Cores        int     `json:"cores"`
	ModelName    string  `json:"model_name"`
}

type MemoryMetrics struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"used_percent"`
}

type DiskMetrics struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"used_percent"`
	ReadBytes   uint64  `json:"read_bytes"`
	WriteBytes  uint64  `json:"write_bytes"`
	ReadSpeed   float64 `json:"read_speed_mb_s"`
	WriteSpeed  float64 `json:"write_speed_mb_s"`
}

type NetworkMetrics struct {
	BytesSent       uint64  `json:"bytes_sent"`
	BytesRecv       uint64  `json:"bytes_recv"`
	UploadSpeed     float64 `json:"upload_speed_mb_s"`
	DownloadSpeed   float64 `json:"download_speed_mb_s"`
	Interfaces      []string `json:"interfaces"`
}

type SystemInfo struct {
	OS           string `json:"os"`
	Platform     string `json:"platform"`
	Hostname     string `json:"hostname"`
	Uptime       uint64 `json:"uptime_seconds"`
}

var lastNetStats net.IOCountersStat
var lastDiskStats disk.IOCountersStat
var lastCollectTime time.Time

func Collect() (*SystemMetrics, error) {
	metrics := &SystemMetrics{
		Timestamp: time.Now(),
	}

	cpuPercent, err := cpu.Percent(time.Second, false)
	if err == nil && len(cpuPercent) > 0 {
		metrics.CPU.UsagePercent = cpuPercent[0]
	}

	cpuInfo, err := cpu.Info()
	if err == nil && len(cpuInfo) > 0 {
		metrics.CPU.Cores = int(cpuInfo[0].Cores)
		metrics.CPU.ModelName = cpuInfo[0].ModelName
	} else {
		metrics.CPU.Cores = runtime.NumCPU()
	}

	memInfo, err := mem.VirtualMemory()
	if err == nil {
		metrics.Memory.Total = memInfo.Total
		metrics.Memory.Used = memInfo.Used
		metrics.Memory.Free = memInfo.Free
		metrics.Memory.UsedPercent = memInfo.UsedPercent
	}

	diskInfo, err := disk.Usage("/")
	if err == nil {
		metrics.Disk.Total = diskInfo.Total
		metrics.Disk.Used = diskInfo.Used
		metrics.Disk.Free = diskInfo.Free
		metrics.Disk.UsedPercent = diskInfo.UsedPercent
	}

	ioStats, err := disk.IOCounters()
	if err == nil && len(ioStats) > 0 {
		var first disk.IOCountersStat
		for _, v := range ioStats {
			first = v
			break
		}
		metrics.Disk.ReadBytes = first.ReadBytes
		metrics.Disk.WriteBytes = first.WriteBytes

		if !lastCollectTime.IsZero() && lastCollectTime.Before(time.Now()) {
			elapsed := time.Since(lastCollectTime).Seconds()
			if elapsed > 0 {
				readDelta := float64(first.ReadBytes - lastDiskStats.ReadBytes)
				writeDelta := float64(first.WriteBytes - lastDiskStats.WriteBytes)
				metrics.Disk.ReadSpeed = readDelta / (1024 * 1024) / elapsed
				metrics.Disk.WriteSpeed = writeDelta / (1024 * 1024) / elapsed
			}
		}
		lastDiskStats = first
	}

	netStats, err := net.IOCounters(false)
	if err == nil && len(netStats) > 0 {
		metrics.Network.BytesSent = netStats[0].BytesSent
		metrics.Network.BytesRecv = netStats[0].BytesRecv

		if !lastCollectTime.IsZero() && lastCollectTime.Before(time.Now()) {
			elapsed := time.Since(lastCollectTime).Seconds()
			if elapsed > 0 {
				sentDelta := float64(netStats[0].BytesSent - lastNetStats.BytesSent)
				recvDelta := float64(netStats[0].BytesRecv - lastNetStats.BytesRecv)
				metrics.Network.UploadSpeed = sentDelta / (1024 * 1024) / elapsed
				metrics.Network.DownloadSpeed = recvDelta / (1024 * 1024) / elapsed
			}
		}
		lastNetStats = netStats[0]
	}

	interfaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range interfaces {
			metrics.Network.Interfaces = append(metrics.Network.Interfaces, iface.Name)
		}
	}

	hostInfo, err := host.Info()
	if err == nil {
		metrics.System.OS = hostInfo.OS
		metrics.System.Platform = hostInfo.Platform
		metrics.System.Hostname = hostInfo.Hostname
		metrics.System.Uptime = hostInfo.Uptime
	}

	lastCollectTime = time.Now()

	return metrics, nil
}
