//go:build windows

// Package vault protects the local data key with the operating system.
package vault

import (
	"crypto/rand"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"unsafe"
)

func LoadKey(dir string) ([]byte, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")(A;OICI;FA;;;SY)")
	if err != nil {
		return nil, err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return nil, err
	}
	if err = windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		return nil, fmt.Errorf("无法限制数据目录权限: %w", err)
	}
	path := filepath.Join(dir, "key.dpapi")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if _, e := os.Stat(filepath.Join(dir, "metadata.db")); e == nil {
			return nil, fmt.Errorf("数据密钥缺失，不能为已有数据库创建新密钥")
		}
		key := make([]byte, 32)
		if _, err = rand.Read(key); err != nil {
			return nil, err
		}
		in := windows.DataBlob{Size: uint32(len(key)), Data: &key[0]}
		var out windows.DataBlob
		if err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
			return nil, err
		}
		defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
		data = append([]byte{}, unsafe.Slice(out.Data, out.Size)...)
		file, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return nil, e
		}
		_, err = file.Write(data)
		if err == nil {
			err = file.Sync()
		}
		e = file.Close()
		if err != nil {
			return nil, err
		}
		if e != nil {
			return nil, e
		}
		return key, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > 16384 {
		return nil, fmt.Errorf("密钥文件损坏")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	if err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, fmt.Errorf("无法解锁本机用户数据密钥: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	key := append([]byte{}, unsafe.Slice(out.Data, out.Size)...)
	if len(key) != 32 {
		return nil, fmt.Errorf("数据密钥长度错误")
	}
	return key, nil
}
