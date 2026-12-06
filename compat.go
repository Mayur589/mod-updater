package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

type fabricConstraintList []string

func (l *fabricConstraintList) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*l = nil
		return nil
	}
	if trimmed[0] == '[' {
		var arr []string
		if err := json.Unmarshal(trimmed, &arr); err != nil {
			return err
		}
		*l = arr
		return nil
	}
	var single string
	if err := json.Unmarshal(trimmed, &single); err != nil {
		return err
	}
	*l = []string{single}
	return nil
}

type fabricModJSON struct {
	ID        string                          `json:"id"`
	Version   string                          `json:"version"`
	Provides  []string                        `json:"provides"`
	Depends   map[string]fabricConstraintList `json:"depends"`
	Breaks    map[string]fabricConstraintList `json:"breaks"`
	Conflicts map[string]fabricConstraintList `json:"conflicts"`
}

type fabricModMeta struct {
	ID        string
	Version   string
	Provides  []string
	Depends   map[string][]string
	Breaks    map[string][]string
	Conflicts map[string][]string
	Bundled   map[string]string
}

func (m *fabricModMeta) versionForID(modID string) (string, bool) {
	if m == nil {
		return "", false
	}
	if strings.EqualFold(m.ID, modID) {
		return m.Version, true
	}
	for _, alias := range m.Provides {
		if strings.EqualFold(alias, modID) {
			return m.Version, true
		}
	}
	if v, ok := m.Bundled[strings.ToLower(modID)]; ok {
		return v, true
	}
	return "", false
}

func readFabricModMetaFile(jarPath string) (*fabricModMeta, error) {
	reader, err := zip.OpenReader(jarPath)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return readFabricModMetaFromZip(&reader.Reader)
}

func readFabricModMetaFromZip(zr *zip.Reader) (*fabricModMeta, error) {
	var raw fabricModJSON
	found := false
	bundled := make(map[string]string)

	for _, file := range zr.File {
		name := file.Name
		if name == "fabric.mod.json" {
			rc, err := file.Open()
			if err != nil {
				return nil, err
			}
			err = json.NewDecoder(rc).Decode(&raw)
			_ = rc.Close()
			if err != nil {
				return nil, err
			}
			found = true
			continue
		}

		// Capture nested Jar-in-Jar module IDs (for example fabric-api submodules).
		if strings.HasPrefix(name, "META-INF/jars/") && strings.HasSuffix(strings.ToLower(name), ".jar") && file.UncompressedSize64 < 4<<20 {
			readNestedFabricID(file, bundled)
		}
	}

	if !found || strings.TrimSpace(raw.ID) == "" {
		return nil, nil
	}

	return &fabricModMeta{
		ID:        raw.ID,
		Version:   raw.Version,
		Provides:  raw.Provides,
		Depends:   toConstraintMap(raw.Depends),
		Breaks:    toConstraintMap(raw.Breaks),
		Conflicts: toConstraintMap(raw.Conflicts),
		Bundled:   bundled,
	}, nil
}

func readNestedFabricID(file *zip.File, out map[string]string) {
	rc, err := file.Open()
	if err != nil {
		return
	}
	defer rc.Close()

	data, err := io.ReadAll(io.LimitReader(rc, 4<<20))
	if err != nil {
		return
	}
	nestedZip, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return
	}
	for _, nf := range nestedZip.File {
		if nf.Name != "fabric.mod.json" {
			continue
		}
		nrc, err := nf.Open()
		if err != nil {
			return
		}
		var sub fabricModJSON
		err = json.NewDecoder(nrc).Decode(&sub)
		_ = nrc.Close()
		if err == nil && strings.TrimSpace(sub.ID) != "" {
			out[strings.ToLower(strings.TrimSpace(sub.ID))] = sub.Version
		}
		return
	}
}

func toConstraintMap(src map[string]fabricConstraintList) map[string][]string {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string][]string, len(src))
	for k, v := range src {
		out[strings.ToLower(strings.TrimSpace(k))] = []string(v)
	}
	return out
}

type fabricVersion struct {
	components []int
	prerelease string
	raw        string
	isSemver   bool
}

