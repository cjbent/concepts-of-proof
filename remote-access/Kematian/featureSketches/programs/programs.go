
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

const (
	hkeyCurrentUser    = uintptr(0x80000001)
	hkeyLocalMachine   = uintptr(0x80000002)
	keyRead            = uintptr(0x20019)
	keyWow64_64         = uintptr(0x0100)
	keyWow64_32         = uintptr(0x0200)
	errorNoMoreItems    = uintptr(259)
	errorMoreData       = uintptr(234)
	maxRegistryBuffer   = 32768
)

var (
	advapi32              = syscall.NewLazyDLL("advapi32.dll")
	kernel32              = syscall.NewLazyDLL("kernel32.dll")
	procRegOpenKeyExW     = advapi32.NewProc("RegOpenKeyExW")
	procRegEnumKeyExW     = advapi32.NewProc("RegEnumKeyExW")
	procRegQueryValueExW  = advapi32.NewProc("RegQueryValueExW")
	procRegCloseKey       = advapi32.NewProc("RegCloseKey")
	procExpandStringsW    = kernel32.NewProc("ExpandEnvironmentStringsW")
)

type Program struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Publisher   string `json:"publisher"`
	InstallDate string `json:"installdate"`
}

func openRegistryKey(root uintptr, path string, access uintptr) (syscall.Handle, error) {
	subkey, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	var handle syscall.Handle
	status, _, _ := procRegOpenKeyExW.Call(
		root,
		uintptr(unsafe.Pointer(subkey)),
		0,
		access,
		uintptr(unsafe.Pointer(&handle)),
	)

	if status != 0 {
		return 0, syscall.Errno(status)
	}
	return handle, nil
}

func closeRegistryKey(handle syscall.Handle) {
	procRegCloseKey.Call(uintptr(handle))
}

func queryRegistryString(handle syscall.Handle, valueName string) string {
	name, err := syscall.UTF16PtrFromString(valueName)
	if err != nil {
		return ""
	}

	var valueType uint32
	var size uint32

	status, _, _ := procRegQueryValueExW.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(name)),
		0,
		uintptr(unsafe.Pointer(&valueType)),
		0,
		uintptr(unsafe.Pointer(&size)),
	)

	if status != 0 || size == 0 || size > maxRegistryBuffer*2 {
		return ""
	}

	// REG_SZ = 1, REG_EXPAND_SZ = 2.
	if valueType != 1 && valueType != 2 {
		return ""
	}

	buffer := make([]uint16, (size+1)/2)
	size = uint32(len(buffer) * 2)

	status, _, _ = procRegQueryValueExW.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(name)),
		0,
		uintptr(unsafe.Pointer(&valueType)),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(unsafe.Pointer(&size)),
	)

	if status != 0 {
		return ""
	}

	value := strings.TrimSpace(syscall.UTF16ToString(buffer))
	if valueType == 2 {
		value = expandEnvironmentStrings(value)
	}
	return value
}

func expandEnvironmentStrings(value string) string {
	input, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return value
	}

	required, _, _ := procExpandStringsW.Call(
		uintptr(unsafe.Pointer(input)), 0, 0,
	)
	if required == 0 || required > maxRegistryBuffer {
		return value
	}

	buffer := make([]uint16, required)
	written, _, _ := procExpandStringsW.Call(
		uintptr(unsafe.Pointer(input)),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(len(buffer)),
	)
	if written == 0 || written > uintptr(len(buffer)) {
		return value
	}

	return strings.TrimSpace(syscall.UTF16ToString(buffer))
}

func scanUninstallKey(root uintptr, path string, access uintptr) []Program {
	var results []Program

	parent, err := openRegistryKey(root, path, access)
	if err != nil {
		fmt.Printf("Cannot open registry path %q: %v\n", path, err)
		return results
	}
	defer closeRegistryKey(parent)

	for index := uint32(0); ; index++ {
		nameBuffer := make([]uint16, 32768)
		nameLength := uint32(len(nameBuffer))

		status, _, _ := procRegEnumKeyExW.Call(
			uintptr(parent),
			uintptr(index),
			uintptr(unsafe.Pointer(&nameBuffer[0])),
			uintptr(unsafe.Pointer(&nameLength)),
			0, 0, 0, 0,
		)

		if status == errorNoMoreItems {
			break
		}
		if status == errorMoreData {
			fmt.Printf("Registry subkey name too long at index %d\n", index)
			continue
		}
		if status != 0 {
			fmt.Printf("Registry enumeration failed at index %d: %v\n",
				index, syscall.Errno(status))
			break
		}

		subkey := syscall.UTF16ToString(nameBuffer[:nameLength])
		entry, err := openRegistryKey(root, path+`\`+subkey, access)
		if err != nil {
			continue
		}

		program := Program{
			Name:        queryRegistryString(entry, "DisplayName"),
			Version:     queryRegistryString(entry, "DisplayVersion"),
			Publisher:   queryRegistryString(entry, "Publisher"),
			InstallDate: queryRegistryString(entry, "InstallDate"),
		}
		closeRegistryKey(entry)

		if program.Name != "" {
			results = append(results, program)
		}
	}

	return results
}

func GetInstalledPrograms() []Program {
	const uninstallKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`

	locations := []struct {
		name   string
		root   uintptr
		access uintptr
	}{
		{"HKLM 64-bit", hkeyLocalMachine, keyRead | keyWow64_64},
		{"HKLM 32-bit", hkeyLocalMachine, keyRead | keyWow64_32},
		{"HKCU 64-bit", hkeyCurrentUser, keyRead | keyWow64_64},
		{"HKCU 32-bit", hkeyCurrentUser, keyRead | keyWow64_32},
	}

	var results []Program
	seen := make(map[string]bool)

	for _, location := range locations {
		fmt.Printf("Scanning %s...\n", location.name)

		entries := scanUninstallKey(
			location.root,
			uninstallKey,
			location.access,
		)
		fmt.Printf("  Found %d registered entries\n", len(entries))

		for _, p := range entries {
			key := strings.ToLower(p.Name + "|" + p.Version + "|" + p.Publisher)
			if seen[key] {
				continue
			}
			seen[key] = true
			results = append(results, p)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return strings.ToLower(results[i].Name) <
			strings.ToLower(results[j].Name)
	})

	return results
}

func main() {
	programs := GetInstalledPrograms()

	output, err := json.MarshalIndent(programs, "", "  ")
	if err != nil {
		fmt.Printf("JSON encoding failed: %v\n", err)
		return
	}

	fmt.Printf("\nTotal unique programs found: %d\n", len(programs))
	fmt.Println(string(output))
}
