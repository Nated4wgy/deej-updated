package deej

import (
	"os"
	"runtime"
	"testing"

	"go.uber.org/zap"
)

type panelTestSession struct {
	fakeSession
	muted bool
	peak  float32
}

func (s *panelTestSession) ReadMute() (bool, error)      { return s.muted, nil }
func (s *panelTestSession) SetMute(v bool) error         { s.muted = v; return nil }
func (s *panelTestSession) ReadPeak() (float32, error)   { return s.peak, nil }
func (s *panelTestSession) ReadVolume() (float32, error) { return s.value, nil }

func TestPanelGroupAndRevision(t *testing.T) {
	a, b := &panelTestSession{peak: .6}, &panelTestSession{peak: .9, muted: true}
	m := &sessionMap{config: Settings{SliderMapping: map[int][]string{0: {"master"}}}, m: map[string][]Session{"master": {a, b}}}
	p := &m.panel
	p.reset(m)
	defer p.close()
	token := p.state.Token
	send := func(id int) {
		t.Helper()
		if err := SignalPanel(token, id); err != nil {
			t.Fatal(err)
		}
		p.poll(m)
	}
	send(5)
	if c := m.Status().Panel.Channels[0]; !c.Active || c.Muted || c.Peak != .6 || c.Hold != .6 {
		t.Fatal(c)
	}
	a.peak = 0
	send(5)
	if c := m.Status().Panel.Channels[0]; c.Peak != 0 || c.Hold <= 0 || c.Hold >= .6 {
		t.Fatal(c)
	}
	send(0)
	if !a.muted || !b.muted || !m.Status().Panel.Channels[0].Muted {
		t.Fatal("group mute")
	}
	send(0)
	if a.muted || b.muted {
		t.Fatal("group unmute")
	}
	send(1)
	if m.Status().Panel.Error == "" {
		t.Fatal("empty channel should report an error")
	}
	p.reset(m)
	if SignalPanel(token, 0) == nil || SignalPanel(p.state.Token, -1) == nil || SignalPanel(p.state.Token, 6) == nil {
		t.Fatal("stale or out of range request accepted")
	}
}

// Optional read-only integration check for machines with real audio endpoints.
func TestPanelAudioProbe(t *testing.T) {
	if os.Getenv("DEEJ_TEST_AUDIO") != "1" {
		t.Skip("no audio probe requested")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := initializeAudioThread(); err != nil {
		t.Fatal(err)
	}
	defer uninitializeAudioThread()
	f, err := newSessionFinder(zap.NewNop().Sugar())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Release()
	sessions, err := f.GetAllSessions()
	if err != nil {
		t.Fatal(err)
	}
	var masters, apps int
	for _, s := range sessions {
		if meter, ok := s.(interface{ ReadPeak() (float32, error) }); ok {
			if _, err := meter.ReadPeak(); err == nil {
				if _, ok := s.(*wcaSession); ok {
					apps++
				} else {
					masters++
				}
			}
		}
		s.Release()
	}
	t.Logf("Read peaks from %d endpoints and %d app sessions", masters, apps)
	if masters+apps == 0 {
		t.Error("no meters available")
	}
}

func TestPanelStream(t *testing.T) {
	d := &Deej{sessions: &sessionMap{}, serial: &SerialIO{status: SerialStatus{Connected: true, Positions: []float32{.2}}}}
	d.sessions.panel.reset(d.sessions)
	defer d.sessions.panel.close()
	var server panelStream
	defer server.close()
	var reader PanelReader
	defer reader.Close()
	token := d.sessions.status.Panel.Token
	server.publish(d)
	for i := 0; i < 2; i++ {
		reader.Latest(token)
		server.publish(d)
		server.publish(d)
		if data := reader.Latest(token); len(data) == 0 {
			t.Fatalf("stream failed on cycle %d: server=%+v reader=%+v", i, server, reader)
		}
		reader.Close()
		server.publish(d)
	}
}
