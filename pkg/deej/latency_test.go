package deej

import "testing"

func TestLatencyWindow(t *testing.T) {
	var m sessionMap
	for i := 0; i <= 300; i++ {
		if i > 0 {
			m.recordLatency(float64(i))
		}
		n := min(i, 256)
		want := 0
		if n > 0 {
			want = i - n + 1 + (n-1)*95/100
		}
		if got := m.Status().P95ApplyMS; got != float64(want) {
			t.Fatalf("sample %d got %v want %d", i, got, want)
		}
	}
}
