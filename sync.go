package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ModCatalog abstracts remote version lookups, metadata queries, and file downloads for ModSync.
type ModCatalog interface {
	VersionByHash(hash string) (*modrinthVersion, error)
	VersionByID(versionID string) (*modrinthVersion, error)
	ProjectVersions(projectID, gameVersion string, loader Loader) ([]modrinthVersion, error)
	ProjectsByIDs(ids []string) (map[string]modrinthProject, error)
	VersionFabricMeta(version modrinthVersion, localPath string) (*fabricModMeta, error)
	downloadFile(url string, destPath string) error
}

type resolvedModPlan struct {
	mod        ModEntry
	current    *modrinthVersion
	latest     *modrinthVersion
	candidates []modrinthVersion
	notFound   bool
	err        error
	conflict   string
	reason     string
}

type resolvedMissingDep struct {
	info    MissingDependency
	version *modrinthVersion
}

// ProgressFunc receives incremental progress updates during a sync run.
type ProgressFunc func(current, total int, message string)

// ModSync consolidates local mod inventory, remote version resolution, and file updates/backups.
type ModSync struct {
	catalog ModCatalog
}

// NewModSync constructs a ModSync backed by the given catalog.
func NewModSync(catalog ModCatalog) *ModSync {
	return &ModSync{catalog: catalog}
}

// Scan reads the mods folder and returns file metadata, hashes, and default backup inventory.
func (s *ModSync) Scan(modsDir string) (ScanResult, error) {
	return s.ScanConfig(AppConfig{ModsDir: modsDir})
}

// ScanConfig reads the configured mods folder and attaches staged backup jar inventory.
func (s *ModSync) ScanConfig(cfg AppConfig) (ScanResult, error) {
	res, err := scanModsDir(cfg.ModsDir, false)
	if err != nil {
		return ScanResult{}, err
	}
	attachBackupInventory(&res, cfg)
	return res, nil
}

// Backups lists staged .jar files in the configured backup directory.
func (s *ModSync) Backups(cfg AppConfig) []ModEntry {
	return listBackupMods(cfg)
}

// Resolve scans the mods folder and resolves current and compatible target versions.
func (s *ModSync) Resolve(cfg AppConfig) (ScanResult, error) {
	return s.ResolveProgress(context.Background(), cfg, nil)
}

// ResolveContext scans the mods folder and resolves versions until completion or ctx cancellation.
func (s *ModSync) ResolveContext(ctx context.Context, cfg AppConfig) (ScanResult, error) {
	return s.ResolveProgress(ctx, cfg, nil)
}

// ResolveProgress scans the mods folder and emits per-mod progress while resolving versions.
func (s *ModSync) ResolveProgress(ctx context.Context, cfg AppConfig, onProgress ProgressFunc) (ScanResult, error) {
	if s.catalog == nil {
		return ScanResult{}, errors.New("mod catalog is not configured")
	}

	result, err := s.ScanConfig(cfg)
	if err != nil {
		return ScanResult{}, err
	}

	total := len(result.Mods)
	if total == 0 {
		emitProgress(onProgress, 0, 0, "No mods found to check")
		return result, nil
	}

	for i := range result.Mods {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, i, total, "Compatibility check canceled")
			return result, err
		}
		emitProgress(onProgress, i+1, total, "Checking "+result.Mods[i].FileName)
	}

	plans, canceled, err := s.resolveModPlans(ctx, result.Mods, cfg, total, onProgress)
	if canceled != nil {
		return result, canceled
	}
	if err != nil {
		return ScanResult{}, err
	}

	for i := range plans {
		mod := &result.Mods[i]
		plan := plans[i]
		if plan.notFound {
			mod.Error = "Not found on Modrinth"
			continue
		}
		if plan.current != nil {
			mod.Match = &ModrinthMatch{
				ProjectID:     plan.current.ProjectID,
				VersionID:     plan.current.ID,
				Name:          plan.current.Name,
				VersionNumber: plan.current.VersionNumber,
				GameVersions:  plan.current.GameVersions,
				Loaders:       plan.current.Loaders,
			}
		}
		if plan.err != nil {
			result.Errors = append(result.Errors, mod.FileName+": "+plan.err.Error())
			continue
		}
		if plan.conflict != "" {
			mod.Error = "Incompatible with installed mod: " + plan.conflict
			continue
		}
		if plan.latest == nil {
			continue
		}

		mod.Update = &ModrinthUpdate{
			VersionID:     plan.latest.ID,
			Name:          plan.latest.Name,
			VersionNumber: plan.latest.VersionNumber,
			IsUpdate:      plan.latest.ID != plan.current.ID,
			Reason:        plan.reason,
		}
	}

	missingDeps, _ := s.resolveMissingDependencies(ctx, plans, nil, cfg)
	result.MissingDependencies = missingDeps

	emitProgress(onProgress, total, total, "Compatibility check complete")
	return result, nil
}

