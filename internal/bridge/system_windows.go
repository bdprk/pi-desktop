package bridge

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	errPathRequired = errors.New("path is required")
	errNotDirectory = errors.New("path is not a directory")
	errNotFile      = errors.New("path is not a file")
)

var (
	shell32DLL                = syscall.NewLazyDLL("shell32.dll")
	ole32DLL                  = syscall.NewLazyDLL("ole32.dll")
	user32DLL                 = syscall.NewLazyDLL("user32.dll")
	procShellExecuteW         = shell32DLL.NewProc("ShellExecuteW")
	procSHBrowseForFolderW    = shell32DLL.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDListEx = shell32DLL.NewProc("SHGetPathFromIDListEx")
	procCoInitializeEx        = ole32DLL.NewProc("CoInitializeEx")
	procCoUninitialize        = ole32DLL.NewProc("CoUninitialize")
	procCoTaskMemFree         = ole32DLL.NewProc("CoTaskMemFree")
	procGetForegroundWindow   = user32DLL.NewProc("GetForegroundWindow")
)

const (
	coinitApartmentThreaded = 0x2
	coinitDisableOLE1DDE    = 0x4
	rpcEChangedMode         = 0x80010106

	bifReturnOnlyFSDirs = 0x0001
	bifEditBox          = 0x0010
	bifNewDialogStyle   = 0x0040

	swShowNormal = 1
)

type browseInfoW struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

// OpenFolderInExplorer opens dir in a new Explorer window without a console.
func OpenFolderInExplorer(dir string) error {
	resolved, err := resolveExistingPath(dir, true)
	if err != nil {
		return err
	}
	cmd := exec.Command("explorer.exe", resolved)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open folder in Explorer: %w", err)
	}
	_ = cmd.Process.Release()
	return nil
}

// RevealFileInExplorer opens Explorer with filePath selected.
func RevealFileInExplorer(filePath string) error {
	resolved, err := resolveExistingPath(filePath, false)
	if err != nil {
		return err
	}
	cmd := exec.Command("explorer.exe", "/select,", resolved)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("reveal file in Explorer: %w", err)
	}
	_ = cmd.Process.Release()
	return nil
}

// OpenFileDefault opens filePath with its registered default application.
func OpenFileDefault(filePath string) error {
	resolved, err := resolveExistingPath(filePath, false)
	if err != nil {
		return err
	}
	operation, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return fmt.Errorf("encode shell operation: %w", err)
	}
	target, err := syscall.UTF16PtrFromString(resolved)
	if err != nil {
		return fmt.Errorf("encode file path: %w", err)
	}
	result, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(operation)),
		uintptr(unsafe.Pointer(target)),
		0,
		0,
		swShowNormal,
	)
	runtime.KeepAlive(operation)
	runtime.KeepAlive(target)
	if result <= 32 {
		if errno, ok := callErr.(syscall.Errno); ok && errno != 0 {
			return fmt.Errorf("open file with default application: %w", errno)
		}
		return fmt.Errorf("open file with default application: ShellExecuteW returned %d", result)
	}
	return nil
}

// PickFolderDialog shows the native Windows folder picker. An empty path with a
// nil error means the user cancelled the dialog.
func PickFolderDialog() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded|coinitDisableOLE1DDE)
	if uint32(hr) == rpcEChangedMode {
		return "", errors.New("pick folder: current thread already uses an incompatible COM apartment")
	}
	if hr != 0 && hr != 1 {
		return "", fmt.Errorf("pick folder: CoInitializeEx failed with HRESULT 0x%08X", uint32(hr))
	}
	defer procCoUninitialize.Call()

	title, err := syscall.UTF16PtrFromString("Select Folder")
	if err != nil {
		return "", fmt.Errorf("pick folder: encode title: %w", err)
	}
	displayName := make([]uint16, 260)
	owner, _, _ := procGetForegroundWindow.Call()
	info := browseInfoW{
		hwndOwner:      owner,
		pszDisplayName: &displayName[0],
		lpszTitle:      title,
		ulFlags:        bifReturnOnlyFSDirs | bifEditBox | bifNewDialogStyle,
	}
	pidl, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(title)
	runtime.KeepAlive(displayName)
	runtime.KeepAlive(&info)
	if pidl == 0 {
		return "", nil
	}
	defer procCoTaskMemFree.Call(pidl)

	pathBuffer := make([]uint16, 32768)
	ok, _, callErr := procSHGetPathFromIDListEx.Call(
		pidl,
		uintptr(unsafe.Pointer(&pathBuffer[0])),
		uintptr(len(pathBuffer)),
		0,
	)
	runtime.KeepAlive(pathBuffer)
	if ok == 0 {
		if errno, valid := callErr.(syscall.Errno); valid && errno != 0 {
			return "", fmt.Errorf("pick folder: SHGetPathFromIDListEx: %w", errno)
		}
		return "", errors.New("pick folder: failed to read selected path")
	}
	return syscall.UTF16ToString(pathBuffer), nil
}

func resolveExistingPath(value string, wantDirectory bool) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", errPathRequired
	}
	absolute, err := filepath.Abs(value)
	if err != nil {
		return "", fmt.Errorf("resolve path %q: %w", value, err)
	}
	absolute = filepath.Clean(absolute)
	info, err := os.Stat(absolute)
	if err != nil {
		return "", fmt.Errorf("inspect path %q: %w", absolute, err)
	}
	if wantDirectory && !info.IsDir() {
		return "", fmt.Errorf("%w: %s", errNotDirectory, absolute)
	}
	if !wantDirectory && info.IsDir() {
		return "", fmt.Errorf("%w: %s", errNotFile, absolute)
	}
	return absolute, nil
}

func isNotExist(err error) bool {
	return errors.Is(err, os.ErrNotExist) ||
		errors.Is(err, syscall.Errno(2)) ||
		errors.Is(err, syscall.Errno(3))
}
