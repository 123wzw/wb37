package main

import (
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"hardware-monitor/anomaly"
	"hardware-monitor/collector"
	"hardware-monitor/stats"
	"hardware-monitor/storage"
)

var (
	influxDB      *storage.InfluxDBStorage
	latestMetrics *collector.SystemMetrics
	latestBaselines *anomaly.Baselines
	baselineMutex sync.RWMutex
)

func main() {
	influxURL := getEnv("INFLUXDB_URL", "http://localhost:8086")
	influxToken := getEnv("INFLUXDB_TOKEN", "my-token")
	influxOrg := getEnv("INFLUXDB_ORG", "my-org")
	influxBucket := getEnv("INFLUXDB_BUCKET", "hardware-monitor")
	serverPort := getEnv("SERVER_PORT", "8080")
	collectInterval := getEnv("COLLECT_INTERVAL", "5")

	influxDB = storage.NewInfluxDBStorage(influxURL, influxToken, influxOrg, influxBucket)
	defer influxDB.Close()

	go startCollector(parseInterval(collectInterval))
	go startBaselineUpdater(10 * time.Minute)

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.GET("/api/metrics/realtime", getRealtimeMetrics)
	r.GET("/api/metrics/history", getHistoryMetrics)
	r.GET("/api/metrics/compare", compareMetrics)
	r.GET("/api/metrics/baseline", getBaselines)
	r.GET("/api/metrics/stats", getRangeStats)
	r.GET("/api/system/info", getSystemInfo)
	r.GET("/api/health", healthCheck)

	log.Printf("Server starting on port %s...", serverPort)
	log.Printf("InfluxDB: %s", influxURL)
	log.Printf("Collect interval: %ss", collectInterval)
	if err := r.Run(":" + serverPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func startCollector(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		metrics, err := collector.Collect()
		if err != nil {
			log.Printf("Error collecting metrics: %v", err)
			continue
		}
		latestMetrics = metrics

		if influxDB != nil {
			if err := influxDB.Write(metrics); err != nil {
				log.Printf("Error writing to InfluxDB: %v", err)
			}
		}
	}
}

func startBaselineUpdater(interval time.Duration) {
	time.Sleep(5 * time.Second)
	updateBaselines()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		updateBaselines()
	}
}

func updateBaselines() {
	if influxDB == nil {
		return
	}

	end := time.Now()
	start := end.Add(-24 * time.Hour)

	metrics, err := influxDB.QueryRange(start, end)
	if err != nil {
		log.Printf("Error querying for baseline: %v", err)
		return
	}

	if len(metrics) < 10 {
		log.Printf("Not enough data for baseline calculation: %d samples (need >=10)", len(metrics))
		return
	}

	baselines := anomaly.ComputeBaselines(metrics)
	baselineMutex.Lock()
	latestBaselines = baselines
	baselineMutex.Unlock()

	log.Printf("Baselines updated: %d samples, CPU median=%.1f%%, stddev=%.2f",
		baselines.CPU.SampleCnt, baselines.CPU.Median, baselines.CPU.StdDev)
}

func getRealtimeMetrics(c *gin.Context) {
	if latestMetrics == nil {
		metrics, err := collector.Collect()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		latestMetrics = metrics
	}

	baselineMutex.RLock()
	bl := latestBaselines
	baselineMutex.RUnlock()

	var anom *anomaly.AnomalyFlags
	if bl != nil {
		anom = anomaly.DetectAnomaly(latestMetrics, bl)
	}

	c.JSON(http.StatusOK, anomaly.RealtimeWithAnomaly{
		Metrics:   latestMetrics,
		Baselines: bl,
		Anomaly:   anom,
	})
}

func getBaselines(c *gin.Context) {
	baselineMutex.RLock()
	bl := latestBaselines
	baselineMutex.RUnlock()

	if bl == nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "基线计算中，需要至少10个数据点（约50秒）",
			"window_hours": 24,
		})
		return
	}

	c.JSON(http.StatusOK, bl)
}

func getHistoryMetrics(c *gin.Context) {
	startStr := c.Query("start")
	endStr := c.Query("end")

	var start, end time.Time
	var err error

	if startStr == "" {
		start = time.Now().Add(-1 * time.Hour)
	} else {
		start, err = time.Parse(time.RFC3339, startStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start time format, use RFC3339"})
			return
		}
	}

	if endStr == "" {
		end = time.Now()
	} else {
		end, err = time.Parse(time.RFC3339, endStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end time format, use RFC3339"})
			return
		}
	}

	metrics, err := influxDB.QueryRange(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"start": start,
		"end":   end,
		"count": len(metrics),
		"data":  metrics,
	})
}

func compareMetrics(c *gin.Context) {
	time1Str := c.Query("time1")
	time2Str := c.Query("time2")

	if time1Str == "" || time2Str == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Both time1 and time2 parameters are required"})
		return
	}

	time1, err := time.Parse(time.RFC3339, time1Str)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid time1 format, use RFC3339"})
		return
	}

	time2, err := time.Parse(time.RFC3339, time2Str)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid time2 format, use RFC3339"})
		return
	}

	result, err := influxDB.CompareTwoPoints(time1, time2)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func getSystemInfo(c *gin.Context) {
	metrics, err := collector.Collect()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, metrics.System)
}

func getRangeStats(c *gin.Context) {
	startStr := c.Query("start")
	endStr := c.Query("end")

	var start, end time.Time
	var err error

	if startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start and end parameters are required (RFC3339)"})
		return
	}

	start, err = time.Parse(time.RFC3339, startStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start time format, use RFC3339"})
		return
	}
	end, err = time.Parse(time.RFC3339, endStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end time format, use RFC3339"})
		return
	}

	if end.Before(start) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end must be after start"})
		return
	}

	metrics, err := influxDB.QueryRange(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(metrics) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"message": "no data in the selected time range",
			"start":   start,
			"end":     end,
		})
		return
	}

	result := stats.ComputeRangeStats(start, end, metrics)
	c.JSON(http.StatusOK, result)
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time":   time.Now(),
	})
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func parseInterval(s string) time.Duration {
	d, err := time.ParseDuration(s + "s")
	if err != nil {
		return 5 * time.Second
	}
	return d
}