// Update resolves mods against the target config and updates, backs up, or restores .jar files.
func (s *ModSync) Update(cfg AppConfig, onProgress ProgressFunc) (UpdateResult, error) {
	return s.UpdateContext(context.Background(), cfg, onProgress)
}

// UpdateContext resolves and applies mod updates/backups/restores until completion or ctx cancellation.
func (s *ModSync) UpdateContext(ctx context.Context, cfg AppConfig, onProgress ProgressFunc) (UpdateResult, error) {
	if s.catalog == nil {
		return UpdateResult{}, errors.New("mod catalog is not configured")
	}
	if strings.TrimSpace(cfg.TargetVersion) == "" {
		return UpdateResult{}, errors.New("target Minecraft version is required")
	}
	if strings.TrimSpace(cfg.ModsDir) == "" {
		return UpdateResult{}, errors.New("mods directory is not set")
	}
	cfg.BackupDir = resolveBackupDir(cfg.ModsDir, cfg.BackupDir)

	if err := os.MkdirAll(cfg.BackupDir, 0o755); err != nil {
		return UpdateResult{}, err
	}

	modsResult, err := scanModsDir(cfg.ModsDir, false)
	if err != nil {
		return UpdateResult{}, err
	}

	result := UpdateResult{
		Actions: make([]UpdateAction, 0),
		Errors:  append(make([]string, 0, len(modsResult.Errors)), modsResult.Errors...),
	}

	var backupResult ScanResult
	if cfg.AutoRestore {
		var backupErr error
		backupResult, backupErr = scanModsDir(cfg.BackupDir, true)
		if backupErr != nil {
			result.Errors = append(result.Errors, "backup: "+backupErr.Error())
		} else {
			result.Errors = append(result.Errors, backupResult.Errors...)
		}
	}

	total := len(modsResult.Mods) + len(backupResult.Mods)
	if total == 0 {
		emitProgress(onProgress, 0, 0, "No mods found to update")
		return result, nil
	}

	activePlans, canceled, planErr := s.resolveModPlans(ctx, modsResult.Mods, cfg, total, nil)
	if canceled != nil {
		emitProgress(onProgress, 0, total, "Update canceled")
		return result, canceled
	}
	if planErr != nil {
		return UpdateResult{}, planErr
	}

	step := 0
	for _, plan := range activePlans {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, step, total, "Update canceled")
			return result, err
		}
		step++
		emitProgress(onProgress, step, total, "Processing "+plan.mod.FileName)
		action, errMsg := s.applyResolvedModUpdate(plan, cfg)
		if action != nil {
			result.Actions = append(result.Actions, *action)
		}
		if errMsg != "" {
			result.Errors = append(result.Errors, errMsg)
		}
	}

	restoredProjects := make([]resolvedModPlan, 0)
	for _, mod := range backupResult.Mods {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, step, total, "Update canceled")
			return result, err
		}
		step++
		emitProgress(onProgress, step, total, "Restoring "+mod.FileName)
		action, restoredPlan, errMsg := s.applyBackupRestoreWithActive(mod, cfg, activePlans)
		if action != nil {
			result.Actions = append(result.Actions, *action)
		}
		if restoredPlan != nil {
			restoredProjects = append(restoredProjects, *restoredPlan)
		}
		if errMsg != "" {
			result.Errors = append(result.Errors, errMsg)
		}
	}

	combinedActive := append(append([]resolvedModPlan(nil), activePlans...), restoredProjects...)
	_, resolvedDeps := s.resolveMissingDependencies(ctx, combinedActive, nil, cfg)
	depTotal := total + len(resolvedDeps)
	for _, dep := range resolvedDeps {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, step, depTotal, "Update canceled")
			return result, err
		}
		step++
		label := dep.info.ProjectName
		if label == "" {
			label = dep.info.FileName
		}
		emitProgress(onProgress, step, depTotal, "Installing "+label)
		action, errMsg := s.installResolvedDependency(dep, cfg)
		if action != nil {
			result.Actions = append(result.Actions, *action)
		}
		if errMsg != "" {
			result.Errors = append(result.Errors, errMsg)
		}
	}

	emitProgress(onProgress, depTotal, depTotal, "Update complete")
	return result, nil
}

