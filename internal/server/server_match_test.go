package server

import (
	"testing"

	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/scanner"
)

func TestMatchDiscoveredListenerSamePortMultiBind(t *testing.T) {
	candidates := []scanner.DiscoveredPort{
		{
			Port:        3456,
			BindAddr:    "127.0.0.1",
			PID:         14200,
			ProcessName: "node.exe",
			CommandLine: `node.exe /workspace/shop-api/server.js --port 3456`,
			CWD:         `/workspace/shop-api`,
			AutoGroup:   "shop-api",
			Fingerprint: scanner.Fingerprint{Project: "shop-api", SuggestedName: "shop-api"},
		},
		{
			Port:        3456,
			BindAddr:    "192.168.1.2",
			PID:         29576,
			ProcessName: "node.exe",
			CommandLine: `node.exe C:\node\node_modules\@deepseek-ai\dsh\lib\bin.js --host 192.168.1.2 --port 3456`,
			AutoGroup:   "Deepseek dsh",
			Fingerprint: scanner.Fingerprint{Project: "Deepseek dsh", SuggestedName: "Deepseek dsh"},
		},
	}

	dshRec := model.PersistedRecord{
		Mode:    model.ModeDiscovered,
		Name:    "Deepseek dsh",
		Project: "Deepseek dsh",
		Port:    3456,
		Command: `node.exe C:\node\node_modules\@deepseek-ai\dsh\lib\bin.js --host 127.0.0.1 --port 3456`,
	}

	for iter := 0; iter < 50; iter++ {
		consumed := map[string]bool{}
		got, ok := matchDiscoveredListener(dshRec, 0, candidates, consumed)
		if !ok {
			t.Fatalf("expected match on iter %d", iter)
		}
		if got.PID != 29576 || got.BindAddr != "192.168.1.2" {
			t.Fatalf("iter %d: matched wrong listener PID=%d BindAddr=%s, want PID=29576 BindAddr=192.168.1.2", iter, got.PID, got.BindAddr)
		}
		if consumed["3456:14200"] {
			t.Fatalf("iter %d: should NOT consume unrelated shop-api listener on 127.0.0.1:3456", iter)
		}
		if !consumed["3456:29576"] {
			t.Fatalf("iter %d: expected 3456:29576 to be marked consumed", iter)
		}
	}
}
