package scanner

import (
	"strings"
	"syscall"
	"unsafe"
	"time"

	"recovery/recovery/types"
)

const (
	hkeyCurrentUser  = uintptr(0x80000001)
	hkeyLocalMachine = uintptr(0x80000002)

	keyRead         = uintptr(0x20019)
	keyWow64_64     = uintptr(0x0100)
	keyWow64_32     = uintptr(0x0200)
	errorNoMoreItems = uintptr(259)
)

var (
	programsAdvapi32 = syscall.NewLazyDLL("advapi32.dll")

	procRegOpenKeyExW = programsAdvapi32.NewProc("RegOpenKeyExW")
	procRegEnumKeyExW = programsAdvapi32.NewProc("RegEnumKeyExW")
	procRegQueryValueExW = programsAdvapi32.NewProc("RegQueryValueExW")
	procRegCloseKey = programsAdvapi32.NewProc("RegCloseKey")
)

func openProgramsRegistryKey(
	root uintptr,
	path string,
	access uintptr,
) (syscall.Handle, error) {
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

func closeProgramsRegistryKey(handle syscall.Handle) {
	procRegCloseKey.Call(uintptr(handle))
}

func queryProgramsRegistryString(
	handle syscall.Handle,
	valueName string,
) string {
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

	if status != 0 || size == 0 {
		return ""
	}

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

	value := syscall.UTF16ToString(buffer)

	if valueType == 2 {
		value = expandProgramsEnvironmentStrings(value)
	}

	return strings.TrimSpace(value)
}

func expandProgramsEnvironmentStrings(value string) string {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("ExpandEnvironmentStringsW")

	input, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return value
	}

	required, _, _ := proc.Call(
		uintptr(unsafe.Pointer(input)),
		0,
		0,
	)

	if required == 0 || required > 32768 {
		return value
	}

	buffer := make([]uint16, required)

	written, _, _ := proc.Call(
		uintptr(unsafe.Pointer(input)),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(len(buffer)),
	)

	if written == 0 || written > uintptr(len(buffer)) {
		return value
	}

	return syscall.UTF16ToString(buffer)
}

func scanProgramsUninstallKey(
	root uintptr,
	registryPath string,
	access uintptr,
) []types.ProgramsResult {
	var results []types.ProgramsResult

	parent, err := openProgramsRegistryKey(root, registryPath, access)
	if err != nil {
		return results
	}
	defer closeProgramsRegistryKey(parent)

	for index := uint32(0); ; index++ {
		nameBuffer := make([]uint16, 256)
		nameLength := uint32(len(nameBuffer))

		status, _, _ := procRegEnumKeyExW.Call(
			uintptr(parent),
			uintptr(index),
			uintptr(unsafe.Pointer(&nameBuffer[0])),
			uintptr(unsafe.Pointer(&nameLength)),
			0,
			0,
			0,
			0,
		)

		if status == errorNoMoreItems {
			break
		}

		if status != 0 {
			break
		}

		subkeyName := syscall.UTF16ToString(
			nameBuffer[:nameLength],
		)
		fullPath := registryPath + `\` + subkeyName

		entry, err := openProgramsRegistryKey(root, fullPath, access)
		if err != nil {
			continue
		}

		name := queryProgramsRegistryString(entry, "DisplayName")
		version := queryProgramsRegistryString(entry, "DisplayVersion")
		publisher := queryProgramsRegistryString(entry, "Publisher")
		installDate := queryProgramsRegistryString(entry, "InstallDate")

		closeProgramsRegistryKey(entry)

		if name == "" {
			continue
		}

		results = append(results, types.ProgramsResult{
			Name:        name,
			Version:     version,
			Publisher:   publisher,
			InstallDate: formatInstallDate(installDate),
		})
	}

	return results
}

func formatInstallDate(value string) string {
	value = strings.TrimSpace(value)
	if len(value) != 8 {
		return value
	}

	if _, err := time.Parse("20060102", value); err != nil {
		return value
	}

	return value[:4] + "/" + value[4:6] + "/" + value[6:]
}


func ScanPrograms() []types.ProgramsResult {
	const uninstallKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`

	var results []types.ProgramsResult
	seen := make(map[string]bool)

	locations := []struct {
		root   uintptr
		access uintptr
	}{
		{hkeyLocalMachine, keyRead | keyWow64_64},
		{hkeyLocalMachine, keyRead | keyWow64_32},
		{hkeyCurrentUser, keyRead | keyWow64_64},
		{hkeyCurrentUser, keyRead | keyWow64_32},
	}

	for _, location := range locations {
		entries := scanProgramsUninstallKey(
			location.root,
			uninstallKey,
			location.access,
		)

		for _, program := range entries {
			identity := strings.ToLower(
				program.Name + "|" +
					program.Version + "|" +
					program.Publisher,
			)

			if seen[identity] {
				continue
			}

			seen[identity] = true
			results = append(results, program)
		}
	}

	return results
}