// InstallMissingDependencies downloads only required dependencies that are missing from ModsDir.
func (s *ModSync) InstallMissingDependencies(ctx context.Context, cfg AppConfig, onProgress ProgressFunc) (UpdateResult, error) {
	if s.catalog == nil {
		return UpdateResult{}, errors.New("mod catalog is not configured")
	}
	if strings.TrimSpace(cfg.TargetVersion) == "" {
		return UpdateResult{}, errors.New("target Minecraft version is required")
	}
	if strings.TrimSpace(cfg.ModsDir) == "" {
		return UpdateResult{}, errors.New("mods directory is not set")
	}

	modsResult, err := scanModsDir(cfg.ModsDir, false)
	if err != nil {
		return UpdateResult{}, err
	}

	result := UpdateResult{
		Actions: make([]UpdateAction, 0),
		Errors:  append(make([]string, 0, len(modsResult.Errors)), modsResult.Errors...),
	}
	if len(modsResult.Mods) == 0 {
		emitProgress(onProgress, 0, 0, "No mods found")
		return result, nil
	}

	plans, canceled, planErr := s.resolveModPlans(ctx, modsResult.Mods, cfg, len(modsResult.Mods), nil)
	if canceled != nil {
		emitProgress(onProgress, 0, len(modsResult.Mods), "Dependency check canceled")
		return result, canceled
	}
	if planErr != nil {
		return UpdateResult{}, planErr
	}

	missing, resolvedDeps := s.resolveMissingDependencies(ctx, plans, nil, cfg)
	for _, m := range missing {
		if m.Error != "" {
			result.Errors = append(result.Errors, m.ProjectName+": "+m.Error)
		}
	}

	total := len(resolvedDeps)
	if total == 0 {
		emitProgress(onProgress, 0, 0, "No downloadable missing dependencies")
		return result, nil
	}

	for i, dep := range resolvedDeps {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, i, total, "Dependency install canceled")
			return result, err
		}
		label := dep.info.ProjectName
		if label == "" {
			label = dep.info.FileName
		}
		emitProgress(onProgress, i+1, total, "Installing "+label)
		action, errMsg := s.installResolvedDependency(dep, cfg)
		if action != nil {
			result.Actions = append(result.Actions, *action)
		}
		if errMsg != "" {
			result.Errors = append(result.Errors, errMsg)
		}
	}

	emitProgress(onProgress, total, total, "Dependencies installed")
	return result, nil
}

