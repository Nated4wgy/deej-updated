//go:build !windows

package deej

import "errors"

func runSystemButtonAction(_ ButtonAction) error {
	return errors.New("system button actions require Windows")
}
