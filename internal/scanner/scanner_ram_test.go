package scanner

import (
	"os"
	"testing"
)

func TestInspectProcessTreeExclusiveStopsAtChildListeners(t *testing.T) {
	// Simulate a multi-site launcher (rootPID=100) that spawns:
	// - non-listening helper conhost (pid=101)
	// - independent listening API child A (pid=200) + its conhost (pid=201)
	// - intermediate non-listening cmd wrapper (pid=102) -> listening API child B (pid=300) + its conhost (pid=301)
	byPID := map[uint32]procEntry{
		100: {PID: 100, PPID: 1, Name: "node.exe"},
		101: {PID: 101, PPID: 100, Name: "conhost.exe"},
		102: {PID: 102, PPID: 100, Name: "cmd.exe"},
		200: {PID: 200, PPID: 100, Name: "node.exe"},
		201: {PID: 201, PPID: 200, Name: "conhost.exe"},
		300: {PID: 300, PPID: 102, Name: "node.exe"},
		301: {PID: 301, PPID: 300, Name: "conhost.exe"},
	}
	children := map[uint32][]uint32{
		100: {101, 102, 200},
		102: {300},
		200: {201},
		300: {301},
	}
	stopPIDs := map[uint32]bool{
		100: true,
		200: true,
		300: true,
	}

	_, launcherNodes := InspectProcessTreeExclusive(100, byPID, children, stopPIDs)
	gotLauncher := make(map[uint32]bool)
	for _, n := range launcherNodes {
		gotLauncher[n.PID] = true
	}
	if !gotLauncher[100] || !gotLauncher[101] || !gotLauncher[102] {
		t.Fatalf("launcher exclusive tree missing root/non-listening helpers: %+v", gotLauncher)
	}
	for _, forbidden := range []uint32{200, 201, 300, 301} {
		if gotLauncher[forbidden] {
			t.Fatalf("launcher exclusive tree must NOT swallow child listener or its subtree (pid=%d): %+v", forbidden, gotLauncher)
		}
	}

	_, apiANodes := InspectProcessTreeExclusive(200, byPID, children, stopPIDs)
	if len(apiANodes) != 2 {
		t.Fatalf("expected apiA exclusive tree to contain [200, 201], got %+v", apiANodes)
	}

	_, apiBNodes := InspectProcessTreeExclusive(300, byPID, children, stopPIDs)
	if len(apiBNodes) != 2 {
		t.Fatalf("expected apiB exclusive tree to contain [300, 301], got %+v", apiBNodes)
	}

	// Verify real self process reads non-zero RAM cleanly when stopPIDs includes self
	selfPID := uint32(os.Getpid())
	selfMap := map[uint32]procEntry{selfPID: {PID: selfPID, Name: "test"}}
	mem, nodes := InspectProcessTreeExclusive(selfPID, selfMap, nil, map[uint32]bool{selfPID: true})
	if len(nodes) != 1 || nodes[0].PID != selfPID || mem <= 0 {
		t.Fatalf("expected positive RAM for self pid %d, got mem=%.1f nodes=%+v", selfPID, mem, nodes)
	}
}