func (s *ModSync) resolveModPlans(
	ctx context.Context,
	mods []ModEntry,
	cfg AppConfig,
	progressTotal int,
	onProgress ProgressFunc,
) ([]resolvedModPlan, error, error) {
	plans := make([]resolvedModPlan, len(mods))
	for i, mod := range mods {
		if err := ctx.Err(); err != nil {
			emitProgress(onProgress, i, progressTotal, "Compatibility check canceled")
			return plans, err, nil
		}
		if onProgress != nil {
			emitProgress(onProgress, i+1, progressTotal, "Checking "+mod.FileName)
		}

		current, candidates, notFound, err := s.lookupModCandidates(mod, cfg)
		plans[i] = resolvedModPlan{
			mod:        mod,
			current:    current,
			candidates: candidates,
			notFound:   notFound,
			err:        err,
		}
	}

	if strings.TrimSpace(cfg.TargetVersion) == "" || len(plans) == 0 {
		return plans, nil, nil
	}

	var packs []packCandidateSet
	planToPack := make(map[int]int)
	for i, plan := range plans {
		if plan.notFound || plan.err != nil || plan.current == nil || len(plan.candidates) == 0 {
			continue
		}
		planToPack[i] = len(packs)
		packs = append(packs, packCandidateSet{
			fileName:   plan.mod.FileName,
			filePath:   plan.mod.Path,
			current:    plan.current,
			candidates: plan.candidates,
		})
	}

	if len(packs) == 0 {
		return plans, nil, nil
	}

	chosen, conflicts := solveCompatibleModVersions(packs, cfg.Loader, s.fetchFabricMeta)
	for i := range plans {
		packIdx, ok := planToPack[i]
		if !ok {
			continue
		}
		candIdx := chosen[packIdx]
		if candIdx >= 0 && candIdx < len(plans[i].candidates) {
			selected := plans[i].candidates[candIdx]
			plans[i].latest = &selected
			if candIdx > 0 && selected.ID != plans[i].current.ID {
				plans[i].reason = "Adjusted for mod compatibility"
			}
		}
		if reason, hasConflict := conflicts[packIdx]; hasConflict {
			plans[i].conflict = reason
		}
	}

	return plans, nil, nil
}

func (s *ModSync) fetchFabricMeta(version modrinthVersion, localPath string) *fabricModMeta {
	meta, err := s.catalog.VersionFabricMeta(version, localPath)
	if err != nil {
		return nil
	}
	return meta
}

func (s *ModSync) lookupModCandidates(mod ModEntry, cfg AppConfig) (current *modrinthVersion, candidates []modrinthVersion, notFound bool, err error) {
	current, err = s.catalog.VersionByHash(mod.Sha1)
	if err != nil {
		if errors.Is(err, ErrModrinthNotFound) {
			return nil, nil, true, nil
		}
		return nil, nil, false, err
	}

	if strings.TrimSpace(cfg.TargetVersion) == "" {
		return current, nil, false, nil
	}

	versions, vErr := s.catalog.ProjectVersions(current.ProjectID, cfg.TargetVersion, cfg.Loader)
	if vErr != nil {
		return current, nil, false, vErr
	}
	return current, sortPackCandidates(versions, current), false, nil
}

func (s *ModSync) applyResolvedModUpdate(plan resolvedModPlan, cfg AppConfig) (*UpdateAction, string) {
	mod := plan.mod
	if plan.notFound {
		return &UpdateAction{
			FileName: mod.FileName,
			Action:   "skipped",
			Message:  "Not found on Modrinth",
		}, ""
	}
	if plan.err != nil {
		return nil, mod.FileName + ": " + plan.err.Error()
	}
	if plan.conflict != "" {
		return nil, mod.FileName + ": Incompatible with installed mod: " + plan.conflict
	}

	current := plan.current
	latest := plan.latest
	if latest == nil {
		if err := moveToBackup(mod, cfg.BackupDir); err != nil {
			return nil, mod.FileName + ": " + err.Error()
		}
		return &UpdateAction{
			FileName:    mod.FileName,
			Action:      "backed_up",
			FromVersion: current.VersionNumber,
			Message:     "No compatible version, moved to backup",
		}, ""
	}

	if latest.ID == current.ID {
		return &UpdateAction{
			FileName:    mod.FileName,
			Action:      "up_to_date",
			FromVersion: current.VersionNumber,
			ToVersion:   latest.VersionNumber,
			Message:     "Already compatible",
		}, ""
	}

	file, err := selectDownloadFile(*latest)
	if err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}

	targetPath := filepath.Join(cfg.ModsDir, file.Filename)
	if err := downloadAndReplace(s.catalog, file.URL, targetPath, mod.Path); err != nil {
		return nil, mod.FileName + ": " + err.Error()
	}

	action := UpdateAction{
		FileName:    mod.FileName,
		FromVersion: current.VersionNumber,
		ToVersion:   latest.VersionNumber,
	}
	if latest.DatePublished.Before(current.DatePublished) {
		action.Action = "downgraded"
		if plan.reason != "" {
			action.Message = plan.reason
		} else {
			action.Message = "Downgraded to target version"
		}
	} else {
		action.Action = "updated"
		action.Message = "Updated to latest compatible"
	}
	return &action, ""
}

