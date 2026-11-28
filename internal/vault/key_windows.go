//go:build windows

// Package vault protects the local data key with the operating system.
package vault

import (
	"crypto/rand"
	"errors"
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
		} else if !os.IsNotExist(e) {
			return nil, e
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
		err = publishKey(path, func(file *os.File) error {
			if _, err := file.Write(data); err != nil {
				return err
			}
			return file.Sync()
		})
		if err == nil {
			return key, nil
		}
		if !errors.Is(err, windows.ERROR_ALREADY_EXISTS) && !errors.Is(err, windows.ERROR_FILE_EXISTS) {
			return nil, err
		}
		// Another first launch published its key; all callers must use that key.
		data, err = os.ReadFile(path)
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

// Publish only a complete file, on the same volume, without replacing a key.
// The callback keeps partial-write failures testable without weakening DPAPI.
func publishKey(path string, write func(*os.File) error) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".key-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = write(file)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	from, err := windows.UTF16PtrFromString(file.Name())
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_WRITE_THROUGH)
}
