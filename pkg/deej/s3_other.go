//go:build !windows

package deej

import "errors"

func openS3(_ string) (s3Connection, string, error) {
	return nil, "", errors.New("Deej S3 HID support requires Windows")
}
