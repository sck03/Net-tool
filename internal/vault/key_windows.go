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
	"strings"
	"syscall"
	"unsafe"
)

func LoadKey(dir string) ([]byte, error) {
	if err := validateDataDirectory(dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "key.dpapi")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if _, e := os.Stat(filepath.Join(dir, "metadata.db")); e == nil {
			return nil, fmt.Errorf("数据密钥缺失，不能为已有数据库创建新密钥")
		} else if !os.IsNotExist(e) {
			return nil, e
		}
		if err = protectDataDirectory(dir); err != nil {
			return nil, err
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
	if err = protectDataDirectory(dir); err != nil {
		return nil, err
	}
	return key, nil
}

// A data directory is dedicated to this application. Check contents and links
// before changing ACLs, including when a supplied parent is a junction.
func validateDataDirectory(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	for path := abs; ; path = filepath.Dir(path) {
		info, err := os.Lstat(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil {
			attrs := info.Sys().(*syscall.Win32FileAttributeData)
			if !info.IsDir() || attrs.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
				return fmt.Errorf("数据目录及父目录不能是文件或链接，请选择专用目录")
			}
		}
		if filepath.Dir(path) == path {
			break
		}
	}
	entries, err := os.ReadDir(abs)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		allowed := name == "key.dpapi" || name == "metadata.db" || name == "metadata.db-wal" || name == "metadata.db-shm" || name == "metadata.db-journal" || name == "instance.lock" || (strings.HasPrefix(name, ".key-") && strings.HasSuffix(name, ".tmp"))
		info, err := entry.Info()
		if os.IsNotExist(err) {
			continue
		} // concurrent atomic key publication
		if err != nil {
			return err
		}
		// Wails creates its browser cache after the first successful startup.
		// Require an existing key; LoadKey authenticates it before changing ACLs.
		if name == "webview2" && info.IsDir() {
			if _, err := os.Lstat(filepath.Join(abs, "key.dpapi")); err != nil {
				return fmt.Errorf("浏览器缓存所在目录缺少应用密钥，请选择专用数据目录")
			}
			allowed = true
		} else if !info.Mode().IsRegular() {
			allowed = false
		}
		if !allowed || info.Sys().(*syscall.Win32FileAttributeData).FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return fmt.Errorf("数据目录包含非应用文件或链接，请选择空目录或现有 NetWorkbench 数据目录")
		}
	}
	return nil
}

func protectDataDirectory(dir string) error {
	if err := validateDataDirectory(dir); err != nil {
		return err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	ownerSD, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	owner, _, err := ownerSD.Owner()
	if err != nil {
		return err
	}
	if !windows.EqualSid(owner, user.User.Sid) {
		return fmt.Errorf("数据目录不属于当前用户，请选择自己的专用目录")
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")(A;OICI;FA;;;SY)")
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	if err = windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		return fmt.Errorf("无法限制数据目录权限: %w", err)
	}
	return nil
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
