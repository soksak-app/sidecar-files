//go:build windows

package windows

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

// SetExecutable gives the open file the access of the mode 0755. Windows keeps no file modes: the access of a file is its access
// list, and Windows starts a file as a program by the extension of its name. Core maps a mode to a protected access list with an
// entry of the owner of the file for the owner bits and an entry of Everyone for the bits of the others (core docs/spec/hosts.md,
// the file mode of the Windows host), so 0755 is the owner with all access and Everyone with read and execute access. The access
// list is written through the path of the file, because the file is open without the right to change its access list.
func (implementation) SetExecutable(file *os.File) error {
	path := file.Name()
	current, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("read the owner: %w", err)
	}
	owner, _, err := current.Owner()
	if err != nil {
		return fmt.Errorf("read the owner: %w", err)
	}
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + owner.String() + ")(A;;FRFX;;;WD)")
	if err != nil {
		return fmt.Errorf("the access list of the mode 0755: %w", err)
	}
	list, _, err := descriptor.DACL()
	if err != nil {
		return fmt.Errorf("the access list of the mode 0755: %w", err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, list, nil); err != nil {
		return fmt.Errorf("write the access list of the mode 0755: %w", err)
	}
	return nil
}