func parseFabricVersion(raw string) fabricVersion {
	trimmed := strings.TrimSpace(raw)
	if plusIdx := strings.IndexByte(trimmed, '+'); plusIdx >= 0 {
		trimmed = trimmed[:plusIdx]
	}

	var prerelease string
	if dashIdx := strings.IndexByte(trimmed, '-'); dashIdx >= 0 {
		prerelease = trimmed[dashIdx+1:]
		trimmed = trimmed[:dashIdx]
	}

	if trimmed == "" {
		return fabricVersion{raw: raw}
	}

	parts := strings.Split(trimmed, ".")
	nums := make([]int, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			return fabricVersion{raw: raw}
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return fabricVersion{raw: raw}
		}
		nums = append(nums, n)
	}

	return fabricVersion{
		components: nums,
		prerelease: prerelease,
		raw:        raw,
		isSemver:   true,
	}
}

func compareFabricVersions(a, b fabricVersion) int {
	if !a.isSemver || !b.isSemver {
		return strings.Compare(strings.TrimSpace(a.raw), strings.TrimSpace(b.raw))
	}

	maxLen := len(a.components)
	if len(b.components) > maxLen {
		maxLen = len(b.components)
	}
	for i := 0; i < maxLen; i++ {
		av := 0
		if i < len(a.components) {
			av = a.components[i]
		}
		bv := 0
		if i < len(b.components) {
			bv = b.components[i]
		}
		if av != bv {
			if av < bv {
				return -1
			}
			return 1
		}
	}

	if a.prerelease == b.prerelease {
		return 0
	}
	if a.prerelease == "" {
		return 1
	}
	if b.prerelease == "" {
		return -1
	}
	return comparePrerelease(a.prerelease, b.prerelease)
}

func comparePrerelease(a, b string) int {
	ap := strings.Split(a, ".")
	bp := strings.Split(b, ".")
	maxLen := len(ap)
	if len(bp) > maxLen {
		maxLen = len(bp)
	}
	for i := 0; i < maxLen; i++ {
		if i >= len(ap) {
			return -1
		}
		if i >= len(bp) {
			return 1
		}
		an, aErr := strconv.Atoi(ap[i])
		bn, bErr := strconv.Atoi(bp[i])
		switch {
		case aErr == nil && bErr == nil:
			if an != bn {
				if an < bn {
					return -1
				}
				return 1
			}
		case aErr == nil:
			return -1
		case bErr == nil:
			return 1
		default:
			if ap[i] != bp[i] {
				if ap[i] < bp[i] {
					return -1
				}
				return 1
			}
		}
	}
	return 0
}

// matchesFabricConstraints returns true if version matches any predicate in the list (logical OR).
func matchesFabricConstraints(version string, predicates []string) bool {
	if len(predicates) == 0 {
		return true
	}
	v := parseFabricVersion(version)
	for _, pred := range predicates {
		if matchesFabricAndClause(v, pred) {
			return true
		}
	}
	return false
}

func matchesFabricAndClause(v fabricVersion, expr string) bool {
	tokens := strings.Fields(strings.TrimSpace(expr))
	if len(tokens) == 0 {
		return true
	}
	for _, tok := range tokens {
		if !matchesSingleFabricPredicate(v, tok) {
			return false
		}
	}
	return true
}

func matchesSingleFabricPredicate(v fabricVersion, pred string) bool {
	p := strings.TrimSpace(pred)
	if p == "" || p == "*" {
		return true
	}

	for _, op := range []string{">=", "<=", "==", "!=", ">", "<", "=", "~", "^"} {
		if strings.HasPrefix(p, op) {
			targetStr := strings.TrimSpace(p[len(op):])
			return compareWithOp(v, op, targetStr)
		}
	}

	return matchesWildcardOrExact(v, p)
}

