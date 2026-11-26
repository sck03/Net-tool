package domain

import "errors"

// ErrCommandRejected means the device explicitly rejected a command and returned
// to its prompt. A timeout, broken stream or unknown confirmation is not this error.
var ErrCommandRejected = errors.New("设备拒绝命令，请检查权限、参数或系统版本")

const AutoPlatform = "auto"
