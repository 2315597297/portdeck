package scanner

import "testing"

func TestUniversalBundleAndRoleDetection(t *testing.T) {
	cases := []struct {
		exe      string
		expected string
	}{
		{`C:\Users\alice\AppData\Local\Programs\antigravity\Antigravity.exe`, "Antigravity"},
		{`C:\Users\alice\AppData\Local\Programs\old-install\Antigravity.exe`, "Antigravity"},
		{`C:\Users\alice\AppData\Local\Temp\nsyAC31.tmp\old-install\Antigravity.exe`, "Antigravity"},
		{`C:\Users\alice\AppData\Local\Programs\antigravity\resources\bin\language_server.exe`, "Antigravity"},
		{`C:\Users\alice\AppData\Local\Programs\Ollama\ollama.exe`, "Ollama"},
		{`C:\Users\alice\AppData\Local\Programs\Ollama\ollama app.exe`, "Ollama"},
		{`D:\apps\MediaStudio\payload\0.3.4\runtime\engine\MediaEngine.exe`, "MediaStudio"},
		{`D:\tools\NetTunnel\net-tunnel.exe`, "NetTunnel"},
		{`D:\tools\NetTunnel\tunnel-proxy.exe`, "NetTunnel"},
		{`D:\tools\NetTunnel\resources\net-tunnel-service.exe`, "NetTunnel"},
		{`C:\Program Files\FlClash\FlClashHelperService.exe`, "FlClash"},
		{`C:\Program Files\FlClash\core\FlClashCore.exe`, "FlClash"},
		{`C:\Program Files\Google\Chrome\Application\chrome.exe`, "Google Chrome"},
		{`C:\Program Files\Google\Drive File Stream\135.0.1.0\GoogleDriveFS.exe`, "Google Drive"},
		{`/Applications/Cursor.app/Contents/MacOS/Cursor`, "Cursor"},
		{`/opt/obsidian/obsidian`, "Obsidian"},
	}
	for _, tc := range cases {
		got := extractAppBundleName(tc.exe)
		if got != tc.expected {
			t.Errorf("extractAppBundleName(%q) = %q, want %q", tc.exe, got, tc.expected)
		}
	}

	if npm := InferNpmPackageName(`node.exe "C:\node\node_modules\@deepseek-ai\dsh\lib\bin.js" --port 3456`); npm != "Deepseek dsh" {
		t.Errorf("InferNpmPackageName = %q, want Deepseek dsh", npm)
	}
}

func TestConnectHost(t *testing.T) {
	cases := []struct {
		bindAddr string
		want     string
	}{
		{"", "127.0.0.1"},
		{"0.0.0.0", "127.0.0.1"},
		{"::", "127.0.0.1"},
		{"[::]", "127.0.0.1"},
		{"*", "127.0.0.1"},
		{"127.0.0.1", "127.0.0.1"},
		{"192.168.1.2", "192.168.1.2"},
		{"::1", "[::1]"},
		{"[::1]", "[::1]"},
		{"fe80::1", "[fe80::1]"},
	}
	for _, tc := range cases {
		if got := ConnectHost(tc.bindAddr); got != tc.want {
			t.Errorf("ConnectHost(%q) = %q, want %q", tc.bindAddr, got, tc.want)
		}
	}
}

func TestExtractHTMLMeta(t *testing.T) {
	raw := []byte(`<!doctype html><html><head>
		<title>AtlasDocs — Open Source Team Knowledge Base &amp; API Studio</title>
		<meta name="description" content="Build interactive documentation &amp; API schemas offline." />
		<link rel="icon" type="image/svg+xml" href="/favicon.svg" />
	</head><body></body></html>`)
	title, desc, iconHref := extractHTMLMeta(raw)
	if title != "AtlasDocs — Open Source Team Knowledge Base & API Studio" {
		t.Errorf("title = %q", title)
	}
	if desc != "Build interactive documentation & API schemas offline." {
		t.Errorf("desc = %q", desc)
	}
	if iconHref != "/favicon.svg" {
		t.Errorf("iconHref = %q", iconHref)
	}
}

