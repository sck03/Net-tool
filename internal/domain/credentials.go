package domain

import (
	"fmt"
	"strings"
)

// Empty input means reuse at the connection boundary, never a stored secret.
func ValidateCredentials(c Credentials) error {
	if strings.TrimSpace(c.Username) == "" {
		return fmt.Errorf("保存或更新凭据需要用户名")
	}
	if len(c.Username) > 128 || len(c.Password) > 1024 || len(c.PrivateKey) > 65536 || len(c.Passphrase) > 1024 {
		return fmt.Errorf("凭据过长")
	}
	if (c.Password == "") == (c.PrivateKey == "") || (c.PrivateKey == "" && c.Passphrase != "") {
		return fmt.Errorf("请选择密码或私钥中的一种认证方式")
	}
	return nil
}