func (s *ModSync) applyBackupRestoreWithActive(mod ModEntry, cfg AppConfig, activePlans []resolvedModPlan) (*UpdateAction, *resolvedModPlan, string) {
	current, candidates, notFound, err := s.lookupModCandidates(mod, cfg)
	if notFound {
		return &UpdateAction{
			FileName: mod.FileName,
			Action:   "skipped",
			Message:  "Backup not on Modrinth",
		}, nil, ""
	}
	if err != nil {
		return nil, nil, mod.FileName + ": " + err.Error()
	}
	if len(candidates) == 0 {
		return nil, nil, ""
	}

	// Pick the newest backup candidate that does not conflict with already-selected active mods.
	var packs []packCandidateSet
	for _, ap := range activePlans {
		if ap.latest == nil || ap.current == nil {
			continue
		}
		packs = append(packs, packCandidateSet{
			fileName:   ap.mod.FileName,
			filePath:   ap.mod.Path,
			current:    ap.current,
			candidates: []modrinthVersion{*ap.latest},
		})
	}
	backupPackIdx := len(packs)
	packs = append(packs, packCandidateSet{
		fileName:   mod.FileName,
		filePath:   mod.Path,
		current:    current,
		candidates: candidates,
	})

	chosen, conflicts := solveCompatibleModVersions(packs, cfg.Loader, s.fetchFabricMeta)
	if _, hasConflict := conflicts[backupPackIdx]; hasConflict {
		return &UpdateAction{
			FileName: mod.FileName,
			Action:   "skipped",
			Message:  "Kept in backup: conflicts with active mods",
		}, nil, ""
	}

	latest := candidates[chosen[backupPackIdx]]
	file, err := selectDownloadFile(latest)
	if err != nil {
		return nil, nil, mod.FileName + ": " + err.Error()
	}

	targetPath := filepath.Join(cfg.ModsDir, file.Filename)
	if err := downloadAndReplace(s.catalog, file.URL, targetPath, ""); err != nil {
		return nil, nil, mod.FileName + ": " + err.Error()
	}

	if err := os.Remove(mod.Path); err != nil {
		return nil, nil, mod.FileName + ": " + err.Error()
	}

	restoredPlan := &resolvedModPlan{
		mod: ModEntry{
			FileName: file.Filename,
			Path:     targetPath,
		},
		current: current,
		latest:  &latest,
	}

	return &UpdateAction{
		FileName:    mod.FileName,
		Action:      "restored",
		FromVersion: current.VersionNumber,
		ToVersion:   latest.VersionNumber,
		Message:     "Restored to mods folder",
	}, restoredPlan, ""
}

const maxAutoDependencies = 16

