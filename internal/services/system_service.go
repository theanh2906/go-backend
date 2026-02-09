package services

import (
	"fmt"
	"net"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

type SystemService struct {
	startTime time.Time
}

type SystemInfo struct {
	OS            string  `json:"os"`
	Platform      string  `json:"platform"`
	Hostname      string  `json:"hostname"`
	CPUCores      int     `json:"cpuCores"`
	CPUUsage      float64 `json:"cpuUsage"`
	TotalMemory   uint64  `json:"totalMemory"`
	UsedMemory    uint64  `json:"usedMemory"`
	FreeMemory    uint64  `json:"freeMemory"`
	MemoryUsage   float64 `json:"memoryUsage"`
	TotalDisk     uint64  `json:"totalDisk"`
	UsedDisk      uint64  `json:"usedDisk"`
	FreeDisk      uint64  `json:"freeDisk"`
	DiskUsage     float64 `json:"diskUsage"`
	PublicIP      string  `json:"publicIp"`
	Uptime        uint64  `json:"uptime"`
	ProcessUptime float64 `json:"processUptime"`
}

func NewSystemService() *SystemService {
	return &SystemService{
		startTime: time.Now(),
	}
}

// GetSystemInfo retrieves comprehensive system information
func (s *SystemService) GetSystemInfo() (*SystemInfo, error) {
	info := &SystemInfo{
		OS:            runtime.GOOS,
		Platform:      runtime.GOARCH,
		CPUCores:      runtime.NumCPU(),
		ProcessUptime: time.Since(s.startTime).Seconds(),
	}

	// Get hostname
	hostname, err := host.Info()
	if err == nil {
		info.Hostname = hostname.Hostname
		info.Uptime = hostname.Uptime
	}

	// Get CPU usage
	cpuPercent, err := cpu.Percent(time.Second, false)
	if err == nil && len(cpuPercent) > 0 {
		info.CPUUsage = cpuPercent[0]
	}

	// Get memory info
	memInfo, err := mem.VirtualMemory()
	if err == nil {
		info.TotalMemory = memInfo.Total
		info.UsedMemory = memInfo.Used
		info.FreeMemory = memInfo.Free
		info.MemoryUsage = memInfo.UsedPercent
	}

	// Get disk info
	diskInfo, err := disk.Usage("/")
	if err == nil {
		info.TotalDisk = diskInfo.Total
		info.UsedDisk = diskInfo.Used
		info.FreeDisk = diskInfo.Free
		info.DiskUsage = diskInfo.UsedPercent
	}

	// Get public IP
	publicIP, err := s.GetPublicIP()
	if err == nil {
		info.PublicIP = publicIP
	}

	return info, nil
}

// GetPublicIP retrieves the public IP address
func (s *SystemService) GetPublicIP() (string, error) {
	// Try to get public IP from external service
	// This is a simplified version - you might want to use a dedicated service
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

// GetCPUUsage returns current CPU usage
func (s *SystemService) GetCPUUsage() (float64, error) {
	percent, err := cpu.Percent(time.Second, false)
	if err != nil {
		return 0, err
	}
	if len(percent) > 0 {
		return percent[0], nil
	}
	return 0, fmt.Errorf("no CPU data available")
}

// GetMemoryInfo returns memory information
func (s *SystemService) GetMemoryInfo() (*mem.VirtualMemoryStat, error) {
	return mem.VirtualMemory()
}

// GetDiskInfo returns disk information
func (s *SystemService) GetDiskInfo(path string) (*disk.UsageStat, error) {
	return disk.Usage(path)
}

// Close closes system service connections
func (s *SystemService) Close() error {
	// No persistent connections to close
	return nil
}
