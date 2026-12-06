package main

// Loader is the mod loader identifier used in Modrinth filters.
type Loader string

const (
	LoaderFabric Loader = "fabric"
	LoaderForge  Loader = "forge"
)

// AppConfig stores user preferences and paths.
type AppConfig struct {
	ModsDir       string `json:"modsDir"`
	BackupDir     string `json:"backupDir"`
	TargetVersion string `json:"targetVersion"`
	Loader        Loader `json:"loader"`
	AutoRestore   bool   `json:"autoRestore"`
}

// ModEntry represents a single mod file discovered in the mods folder.
type ModEntry struct {
	FileName string          `json:"fileName"`
	Path     string          `json:"path"`
	Sha1     string          `json:"sha1"`
	Size     int64           `json:"size"`
	Match    *ModrinthMatch  `json:"match,omitempty"`
	Update   *ModrinthUpdate `json:"update,omitempty"`
	Error    string          `json:"error,omitempty"`
}

// ModrinthMatch stores the Modrinth version matched by file hash.
type ModrinthMatch struct {
	ProjectID     string   `json:"projectId"`
	VersionID     string   `json:"versionId"`
	Name          string   `json:"name"`
	VersionNumber string   `json:"versionNumber"`
	GameVersions  []string `json:"gameVersions"`
	Loaders       []string `json:"loaders"`
}

// ModrinthUpdate stores the latest compatible version for the target config.
type ModrinthUpdate struct {
	VersionID     string `json:"versionId"`
	Name          string `json:"name"`
	VersionNumber string `json:"versionNumber"`
	IsUpdate      bool   `json:"isUpdate"`
	Reason        string `json:"reason,omitempty"`
}

// UpdateAction describes a single update/backup/restore outcome.
type UpdateAction struct {
	FileName    string `json:"fileName"`
	Action      string `json:"action"`
	FromVersion string `json:"fromVersion,omitempty"`
	ToVersion   string `json:"toVersion,omitempty"`
	Message     string `json:"message,omitempty"`
}

// UpdateResult contains the update outcomes and non-fatal errors.
type UpdateResult struct {
	Actions []UpdateAction `json:"actions"`
	Errors  []string       `json:"errors"`
}

// UpdateProgress communicates update progress to the frontend.
type UpdateProgress struct {
	Current int    `json:"current"`
	Total   int    `json:"total"`
	Message string `json:"message"`
}

// DirectoryShortcut represents a named directory destination or folder entry.
type DirectoryShortcut struct {
	Label string `json:"label"`
	Path  string `json:"path"`
}

// DirectoryListing describes a browsable directory and its subdirectories.
type DirectoryListing struct {
	CurrentPath string              `json:"currentPath"`
	ParentPath  string              `json:"parentPath"`
	Folders     []DirectoryShortcut `json:"folders"`
	Shortcuts   []DirectoryShortcut `json:"shortcuts"`
	HasJarFiles bool                `json:"hasJarFiles"`
}

// ConfigValidation reports non-blocking path and target configuration warnings.
type ConfigValidation struct {
	Normalized           AppConfig `json:"normalized"`
	BackupMatchesMods    bool      `json:"backupMatchesMods"`
	BackupOutsideMods    bool      `json:"backupOutsideMods"`
	BackupNote           string    `json:"backupNote"`
	BackupNoteKind       string    `json:"backupNoteKind"`
	TargetVersionWarning string    `json:"targetVersionWarning"`
}

// Diagnostics contains runtime environment and config path info for debugging.
type Diagnostics struct {
	ConfigPath    string `json:"configPath"`
	ConfigRootDir string `json:"configRootDir"`
	GoOS          string `json:"goOS"`
	GoArch        string `json:"goArch"`
}

// MissingDependency describes a required Modrinth dependency missing from the mods folder.
type MissingDependency struct {
	ProjectID     string   `json:"projectId"`
	ProjectName   string   `json:"projectName"`
	VersionID     string   `json:"versionId"`
	VersionNumber string   `json:"versionNumber"`
	FileName      string   `json:"fileName"`
	RequiredBy    []string `json:"requiredBy"`
	Error         string   `json:"error,omitempty"`
}

// ScanResult contains the list of scanned mods and non-fatal errors.
type ScanResult struct {
	Mods                []ModEntry          `json:"mods"`
	Errors              []string            `json:"errors"`
	BackupCount         int                 `json:"backupCount"`
	BackupMods          []ModEntry          `json:"backupMods"`
	MissingDependencies []MissingDependency `json:"missingDependencies"`
}