func (s *ModSync) resolveMissingDependencies(
	ctx context.Context,
	plans []resolvedModPlan,
	extraPresent []string,
	cfg AppConfig,
) ([]MissingDependency, []resolvedMissingDep) {
	if strings.TrimSpace(cfg.TargetVersion) == "" {
		return []MissingDependency{}, nil
	}

	present := make(map[string]bool)
	activePacks := make([]packCandidateSet, 0, len(plans))
	for _, id := range extraPresent {
		if strings.TrimSpace(id) != "" {
			present[id] = true
		}
	}
	for _, p := range plans {
		if p.current != nil && p.current.ProjectID != "" && p.conflict == "" && p.latest != nil {
			present[p.current.ProjectID] = true
			activePacks = append(activePacks, packCandidateSet{
				fileName:   p.mod.FileName,
				filePath:   p.mod.Path,
				current:    p.current,
				candidates: []modrinthVersion{*p.latest},
			})
		}
	}

	type depRequest struct {
		projectID  string
		versionID  string
		requiredBy string
		depth      int
	}

	requiredByMap := make(map[string][]string)
	addRequiredBy := func(projectID, owner string) {
		if owner == "" {
			return
		}
		for _, existing := range requiredByMap[projectID] {
			if existing == owner {
				return
			}
		}
		requiredByMap[projectID] = append(requiredByMap[projectID], owner)
	}

	var queue []depRequest
	queued := make(map[string]bool)

	for _, p := range plans {
		if p.latest == nil || p.conflict != "" {
			continue
		}
		ownerName := p.mod.FileName
		if p.current != nil && strings.TrimSpace(p.current.Name) != "" {
			ownerName = p.current.Name
		}
		for _, dep := range p.latest.Dependencies {
			if dep.DependencyType != "required" || strings.TrimSpace(dep.ProjectID) == "" {
				continue
			}
			if present[dep.ProjectID] {
				continue
			}
			addRequiredBy(dep.ProjectID, ownerName)
			if !queued[dep.ProjectID] {
				queued[dep.ProjectID] = true
				queue = append(queue, depRequest{
					projectID:  dep.ProjectID,
					versionID:  dep.VersionID,
					requiredBy: ownerName,
					depth:      1,
				})
			}
		}
	}

	if len(queue) == 0 {
		return []MissingDependency{}, nil
	}

	missingList := make([]MissingDependency, 0)
	downloadList := make([]resolvedMissingDep, 0)

	for len(queue) > 0 && len(missingList) < maxAutoDependencies {
		if ctx.Err() != nil {
			break
		}
		req := queue[0]
		queue = queue[1:]

		chosen, depErr := s.pickCompatibleDependencyVersion(req.projectID, req.versionID, activePacks, cfg)
		if depErr != nil || chosen == nil {
			errText := "No compatible version found for target release"
			if depErr != nil {
				errText = depErr.Error()
			}
			missingList = append(missingList, MissingDependency{
				ProjectID:   req.projectID,
				ProjectName: req.projectID,
				RequiredBy:  requiredByMap[req.projectID],
				Error:       errText,
			})
			continue
		}

		file, fErr := selectDownloadFile(*chosen)
		if fErr != nil {
			missingList = append(missingList, MissingDependency{
				ProjectID:     req.projectID,
				ProjectName:   req.projectID,
				VersionID:     chosen.ID,
				VersionNumber: chosen.VersionNumber,
				RequiredBy:    requiredByMap[req.projectID],
				Error:         fErr.Error(),
			})
			continue
		}

		present[req.projectID] = true
		activePacks = append(activePacks, packCandidateSet{
			fileName:   file.Filename,
			current:    chosen,
			candidates: []modrinthVersion{*chosen},
		})

		entry := MissingDependency{
			ProjectID:     req.projectID,
			ProjectName:   req.projectID,
			VersionID:     chosen.ID,
			VersionNumber: chosen.VersionNumber,
			FileName:      file.Filename,
			RequiredBy:    requiredByMap[req.projectID],
		}
		idx := len(missingList)
		missingList = append(missingList, entry)
		downloadList = append(downloadList, resolvedMissingDep{
			info:    entry,
			version: chosen,
		})

		if req.depth < 4 {
			depOwner := chosen.Name
			if strings.TrimSpace(depOwner) == "" {
				depOwner = file.Filename
			}
			for _, sub := range chosen.Dependencies {
				if sub.DependencyType != "required" || strings.TrimSpace(sub.ProjectID) == "" {
					continue
				}
				if present[sub.ProjectID] {
					continue
				}
				addRequiredBy(sub.ProjectID, depOwner)
				if !queued[sub.ProjectID] {
					queued[sub.ProjectID] = true
					queue = append(queue, depRequest{
						projectID:  sub.ProjectID,
						versionID:  sub.VersionID,
						requiredBy: depOwner,
						depth:      req.depth + 1,
					})
				}
			}
		}
		_ = idx
	}

	// Enrich human-readable Modrinth project names when available.
	if len(missingList) > 0 {
		ids := make([]string, len(missingList))
		for i, m := range missingList {
			ids[i] = m.ProjectID
		}
		if projects, pErr := s.catalog.ProjectsByIDs(ids); pErr == nil {
			for i := range missingList {
				if proj, exists := projects[missingList[i].ProjectID]; exists && strings.TrimSpace(proj.Title) != "" {
					missingList[i].ProjectName = proj.Title
				}
			}
			for i := range downloadList {
				if proj, exists := projects[downloadList[i].info.ProjectID]; exists && strings.TrimSpace(proj.Title) != "" {
					downloadList[i].info.ProjectName = proj.Title
				}
			}
		}
	}

	return missingList, downloadList
}

