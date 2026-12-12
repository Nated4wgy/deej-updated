package deej

type panelBridge struct{}

func (*panelBridge) close()            {}
func (*panelBridge) reset(*sessionMap) {}
func (*panelBridge) poll(*sessionMap)  {}

type panelStream struct{ connected bool }

func (*panelStream) close()        {}
func (*panelStream) publish(*Deej) {}
