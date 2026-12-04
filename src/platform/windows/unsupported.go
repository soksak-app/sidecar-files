//go:build windows

package windows

import "errors"

func (implementation) SetProcessDisplayName(string) error {
	return errors.New("not implemented on windows")
}