func TestCanonicalAppStem(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"FlClashHelperService.exe", "FlClash"},
		{"FlClashCore.exe", "FlClash"},
		{"net-tunnel-service.exe", "net-tunnel"},
		{"ollama app.exe", "ollama"},
		{"DockerBackend.exe", "Docker"},
		{"TailscaleDaemon", "Tailscale"},
		// Safety guards: must NOT over-strip ordinary words or overly generic bare stems
		{"WebServer.exe", "WebServer"},
		{"ApiProxy.exe", "ApiProxy"},
		{"Encore.exe", "Encore"},
		{"Ghost.exe", "Ghost"},
		{"MyService.exe", "MyService"},
		{"adb.exe", "adb"},
	}
	for _, tc := range cases {
		if got := CanonicalAppStem(tc.in); got != tc.want {
			t.Errorf("CanonicalAppStem(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestElevatedServiceLineageAndPeerGrouping(t *testing.T) {
	// Simulates Windows elevated service tree where OpenProcess returns "" for SYSTEM services:
	//   PID 1184: services.exe
	//   PID 27816 (PPID 1184): FlClashHelperService.exe (exePath == "")
	//   PID 32204 (PPID 27816): FlClashCore.exe         (exePath == "")
	//   PID 12236 (PPID 1832):  FlClash.exe             (readable GUI peer)
	byPID := map[uint32]procEntry{
		1184:  {PID: 1184, PPID: 4, Name: "services.exe"},
		1832:  {PID: 1832, PPID: 4, Name: "explorer.exe"},
		27816: {PID: 27816, PPID: 1184, Name: "FlClashHelperService.exe"},
		32204: {PID: 32204, PPID: 27816, Name: "FlClashCore.exe"},
		12236: {PID: 12236, PPID: 1832, Name: "FlClash.exe"},
	}
	exeCache := map[uint32]string{
		27816: "", // elevated SYSTEM access denied
		32204: "", // elevated child access denied
		12236: `C:\Program Files\FlClash\FlClash.exe`,
	}

	gHelper, rHelper, bHelper, rootHelper := ComputeAutoGroup(
		27816, "FlClashHelperService.exe", "", "", "", "", "FlClashHelperService", byPID, exeCache,
	)
	gCore, rCore, bCore, rootCore := ComputeAutoGroup(
		32204, "FlClashCore.exe", "", "", "", "", "FlClashCore", byPID, exeCache,
	)

	if gHelper != "FlClash" || rHelper != "same_app" {
		t.Fatalf("Helper ComputeAutoGroup = (%q, %q), want (FlClash, same_app)", gHelper, rHelper)
	}
	if gCore != "FlClash" || rCore != "same_app" {
		t.Fatalf("Core ComputeAutoGroup = (%q, %q), want (FlClash, same_app)", gCore, rCore)
	}
	if rootHelper != 27816 || rootCore != 27816 {
		t.Fatalf("rootPIDs = (%d, %d), want both 27816", rootHelper, rootCore)
	}
	if bHelper != `C:\Program Files\FlClash\FlClash.exe` || bCore != `C:\Program Files\FlClash\FlClash.exe` {
		t.Fatalf("bundleExes = (%q, %q), want GUI peer FlClash.exe", bHelper, bCore)
	}
}

func TestUnifyDiscoveredGroups_MultiSignalAndAntiFalseMerge(t *testing.T) {
	ports := []DiscoveredPort{
		// Pair 1: Detached elevated services with empty paths, sharing canonical app-family stem
		{Port: 7890, PID: 101, ProcessName: "FlClashCore.exe", AutoGroup: "FlClashCore", AutoGroupReason: "same_process"},
		{Port: 59671, PID: 102, ProcessName: "FlClashHelperService.exe", AutoGroup: "FlClashHelperService", AutoGroupReason: "same_process"},

		// Pair 2: Temp updater binary + main binary sharing identical native icon hash & app token
		{Port: 56781, PID: 201, ProcessName: "Antigravity.exe", ExePath: `C:\Users\u\AppData\Local\Programs\antigravity\Antigravity.exe`, AutoGroup: "Antigravity", AutoGroupReason: "same_app", IconURL: "/icons/a.png", IconHash: "deadbeef01", IconSource: "exe"},
		{Port: 56935, PID: 202, ProcessName: "Antigravity.exe", ExePath: `C:\WeirdStaging\1234\Antigravity.exe`, AutoGroup: "WeirdStaging", AutoGroupReason: "same_app", IconURL: "/icons/b.png", IconHash: "deadbeef01", IconSource: "exe"},

		// Pair 3 (Anti-False-Merge): Two completely unrelated Electron apps sharing default Electron icon hash
		{Port: 9001, PID: 301, ProcessName: "AlphaNote.exe", ExePath: `C:\Apps\AlphaNote\AlphaNote.exe`, AutoGroup: "AlphaNote", AutoGroupReason: "same_app", IconURL: "/icons/e1.png", IconHash: "electrondefault", IconSource: "exe"},
		{Port: 9002, PID: 302, ProcessName: "BetaDraw.exe", ExePath: `C:\Apps\BetaDraw\BetaDraw.exe`, AutoGroup: "BetaDraw", AutoGroupReason: "same_app", IconURL: "/icons/e2.png", IconHash: "electrondefault", IconSource: "exe"},

		// Pair 4 (Anti-False-Merge): Two distinct Node.js dev projects
		{Port: 3456, PID: 401, ProcessName: "node.exe", AutoGroup: "shop-api", AutoGroupReason: "same_project"},
		{Port: 8003, PID: 402, ProcessName: "node.exe", AutoGroup: "docs-site", AutoGroupReason: "same_project"},
	}

	UnifyDiscoveredGroups(ports)

	if ports[0].AutoGroup != "FlClash" || ports[1].AutoGroup != "FlClash" {
		t.Errorf("FlClash pair not unified: %q vs %q", ports[0].AutoGroup, ports[1].AutoGroup)
	}
	if ports[2].AutoGroup != ports[3].AutoGroup || ports[2].AutoGroup != "Antigravity" {
		t.Errorf("Antigravity icon-hash pair not unified: %q vs %q", ports[2].AutoGroup, ports[3].AutoGroup)
	}
	if ports[4].AutoGroup == ports[5].AutoGroup {
		t.Errorf("Unrelated Electron apps falsely merged into %q!", ports[4].AutoGroup)
	}
	if ports[6].AutoGroup == ports[7].AutoGroup {
		t.Errorf("Unrelated Node projects falsely merged into %q!", ports[6].AutoGroup)
	}
}
