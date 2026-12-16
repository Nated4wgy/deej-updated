package deej

import "testing"

func TestDisplayStartupFailureStillDeliversSliders(t *testing.T) {
	for _, flags := range []byte{0, 3, 7, 15, 16} {
		var report [s3ReportSize]byte
		report[0], report[1], report[2], report[10], report[25] = 1, s3Version, 42, 99, flags
		input, err := decodeS3Input(report[:], 42)
		if err != nil || input.positions[0] != 99 || input.displayFailed != (flags == 16) || input.saver.enabled != (flags == 15) {
			t.Fatalf("flags %d: %+v %v", flags, input, err)
		}
	}
}
