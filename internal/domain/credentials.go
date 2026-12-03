package domain

import (
	"fmt"
	"strings"
	"unicode"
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

func ValidateBootstrapCredentials(c Credentials, username string) error {
	if err := ValidateCredentials(c); err != nil {
		return err
	}
	if c.Username != username || !NamePattern.MatchString(username) || c.PrivateKey != "" || c.Passphrase != "" {
		return fmt.Errorf("开局用户名与密码凭据不一致")
	}
	if len(c.Password) < 12 || len(c.Password) > 64 || !ValidText(c.Password, 64) || strings.ContainsFunc(c.Password, unicode.IsSpace) {
		return fmt.Errorf("开局密码须为 12–64 字节且不含空白、引号、分号、问号或控制字符")
	}
	return nil
}
