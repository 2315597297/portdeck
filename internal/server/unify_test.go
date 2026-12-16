package server

import (
	"testing"

	"github.com/2315597297/portdeck/internal/model"
)

func TestUnifySnapshotAutoGroups(t *testing.T) {
	services := []model.Service{
		// Same custom app cover should unify cleanly into AppProxy.
		{
			ID: "s1", NodeID: "n1", Mode: model.ModeDiscovered, Port: 7890,
			Name: "AppProxyCore", ProcessName: "AppProxyCore.exe",
			AutoGroup: "AppProxyCore", AutoGroupReason: "same_process",
			CoverURL: "/covers/custom-cover.jpg",
		},
		{
			ID: "s2", NodeID: "n1", Mode: model.ModeDiscovered, Port: 59671,
			Name: "AppProxyHelperService", ProcessName: "AppProxyHelperService.exe",
			AutoGroup: "AppProxyHelperService", AutoGroupReason: "same_process",
			CoverURL: "/covers/custom-cover.jpg",
		},
		// Same native icon URL on same host should unify.
		{
			ID: "s3", NodeID: "n1", Mode: model.ModeDiscovered, Port: 11434,
			Name: "Ollama", ProcessName: "ollama.exe",
			AutoGroup: "Ollama", AutoGroupReason: "same_app",
			IconURL: "/icons/014b82ea13855f84.png",
		},
		{
			ID: "s4", NodeID: "n1", Mode: model.ModeDiscovered, Port: 52192,
			Name: "Ollama Helper", ProcessName: "ollama-bg.exe",
			AutoGroup: "ollama-bg", AutoGroupReason: "same_process",
			IconURL: "/icons/014b82ea13855f84.png",
		},
		// Distinct user-assigned groups must not be overridden.
		{
			ID: "s5", NodeID: "n1", Mode: model.ModeDiscovered, Port: 3101,
			Name: "ProjA", Group: "01 ProjA", Project: "proj-a",
			CoverURL: "/covers/shared-wall.jpg",
		},
		{
			ID: "s6", NodeID: "n1", Mode: model.ModeDiscovered, Port: 3102,
			Name: "ProjB", Group: "02 ProjB", Project: "proj-b",
			CoverURL: "/covers/shared-wall.jpg",
		},
		// Distinct dev projects without explicit Group must not merge on a shared cover.
		{
			ID: "s7", NodeID: "n1", Mode: model.ModeDiscovered, Port: 4001,
			Name: "dev-a", ProcessName: "node.exe", Project: "dev-a", AutoGroup: "dev-a",
			CoverURL: "/covers/shared-dev.jpg",
		},
		{
			ID: "s8", NodeID: "n1", Mode: model.ModeDiscovered, Port: 4002,
			Name: "dev-b", ProcessName: "node.exe", Project: "dev-b", AutoGroup: "dev-b",
			CoverURL: "/covers/shared-dev.jpg",
		},
		// Services on different cluster nodes must not merge.
		{
			ID: "s9", NodeID: "n2", Mode: model.ModeDiscovered, Port: 7890,
			Name: "AppProxyCore", ProcessName: "AppProxyCore.exe",
			AutoGroup: "AppProxyCore", AutoGroupReason: "same_process",
			CoverURL: "/covers/custom-cover.jpg",
		},
	}

	unifySnapshotAutoGroups(services)

	if services[0].AutoGroup != "AppProxy" || services[1].AutoGroup != "AppProxy" {
		t.Fatalf("AppProxy cover/stem unification failed: got %q and %q", services[0].AutoGroup, services[1].AutoGroup)
	}
	if services[0].AutoGroupReason != "same_app" || services[1].AutoGroupReason != "same_app" {
		t.Fatalf("AppProxy reason = (%q, %q), want same_app", services[0].AutoGroupReason, services[1].AutoGroupReason)
	}
	if services[2].AutoGroup != "Ollama" || services[3].AutoGroup != "Ollama" {
		t.Fatalf("Ollama icon-URL unification failed: got %q and %q", services[2].AutoGroup, services[3].AutoGroup)
	}
	if services[4].Group != "01 ProjA" || services[5].Group != "02 ProjB" {
		t.Fatalf("explicit user Group was mutated")
	}
	if services[6].AutoGroup == services[7].AutoGroup {
		t.Fatalf("distinct dev projects falsely merged into %q", services[6].AutoGroup)
	}
	if services[8].AutoGroup == "AppProxy" && services[8].AutoGroupReason == "same_app" {
		t.Fatalf("remote node n2 service should not have been merged with n1")
	}
}
