package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeCatalog struct {
	byHash   map[string]*modrinthVersion
	hashErr  map[string]error
	latest   map[string]*modrinthVersion
	latestErr map[string]error
	files    map[string][]byte
	dlErr    map[string]error
}

func (f *fakeCatalog) VersionByHash(hash string) (*modrinthVersion, error) {
	if err := f.hashErr[hash]; err != nil {
		return nil, err
	}
	v, ok := f.byHash[hash]
	if !ok {
		return nil, ErrModrinthNotFound
	}
	return v, nil
}

func (f *fakeCatalog) LatestCompatibleVersion(projectID, gameVersion string, loader Loader) (*modrinthVersion, error) {
	key := projectID + "|" + gameVersion + "|" + string(loader)
	if err := f.latestErr[key]; err != nil {
		return nil, err
	}
	return f.latest[key], nil
}

func (f *fakeCatalog) downloadFile(url string, destPath string) error {
	if err := f.dlErr[url]; err != nil {
		// Simulate partial write before failing to verify .tmp cleanup.
		_ = os.WriteFile(destPath, []byte("partial"), 0o644)
		return err
	}
	data, ok := f.files[url]
	if !ok {
		return errors.New("missing fake download payload")
	}
	return os.WriteFile(destPath, data, 0o644)
}

func writeTestJar(t *testing.T, dir, name string, content []byte) (string, string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	sum := sha1.Sum(content)
	return path, hex.EncodeToString(sum[:])
}

func TestModSyncScan(t *testing.T) {
	modsDir := t.TempDir()
	_, expectedHash := writeTestJar(t, modsDir, "alpha.jar", []byte("alpha-bytes"))
	if err := os.WriteFile(filepath.Join(modsDir, "notes.txt"), []byte("ignore"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(modsDir, "subdir.jar"), 0o755); err != nil {
		t.Fatal(err)
	}

	sync := NewModSync(&fakeCatalog{})
	res, err := sync.Scan(modsDir)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected scan errors: %v", res.Errors)
	}
	if len(res.Mods) != 1 {
		t.Fatalf("expected 1 mod, got %d", len(res.Mods))
	}
	if res.Mods[0].FileName != "alpha.jar" || res.Mods[0].Sha1 != expectedHash {
		t.Fatalf("unexpected mod entry: %+v", res.Mods[0])
	}

	if _, err := sync.Scan(""); err == nil {
		t.Fatal("expected error for empty mods directory")
	}
}

func TestModSyncResolve(t *testing.T) {
	modsDir := t.TempDir()
	_, h1 := writeTestJar(t, modsDir, "upgradable.jar", []byte("v1"))
	_, h2 := writeTestJar(t, modsDir, "current.jar", []byte("v2"))
	_, _ = writeTestJar(t, modsDir, "unknown.jar", []byte("unknown"))

	catalog := &fakeCatalog{
		byHash: map[string]*modrinthVersion{
			h1: {ID: "v1", ProjectID: "p1", Name: "Mod One", VersionNumber: "1.0.0"},
			h2: {ID: "v2", ProjectID: "p2", Name: "Mod Two", VersionNumber: "2.0.0"},
		},
		latest: map[string]*modrinthVersion{
			"p1|1.21.1|fabric": {ID: "v1-new", ProjectID: "p1", Name: "Mod One", VersionNumber: "1.1.0"},
			"p2|1.21.1|fabric": {ID: "v2", ProjectID: "p2", Name: "Mod Two", VersionNumber: "2.0.0"},
		},
	}

	sync := NewModSync(catalog)
	res, err := sync.Resolve(AppConfig{
		ModsDir:       modsDir,
		TargetVersion: "1.21.1",
		Loader:        LoaderFabric,
	})
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}

	byName := make(map[string]ModEntry)
	for _, m := range res.Mods {
		byName[m.FileName] = m
	}

	if m := byName["upgradable.jar"]; m.Update == nil || !m.Update.IsUpdate || m.Update.VersionNumber != "1.1.0" {
		t.Fatalf("expected update for upgradable.jar, got %+v", m.Update)
	}
	if m := byName["current.jar"]; m.Update == nil || m.Update.IsUpdate {
		t.Fatalf("expected up-to-date for current.jar, got %+v", m.Update)
	}
	if m := byName["unknown.jar"]; m.Error != "Not found on Modrinth" {
		t.Fatalf("expected not-found error for unknown.jar, got %q", m.Error)
	}
}