func (s *ModSync) pickCompatibleDependencyVersion(
	projectID string,
	pinnedVersionID string,
	activePacks []packCandidateSet,
	cfg AppConfig,
) (*modrinthVersion, error) {
	versions, err := s.catalog.ProjectVersions(projectID, cfg.TargetVersion, cfg.Loader)
	if err != nil {
		return nil, err
	}
	candidates := sortPackCandidates(versions, nil)

	// Prefer a pinned dependency version if it matches target Minecraft version and loader.
	if pinnedVersionID != "" {
		foundInCands := -1
		for i, c := range candidates {
			if c.ID == pinnedVersionID {
				foundInCands = i
				break
			}
		}
		if foundInCands > 0 {
			pinned := candidates[foundInCands]
			reordered := append([]modrinthVersion{pinned}, candidates[:foundInCands]...)
			candidates = append(reordered, candidates[foundInCands+1:]...)
		} else if foundInCands < 0 {
			if pv, vErr := s.catalog.VersionByID(pinnedVersionID); vErr == nil && pv != nil && versionMatchesConfig(*pv, cfg) {
				candidates = append([]modrinthVersion{*pv}, candidates...)
			}
		}
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	testPacks := append([]packCandidateSet(nil), activePacks...)
	depPackIdx := len(testPacks)
	testPacks = append(testPacks, packCandidateSet{
		fileName:   projectID,
		current:    &modrinthVersion{ProjectID: projectID},
		candidates: candidates,
	})

	chosen, conflicts := solveCompatibleModVersions(testPacks, cfg.Loader, s.fetchFabricMeta)
	if reason, bad := conflicts[depPackIdx]; bad {
		return nil, errors.New(reason)
	}
	picked := candidates[chosen[depPackIdx]]
	return &picked, nil
}

func versionMatchesConfig(v modrinthVersion, cfg AppConfig) bool {
	if target := strings.TrimSpace(cfg.TargetVersion); target != "" && len(v.GameVersions) > 0 {
		matchedGame := false
		for _, gv := range v.GameVersions {
			if gv == target {
				matchedGame = true
				break
			}
		}
		if !matchedGame {
			return false
		}
	}
	if cfg.Loader != "" && len(v.Loaders) > 0 {
		matchedLoader := false
		for _, ld := range v.Loaders {
			if strings.EqualFold(ld, string(cfg.Loader)) {
				matchedLoader = true
				break
			}
		}
		if !matchedLoader {
			return false
		}
	}
	return true
}

func (s *ModSync) installResolvedDependency(dep resolvedMissingDep, cfg AppConfig) (*UpdateAction, string) {
	if dep.version == nil {
		return nil, dep.info.ProjectName + ": no compatible dependency version"
	}
	file, err := selectDownloadFile(*dep.version)
	if err != nil {
		return nil, dep.info.ProjectName + ": " + err.Error()
	}

	targetPath := filepath.Join(cfg.ModsDir, file.Filename)
	if _, statErr := os.Stat(targetPath); statErr == nil {
		return &UpdateAction{
			FileName:  file.Filename,
			Action:    "up_to_date",
			ToVersion: dep.version.VersionNumber,
			Message:   "Dependency already present",
		}, ""
	}

	if err := downloadAndReplace(s.catalog, file.URL, targetPath, ""); err != nil {
		return nil, file.Filename + ": " + err.Error()
	}

	reqMsg := "Required dependency installed"
	if len(dep.info.RequiredBy) > 0 {
		reqMsg = "Required by " + strings.Join(dep.info.RequiredBy, ", ")
	}
	return &UpdateAction{
		FileName:  file.Filename,
		Action:    "installed_dep",
		ToVersion: dep.version.VersionNumber,
		Message:   reqMsg,
	}, ""
}

func emitProgress(fn ProgressFunc, current int, total int, message string) {
	if fn != nil {
		fn(current, total, message)
	}
}

func scanModsDir(dir string, missingOK bool) (ScanResult, error) {
	result := ScanResult{
		Mods:                make([]ModEntry, 0),
		Errors:              make([]string, 0),
		BackupMods:          make([]ModEntry, 0),
		MissingDependencies: make([]MissingDependency, 0),
	}

	if strings.TrimSpace(dir) == "" {
		return ScanResult{}, errors.New("mods directory is not set")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if missingOK && os.IsNotExist(err) {
			return result, nil
		}
		return ScanResult{}, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if strings.ToLower(filepath.Ext(name)) != ".jar" {
			continue
		}

		fullPath := filepath.Join(dir, name)
		info, err := entry.Info()
		if err != nil {
			result.Errors = append(result.Errors, name+": "+err.Error())
			continue
		}

		hash, err := hashFileSHA1(fullPath)
		if err != nil {
			result.Errors = append(result.Errors, name+": "+err.Error())
			continue
		}

		result.Mods = append(result.Mods, ModEntry{
			FileName: name,
			Path:     fullPath,
			Sha1:     hash,
			Size:     info.Size(),
		})
	}

	return result, nil
}

func hashFileSHA1(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha1.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func moveToBackup(mod ModEntry, backupDir string) error {
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return err
	}

	targetPath := filepath.Join(backupDir, mod.FileName)
	return os.Rename(mod.Path, targetPath)
}

func downloadAndReplace(catalog ModCatalog, url string, targetPath string, existingPath string) error {
	tmpPath := targetPath + ".tmp"
	if err := catalog.downloadFile(url, tmpPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if existingPath != "" && existingPath != targetPath {
		if err := os.Remove(existingPath); err != nil {
			return err
		}
	}

	return nil
}

func selectDownloadFile(version modrinthVersion) (modrinthFile, error) {
	if len(version.Files) == 0 {
		return modrinthFile{}, fmt.Errorf("no downloadable files")
	}

	for _, file := range version.Files {
		if file.Primary {
			return file, nil
		}
	}

	return version.Files[0], nil
}

func attachBackupInventory(res *ScanResult, cfg AppConfig) {
	if res == nil {
		return
	}
	backups := listBackupMods(cfg)
	res.BackupMods = backups
	res.BackupCount = len(backups)
}

func listBackupMods(cfg AppConfig) []ModEntry {
	dir := resolveBackupDir(cfg.ModsDir, cfg.BackupDir)
	if strings.TrimSpace(dir) == "" {
		return []ModEntry{}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return []ModEntry{}
	}

	backups := make([]ModEntry, 0)
	for _, entry := range entries {
		if entry.IsDir() || strings.ToLower(filepath.Ext(entry.Name())) != ".jar" {
			continue
		}

		name := entry.Name()
		var size int64
		if info, infoErr := entry.Info(); infoErr == nil {
			size = info.Size()
		}
		backups = append(backups, ModEntry{
			FileName: name,
			Path:     filepath.Join(dir, name),
			Size:     size,
		})
	}
	return backups
}