func compareWithOp(v fabricVersion, op string, targetStr string) bool {
	if targetStr == "*" {
		return true
	}

	if op == "~" || op == "^" {
		return matchesRangeBound(v, op, targetStr)
	}

	// Handle wildcard suffixes in comparisons (e.g. <=26.3.x or =0.9.x).
	if strings.HasSuffix(targetStr, ".x") || strings.HasSuffix(targetStr, ".X") || strings.HasSuffix(targetStr, ".*") {
		if op == "=" || op == "==" {
			return matchesWildcardOrExact(v, targetStr)
		}
	}

	t := parseFabricVersion(targetStr)
	cmp := compareFabricVersions(v, t)
	switch op {
	case ">=":
		return cmp >= 0
	case "<=":
		return cmp <= 0
	case ">":
		return cmp > 0
	case "<":
		return cmp < 0
	case "=", "==":
		return cmp == 0
	case "!=":
		return cmp != 0
	default:
		return false
	}
}

func matchesWildcardOrExact(v fabricVersion, pattern string) bool {
	cleaned := pattern
	if plusIdx := strings.IndexByte(cleaned, '+'); plusIdx >= 0 {
		cleaned = cleaned[:plusIdx]
	}
	parts := strings.Split(cleaned, ".")
	if len(parts) > 0 {
		last := strings.ToLower(parts[len(parts)-1])
		if last == "x" || last == "*" {
			prefixParts := parts[:len(parts)-1]
			if len(prefixParts) == 0 {
				return true
			}
			lower := parseFabricVersion(strings.Join(prefixParts, "."))
			upperComps := append([]int(nil), lower.components...)
			upperComps[len(upperComps)-1]++
			upper := fabricVersion{components: upperComps, isSemver: lower.isSemver}
			return lower.isSemver && v.isSemver && compareFabricVersions(v, lower) >= 0 && compareFabricVersions(v, upper) < 0
		}
	}
	return compareFabricVersions(v, parseFabricVersion(pattern)) == 0
}

func matchesRangeBound(v fabricVersion, op string, targetStr string) bool {
	t := parseFabricVersion(targetStr)
	if !t.isSemver || !v.isSemver || len(t.components) == 0 {
		return compareFabricVersions(v, t) >= 0
	}
	if compareFabricVersions(v, t) < 0 {
		return false
	}
	upperComps := append([]int(nil), t.components...)
	if op == "~" {
		if len(upperComps) >= 2 {
			upperComps = upperComps[:2]
			upperComps[1]++
		} else {
			upperComps[0]++
		}
	} else {
		// ^ keeps major fixed when major > 0, or minor fixed when major == 0.
		if upperComps[0] > 0 || len(upperComps) == 1 {
			upperComps = []int{upperComps[0] + 1}
		} else {
			upperComps = []int{0, upperComps[1] + 1}
		}
	}
	upper := fabricVersion{components: upperComps, isSemver: true}
	return compareFabricVersions(v, upper) < 0
}

type packCandidateSet struct {
	fileName   string
	filePath   string
	current    *modrinthVersion
	currentIdx int
	candidates []modrinthVersion
}

type packConflict struct {
	modA   int
	modB   int
	reason string
}

type compatSearchState struct {
	indices []int
	cost    int
}

func versionTypeRank(versionType string, preferPrerelease bool) int {
	switch strings.ToLower(strings.TrimSpace(versionType)) {
	case "", "release":
		return 0
	case "beta":
		if preferPrerelease {
			return 0
		}
		return 1
	case "alpha":
		if preferPrerelease {
			return 0
		}
		return 2
	default:
		return 1
	}
}

