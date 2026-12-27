package system

import "errors"

type DiskInfo struct{ UsagePercent, TotalGB, UsedGB float64 }

func GetDiskInfo(path string) (*DiskInfo, error) {
	return nil, errors.New("disk statistics require Linux")
}