func TestModSyncUpdateAndRestore(t *testing.T) {
	root := t.TempDir()
	modsDir := filepath.Join(root, "mods")
	backupDir := filepath.Join(root, "backup")
	if err := os.MkdirAll(modsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		t.Fatal(err)
	}

	tOld := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tMid := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	tNew := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	_, hUpdate := writeTestJar(t, modsDir, "a-update-1.0.jar", []byte("a-1.0"))
	_, hDowngrade := writeTestJar(t, modsDir, "b-downgrade-2.0.jar", []byte("b-2.0"))
	_, hCurrent := writeTestJar(t, modsDir, "c-current.jar", []byte("c-1.0"))
	_, hIncompat := writeTestJar(t, modsDir, "d-incompat.jar", []byte("d-1.0"))
	_, _ = writeTestJar(t, modsDir, "e-unknown.jar", []byte("e-unknown"))
	_, hRestore := writeTestJar(t, backupDir, "f-backup-0.9.jar", []byte("f-0.9"))

	catalog := &fakeCatalog{
		byHash: map[string]*modrinthVersion{
			hUpdate:    {ID: "a1", ProjectID: "pa", VersionNumber: "1.0", DatePublished: tOld},
			hDowngrade: {ID: "b2", ProjectID: "pb", VersionNumber: "2.0", DatePublished: tNew},
			hCurrent:   {ID: "c1", ProjectID: "pc", VersionNumber: "1.0", DatePublished: tMid},
			hIncompat:  {ID: "d1", ProjectID: "pd", VersionNumber: "1.0", DatePublished: tMid},
			hRestore:   {ID: "f0", ProjectID: "pf", VersionNumber: "0.9", DatePublished: tOld},
		},
		latest: map[string]*modrinthVersion{
			"pa|1.21.1|fabric": {
				ID: "a2", ProjectID: "pa", VersionNumber: "1.1", DatePublished: tNew,
				Files: []modrinthFile{{URL: "https://example.test/a-1.1.jar", Filename: "a-update-1.1.jar", Primary: true}},
			},
			"pb|1.21.1|fabric": {
				ID: "b1", ProjectID: "pb", VersionNumber: "1.5", DatePublished: tMid,
				Files: []modrinthFile{{URL: "https://example.test/b-1.5.jar", Filename: "b-downgrade-1.5.jar", Primary: true}},
			},
			"pc|1.21.1|fabric": {ID: "c1", ProjectID: "pc", VersionNumber: "1.0", DatePublished: tMid},
			"pd|1.21.1|fabric": nil,
			"pf|1.21.1|fabric": {
				ID: "f1", ProjectID: "pf", VersionNumber: "1.2", DatePublished: tNew,
				Files: []modrinthFile{{URL: "https://example.test/f-1.2.jar", Filename: "f-restored-1.2.jar", Primary: true}},
			},
		},
		files: map[string][]byte{
			"https://example.test/a-1.1.jar": []byte("a-1.1"),
			"https://example.test/b-1.5.jar": []byte("b-1.5"),
			"https://example.test/f-1.2.jar": []byte("f-1.2"),
		},
	}

	var progressEvents []UpdateProgress
	sync := NewModSync(catalog)
	res, err := sync.Update(AppConfig{
		ModsDir:       modsDir,
		BackupDir:     backupDir,
		TargetVersion: "1.21.1",
		Loader:        LoaderFabric,
		AutoRestore:   true,
	}, func(current, total int, message string) {
		progressEvents = append(progressEvents, UpdateProgress{
			Current: current,
			Total:   total,
			Message: message,
		})
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}

	actions := make(map[string]string)
	for _, a := range res.Actions {
		actions[a.FileName] = a.Action
	}
	want := map[string]string{
		"a-update-1.0.jar":    "updated",
		"b-downgrade-2.0.jar": "downgraded",
		"c-current.jar":       "up_to_date",
		"d-incompat.jar":      "backed_up",
		"e-unknown.jar":       "skipped",
		"f-backup-0.9.jar":    "restored",
	}
	for file, wantAction := range want {
		if actions[file] != wantAction {
			t.Errorf("action for %s: got %q, want %q", file, actions[file], wantAction)
		}
	}

	if _, err := os.Stat(filepath.Join(modsDir, "a-update-1.1.jar")); err != nil {
		t.Errorf("expected updated jar: %v", err)
	}
	if _, err := os.Stat(filepath.Join(modsDir, "a-update-1.0.jar")); !os.IsNotExist(err) {
		t.Errorf("expected old updated jar removed")
	}
	if _, err := os.Stat(filepath.Join(backupDir, "d-incompat.jar")); err != nil {
		t.Errorf("expected incompatible jar in backup: %v", err)
	}
	if _, err := os.Stat(filepath.Join(modsDir, "f-restored-1.2.jar")); err != nil {
		t.Errorf("expected restored jar in modsDir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(backupDir, "f-backup-0.9.jar")); !os.IsNotExist(err) {
		t.Errorf("expected restored backup jar removed")
	}

	if len(progressEvents) != 7 {
		t.Fatalf("expected 7 progress events, got %d: %+v", len(progressEvents), progressEvents)
	}
	if progressEvents[5].Current != 6 || progressEvents[5].Total != 6 || !strings.Contains(progressEvents[5].Message, "f-backup-0.9.jar") {
		t.Errorf("expected step 6 progress for backup restore, got %+v", progressEvents[5])
	}
	if last := progressEvents[6]; last.Current != 6 || last.Total != 6 || last.Message != "Update complete" {
		t.Errorf("expected completion progress event, got %+v", last)
	}
}

func TestModSyncUpdatePropagatesScanErrorsAndCleansTmp(t *testing.T) {
	modsDir := t.TempDir()
	backupDir := filepath.Join(t.TempDir(), "backup")

	// Broken symlink simulates an unreadable .jar during scan.
	if err := os.Symlink(filepath.Join(modsDir, "missing-target.jar"), filepath.Join(modsDir, "broken.jar")); err != nil {
		t.Fatal(err)
	}
	_, hFail := writeTestJar(t, modsDir, "fail-dl.jar", []byte("orig"))

	catalog := &fakeCatalog{
		byHash: map[string]*modrinthVersion{
			hFail: {ID: "v1", ProjectID: "p1", VersionNumber: "1.0"},
		},
		latest: map[string]*modrinthVersion{
			"p1|1.21.1|fabric": {
				ID: "v2", ProjectID: "p1", VersionNumber: "2.0",
				Files: []modrinthFile{{URL: "https://example.test/fail.jar", Filename: "fail-dl-2.0.jar", Primary: true}},
			},
		},
		dlErr: map[string]error{
			"https://example.test/fail.jar": errors.New("network timeout"),
		},
	}

	sync := NewModSync(catalog)
	res, err := sync.Update(AppConfig{
		ModsDir:       modsDir,
		BackupDir:     backupDir,
		TargetVersion: "1.21.1",
		Loader:        LoaderFabric,
	}, nil)
	if err != nil {
		t.Fatalf("Update returned fatal error: %v", err)
	}
	if len(res.Errors) != 2 {
		t.Fatalf("expected 2 errors (scan + download), got %v", res.Errors)
	}
	if !strings.HasPrefix(res.Errors[0], "broken.jar:") {
		t.Errorf("expected propagated scan error for broken.jar, got %q", res.Errors[0])
	}
	if _, err := os.Stat(filepath.Join(modsDir, "fail-dl-2.0.jar.tmp")); !os.IsNotExist(err) {
		t.Errorf("expected .tmp file cleaned up after failed download")
	}
	if _, err := os.Stat(filepath.Join(modsDir, "fail-dl.jar")); err != nil {
		t.Errorf("expected original jar preserved on download failure: %v", err)
	}
}

func TestModSyncCancelContext(t *testing.T) {
	modsDir := t.TempDir()
	_, h1 := writeTestJar(t, modsDir, "one.jar", []byte("1"))
	_, h2 := writeTestJar(t, modsDir, "two.jar", []byte("2"))

	ctx, cancel := context.WithCancel(context.Background())
	catalog := &cancelingCatalog{
		fakeCatalog: &fakeCatalog{
			byHash: map[string]*modrinthVersion{
				h1: {ID: "v1", ProjectID: "p1", VersionNumber: "1.0"},
				h2: {ID: "v2", ProjectID: "p2", VersionNumber: "1.0"},
			},
		},
		onFirstLookup: cancel,
	}

	sync := NewModSync(catalog)
	var resolveProgress []UpdateProgress
	res, err := sync.ResolveProgress(ctx, AppConfig{ModsDir: modsDir}, func(current, total int, message string) {
		resolveProgress = append(resolveProgress, UpdateProgress{Current: current, Total: total, Message: message})
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from ResolveProgress, got %v", err)
	}
	if len(res.Mods) != 2 {
		t.Fatalf("expected scanned mods slice preserved on cancel, got %d", len(res.Mods))
	}
	if len(resolveProgress) == 0 || resolveProgress[0].Total != 2 {
		t.Fatalf("expected resolve progress events, got %+v", resolveProgress)
	}

	ctx2, cancel2 := context.WithCancel(context.Background())
	catalog.calls = 0
	catalog.onFirstLookup = cancel2
	_, err = sync.UpdateContext(ctx2, AppConfig{
		ModsDir:       modsDir,
		BackupDir:     filepath.Join(t.TempDir(), "backup"),
		TargetVersion: "1.21.1",
		Loader:        LoaderFabric,
	}, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from UpdateContext, got %v", err)
	}
}

type cancelingCatalog struct {
	*fakeCatalog
	onFirstLookup func()
	calls         int
}

func (c *cancelingCatalog) VersionByHash(hash string) (*modrinthVersion, error) {
	c.calls++
	res, err := c.fakeCatalog.VersionByHash(hash)
	if c.calls == 1 && c.onFirstLookup != nil {
		c.onFirstLookup()
	}
	return res, err
}

func TestGetDiagnosticsSurvivesInvalidConfig(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("XDG_CONFIG_HOME", tmpHome)

	cfgPath, err := configFilePath()
	if err != nil {
		t.Fatalf("configFilePath failed: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("{broken json"), 0o600); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	diag, err := app.GetDiagnostics()
	if err != nil {
		t.Fatalf("expected GetDiagnostics to recover with path/env, got %v", err)
	}
	if diag.ConfigPath != cfgPath {
		t.Errorf("expected ConfigPath %q, got %q", cfgPath, diag.ConfigPath)
	}
	if diag.GoOS == "" || diag.GoArch == "" {
		t.Errorf("expected GoOS/GoArch populated, got %q/%q", diag.GoOS, diag.GoArch)
	}
}

func TestListBackupModsAndScanIncludesBackupEntries(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("XDG_CONFIG_HOME", tmpHome)

	modsDir := filepath.Join(tmpHome, "mods")
	if err := os.MkdirAll(modsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	backupDir := defaultBackupDir(modsDir)
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestJar(t, modsDir, "active.jar", []byte("active"))
	writeTestJar(t, backupDir, "b-staged.jar", []byte("backup-b"))
	writeTestJar(t, backupDir, "a-staged.jar", []byte("backup-a"))
	if err := os.WriteFile(filepath.Join(backupDir, "notes.txt"), []byte("ignore"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := AppConfig{
		ModsDir:       modsDir,
		TargetVersion: "1.21.1",
		Loader:        LoaderFabric,
		AutoRestore:   true,
	}
	if err := SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	scanRes, err := app.ScanMods()
	if err != nil {
		t.Fatalf("ScanMods failed: %v", err)
	}
	if scanRes.BackupCount != 2 || len(scanRes.BackupMods) != 2 {
		t.Fatalf("expected 2 backup jars, got count=%d mods=%+v", scanRes.BackupCount, scanRes.BackupMods)
	}
	if scanRes.BackupMods[0].FileName != "a-staged.jar" || scanRes.BackupMods[1].FileName != "b-staged.jar" {
		t.Errorf("unexpected backup jar names/order: %+v", scanRes.BackupMods)
	}

	diag, err := app.GetDiagnostics()
	if err != nil {
		t.Fatalf("GetDiagnostics failed: %v", err)
	}
	if diag.BackupCount != 2 || len(diag.BackupMods) != 2 {
		t.Errorf("expected diagnostics backup inventory of 2, got count=%d mods=%+v", diag.BackupCount, diag.BackupMods)
	}
}

func TestBrowseDirectoriesDefaultsToOSConfigRoot(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmpHome, ".config"))
	t.Setenv("APPDATA", filepath.Join(tmpHome, "AppData", "Roaming"))

	configRoot := DefaultConfigRootDir()
	mcRoot := DefaultMinecraftRootDir()
	modsDir := DefaultMinecraftModsDir()
	if err := os.MkdirAll(modsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(mcRoot, "saves"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(configRoot, "PrismLauncher"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestJar(t, modsDir, "sample.jar", []byte("jar"))

	app := NewApp()
	listing, err := app.BrowseDirectories("")
	if err != nil {
		t.Fatalf("BrowseDirectories empty failed: %v", err)
	}
	if listing.CurrentPath != filepath.Clean(configRoot) {
		t.Errorf("expected start in config root %q, got %q", configRoot, listing.CurrentPath)
	}
	if len(listing.Folders) < 1 {
		t.Fatalf("expected folders in config root, got %+v", listing.Folders)
	}
	if len(listing.Shortcuts) < 2 {
		t.Errorf("expected config/minecraft/home shortcuts, got %+v", listing.Shortcuts)
	}

	// Navigating into Minecraft root prioritizes "mods" first.
	mcListing, err := app.BrowseDirectories(mcRoot)
	if err != nil {
		t.Fatalf("BrowseDirectories minecraft failed: %v", err)
	}
	if len(mcListing.Folders) < 2 || mcListing.Folders[0].Label != "mods" {
		t.Errorf("expected mods prioritized first in %+v", mcListing.Folders)
	}

	// Navigating into missing subfolder resolves nearest existing parent.
	modsListing, err := app.BrowseDirectories(filepath.Join(modsDir, "missing-sub"))
	if err != nil {
		t.Fatalf("BrowseDirectories missing sub failed: %v", err)
	}
	if modsListing.CurrentPath != filepath.Clean(modsDir) || !modsListing.HasJarFiles {
		t.Errorf("expected fallback to modsDir %q with HasJarFiles=true, got %+v", modsDir, modsListing)
	}
}
