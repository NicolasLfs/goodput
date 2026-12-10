package metrics

import "time"

type Throughput struct {
	Bytes       uint64
	Duration    time.Duration
	Mbps        float64
	MBPerSec    float64
	TotalConsMB float64
}

func CalculateThroughput(bytes uint64, d time.Duration) Throughput {
	totalMB := float64(bytes) / 1_000_000.0

	if d <= 0 || bytes == 0 {
		return Throughput{
			Bytes:       bytes,
			Duration:    d,
			TotalConsMB: totalMB,
		}
	}

	seconds := d.Seconds()
	mbps := (float64(bytes) * 8.0) / seconds / 1_000_000.0
	mbPerSec := mbps / 8.0

	return Throughput{
		Bytes:       bytes,
		Duration:    d,
		Mbps:        mbps,
		MBPerSec:    mbPerSec,
		TotalConsMB: totalMB,
	}

}