func sortPackCandidates(versions []modrinthVersion, current *modrinthVersion) []modrinthVersion {
	if len(versions) <= 1 {
		return append([]modrinthVersion(nil), versions...)
	}

	sorted := append([]modrinthVersion(nil), versions...)
	// Keep release builds prioritized when selecting updates so beta builds do not surprise stable packs
	// unless the user only has prereleases available or already runs an unlisted prerelease-only channel.
	_ = current
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			ri := versionTypeRank(sorted[i].VersionType, false)
			rj := versionTypeRank(sorted[j].VersionType, false)
			swap := false
			if rj < ri {
				swap = true
			} else if rj == ri && sorted[j].DatePublished.After(sorted[i].DatePublished) {
				swap = true
			}
			if swap {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}

func solveCompatibleModVersions(
	packs []packCandidateSet,
	loader Loader,
	getMeta func(modrinthVersion, string) *fabricModMeta,
) ([]int, map[int]string) {
	n := len(packs)
	if n == 0 {
		return nil, nil
	}

	initial := make([]int, n)
	for i := range packs {
		if len(packs[i].candidates) == 0 {
			initial[i] = -1
		}
	}

	metaCache := make(map[string]*fabricModMeta)
	lookupMeta := func(idx int, v modrinthVersion) *fabricModMeta {
		if v.ID != "" {
			if m, ok := metaCache[v.ID]; ok {
				return m
			}
		}
		localPath := ""
		if packs[idx].current != nil && packs[idx].current.ID == v.ID {
			localPath = packs[idx].currentPathHint()
		}
		var m *fabricModMeta
		if getMeta != nil {
			m = getMeta(v, localPath)
		}
		if v.ID != "" {
			metaCache[v.ID] = m
		}
		return m
	}

	// Map each Modrinth project_id present in the pack to its index(es) for quick dependency checks.
	byProject := make(map[string][]int)
	for i, p := range packs {
		if p.current != nil && p.current.ProjectID != "" {
			byProject[p.current.ProjectID] = append(byProject[p.current.ProjectID], i)
		}
	}

	evaluateState := func(indices []int) []packConflict {
		var conflicts []packConflict

		metas := make([]*fabricModMeta, n)
		if loader == LoaderFabric {
			for i, idx := range indices {
				if idx < 0 {
					continue
				}
				metas[i] = lookupMeta(i, packs[i].candidates[idx])
			}
		}

		for i := 0; i < n; i++ {
			if indices[i] < 0 {
				continue
			}
			vi := packs[i].candidates[indices[i]]
			mi := metas[i]

			// 1. Check Modrinth version dependencies.
			for _, dep := range vi.Dependencies {
				if dep.ProjectID == "" {
					continue
				}
				targets := byProject[dep.ProjectID]
				for _, j := range targets {
					if j == i || indices[j] < 0 {
						continue
					}
					vj := packs[j].candidates[indices[j]]
					switch dep.DependencyType {
					case "incompatible":
						conflicts = append(conflicts, packConflict{
							modA:   i,
							modB:   j,
							reason: fmt.Sprintf("%s conflicts with %s", displayModLabel(packs[i], mi), displayModLabel(packs[j], metas[j])),
						})
					case "required":
						// Respect exact Modrinth version pin when Fabric metadata isn't available to verify compatibility itself.
						if dep.VersionID != "" && vj.ID != dep.VersionID && (mi == nil || metas[j] == nil) {
							conflicts = append(conflicts, packConflict{
								modA:   i,
								modB:   j,
								reason: fmt.Sprintf("%s requires %s (%s)", displayModLabel(packs[i], mi), displayModLabel(packs[j], metas[j]), dep.VersionID),
							})
						}
					}
				}
			}

			// 2. Check Fabric loader metadata (depends / breaks / conflicts).
			if mi == nil {
				continue
			}
			for j := 0; j < n; j++ {
				if j == i || indices[j] < 0 {
					continue
				}
				mj := metas[j]
				if mj == nil {
					continue
				}

				for depID, preds := range mi.Depends {
					if ver, ok := mj.versionForID(depID); ok {
						if !matchesFabricConstraints(ver, preds) {
							conflicts = append(conflicts, packConflict{
								modA:   i,
								modB:   j,
								reason: fmt.Sprintf("%s (%s) requires %s %s, but %s is selected", mi.ID, vi.VersionNumber, depID, strings.Join(preds, " or "), ver),
							})
						}
					}
				}
				for breakID, preds := range mi.Breaks {
					if ver, ok := mj.versionForID(breakID); ok {
						if matchesFabricConstraints(ver, preds) {
							conflicts = append(conflicts, packConflict{
								modA:   i,
								modB:   j,
								reason: fmt.Sprintf("%s (%s) is incompatible with %s %s (conflicts with %s)", mi.ID, vi.VersionNumber, breakID, strings.Join(preds, " or "), ver),
							})
						}
					}
				}
				for confID, preds := range mi.Conflicts {
					if ver, ok := mj.versionForID(confID); ok {
						if matchesFabricConstraints(ver, preds) {
							conflicts = append(conflicts, packConflict{
								modA:   i,
								modB:   j,
								reason: fmt.Sprintf("%s (%s) conflicts with %s %s (present: %s)", mi.ID, vi.VersionNumber, confID, strings.Join(preds, " or "), ver),
							})
						}
					}
				}
			}
		}

		return conflicts
	}

	const maxStates = 128
	const maxPerModIdx = 15

	stateKey := func(indices []int) string {
		var b strings.Builder
		for i, idx := range indices {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.Itoa(idx))
		}
		return b.String()
	}

	queue := []compatSearchState{{indices: initial, cost: 0}}
	visited := map[string]bool{stateKey(initial): true}
	var bestInitialConflicts []packConflict

	for step := 0; len(queue) > 0 && step < maxStates; step++ {
		// Pop minimum-cost state cleanly.
		bestPos := 0
		for k := 1; k < len(queue); k++ {
			if queue[k].cost < queue[bestPos].cost {
				bestPos = k
			}
		}
		curr := queue[bestPos]
		queue = append(queue[:bestPos], queue[bestPos+1:]...)

		conflicts := evaluateState(curr.indices)
		if step == 0 {
			bestInitialConflicts = conflicts
		}
		if len(conflicts) == 0 {
			return curr.indices, nil
		}

		first := conflicts[0]
		candidatesToTry := []int{first.modA, first.modB}

		// Also enqueue any exact Modrinth pinned version jump if present in candidates.
		for _, modIdx := range candidatesToTry {
			idx := curr.indices[modIdx]
			if idx < 0 {
				continue
			}
			// Normal +1 step to next compatible candidate.
			nextIdx := idx + 1
			if nextIdx < len(packs[modIdx].candidates) && nextIdx <= maxPerModIdx {
				nextIndices := append([]int(nil), curr.indices...)
				nextIndices[modIdx] = nextIdx
				k := stateKey(nextIndices)
				if !visited[k] {
					visited[k] = true
					queue = append(queue, compatSearchState{indices: nextIndices, cost: curr.cost + 1})
				}
			}
		}

		// Check if either conflicting mod references a specific pinned version_id on the other.
		for _, pair := range [][2]int{{first.modA, first.modB}, {first.modB, first.modA}} {
			owner, target := pair[0], pair[1]
			vOwner := packs[owner].candidates[curr.indices[owner]]
			targetProj := ""
			if packs[target].current != nil {
				targetProj = packs[target].current.ProjectID
			}
			if targetProj == "" {
				continue
			}
			for _, dep := range vOwner.Dependencies {
				if dep.DependencyType == "required" && dep.ProjectID == targetProj && dep.VersionID != "" {
					for pinIdx, cand := range packs[target].candidates {
						if cand.ID == dep.VersionID && pinIdx != curr.indices[target] {
							nextIndices := append([]int(nil), curr.indices...)
							nextIndices[target] = pinIdx
							k := stateKey(nextIndices)
							if !visited[k] {
								visited[k] = true
								queue = append(queue, compatSearchState{indices: nextIndices, cost: curr.cost + pinIdx})
							}
						}
					}
				}
			}
		}
	}

	conflictMsgs := make(map[int]string)
	for _, c := range bestInitialConflicts {
		if _, ok := conflictMsgs[c.modA]; !ok {
			conflictMsgs[c.modA] = c.reason
		}
		if _, ok := conflictMsgs[c.modB]; !ok {
			conflictMsgs[c.modB] = c.reason
		}
	}
	return initial, conflictMsgs
}

func (p packCandidateSet) currentPathHint() string {
	return p.filePath
}

func displayModLabel(p packCandidateSet, meta *fabricModMeta) string {
	if meta != nil && meta.ID != "" {
		return meta.ID
	}
	base := strings.TrimSuffix(filepath.Base(p.fileName), ".jar")
	if base != "" {
		return base
	}
	return "mod"
}
