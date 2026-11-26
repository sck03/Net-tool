package application

import (
	"fmt"

	"networkworkbench/internal/ports"
)

// Resolve optional contracts before claiming a plan or sending any command.
// Certification is checked separately against the device identity and channel.
type executionDriver struct {
	planner   ports.ChangePlanner
	persister ports.ConfigPersister
	reset     ports.ResetDriver
}

func executionSupport(driver ports.Driver, kind string, save bool) (executionDriver, error) {
	var support executionDriver
	switch kind {
	case "change":
		var ok bool
		support.planner, ok = driver.(ports.ChangePlanner)
		if !ok {
			return support, fmt.Errorf("此系统分支尚未实现配置规划与验证")
		}
	case "reset":
		var ok bool
		support.reset, ok = driver.(ports.ResetDriver)
		if !ok {
			return support, fmt.Errorf("此系统分支尚未实现清空与默认状态验证")
		}
	default:
		return support, fmt.Errorf("未知计划类型")
	}
	if save {
		var ok bool
		support.persister, ok = driver.(ports.ConfigPersister)
		if !ok {
			return support, fmt.Errorf("此系统分支尚未实现保存与读回验证")
		}
	}
	return support, nil
}
