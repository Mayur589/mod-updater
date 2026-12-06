package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	modrinthBaseURL  = "https://api.modrinth.com/v2"
	cacheTTL         = 10 * time.Minute
	rangeChunkBytes  = 64 * 1024
	smallJarBytes    = 256 * 1024
	maxFallbackBytes = 32 << 20
)

var ErrModrinthNotFound = errors.New("modrinth: version not found")

type ModrinthClient struct {
	httpClient   *http.Client
	baseURL      string
	limiter      <-chan time.Time
	cacheMu      sync.Mutex
	hashCache    map[string]cachedVersion
	projectCache map[string]cachedVersions
	fabricCache  map[string]cachedFabricMeta
	versionCache map[string]cachedVersion
	metaCache    map[string]cachedProjectMeta
}

type cachedProjectMeta struct {
	project   modrinthProject
	expiresAt time.Time
}

type modrinthProject struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type cachedVersion struct {
	version   *modrinthVersion
	expiresAt time.Time
	notFound  bool
}

type cachedVersions struct {
	versions  []modrinthVersion
	expiresAt time.Time
}

type cachedFabricMeta struct {
	meta      *fabricModMeta
	expiresAt time.Time
}

type modrinthDependency struct {
	VersionID      string `json:"version_id"`
	ProjectID      string `json:"project_id"`
	FileName       string `json:"file_name"`
	DependencyType string `json:"dependency_type"`
}

type modrinthVersion struct {
	ID            string               `json:"id"`
	ProjectID     string               `json:"project_id"`
	Name          string               `json:"name"`
	VersionNumber string               `json:"version_number"`
	VersionType   string               `json:"version_type"`
	GameVersions  []string             `json:"game_versions"`
	Loaders       []string             `json:"loaders"`
	DatePublished time.Time            `json:"date_published"`
	Dependencies  []modrinthDependency `json:"dependencies"`
	Files         []modrinthFile       `json:"files"`
}

type modrinthFile struct {
	URL      string            `json:"url"`
	Filename string            `json:"filename"`
	Primary  bool              `json:"primary"`
	Size     int64             `json:"size"`
	Hashes   map[string]string `json:"hashes"`
}

func NewModrinthClient() *ModrinthClient {
	return &ModrinthClient{
		httpClient:   &http.Client{Timeout: 15 * time.Second},
		baseURL:      modrinthBaseURL,
		limiter:      time.NewTicker(300 * time.Millisecond).C,
		hashCache:    make(map[string]cachedVersion),
		projectCache: make(map[string]cachedVersions),
		fabricCache:  make(map[string]cachedFabricMeta),
		versionCache: make(map[string]cachedVersion),
		metaCache:    make(map[string]cachedProjectMeta),
	}
}

func (c *ModrinthClient) VersionByHash(hash string) (*modrinthVersion, error) {
	hash = strings.ToLower(strings.TrimSpace(hash))
	if hash == "" {
		return nil, errors.New("hash is empty")
	}

	if version, found, notFound := c.getHashCache(hash); found {
		if notFound {
			return nil, ErrModrinthNotFound
		}
		return version, nil
	}

	<-c.limiter

	endpoint, err := url.Parse(c.baseURL + "/version_file/" + url.PathEscape(hash))
	if err != nil {
		return nil, err
	}

	query := endpoint.Query()
	query.Set("algorithm", "sha1")
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}

	var payload modrinthVersion
	status, err := c.doJSON(request, &payload)
	if err != nil {
		if status == http.StatusNotFound {
			c.setHashCache(hash, nil, true)
			return nil, ErrModrinthNotFound
		}
		return nil, err
	}

	c.setHashCache(hash, &payload, false)
	return &payload, nil
}

func (c *ModrinthClient) ProjectVersions(projectID, gameVersion string, loader Loader) ([]modrinthVersion, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, errors.New("project ID is empty")
	}

	cacheKey := fmt.Sprintf("%s|%s|%s", projectID, strings.TrimSpace(gameVersion), loader)
	if versions, found := c.getProjectCache(cacheKey); found {
		return versions, nil
	}

	endpoint, err := url.Parse(c.baseURL + "/project/" + url.PathEscape(projectID) + "/version")
	if err != nil {
		return nil, err
	}

	query := endpoint.Query()
	if strings.TrimSpace(gameVersion) != "" {
		query.Set("game_versions", encodeQueryList([]string{strings.TrimSpace(gameVersion)}))
	}
	if loader != "" {
		query.Set("loaders", encodeQueryList([]string{string(loader)}))
	}
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}

	var payload []modrinthVersion
	if _, err := c.doJSON(request, &payload); err != nil {
		return nil, err
	}

	c.setProjectCache(cacheKey, payload)
	return payload, nil
}

func (c *ModrinthClient) doJSON(request *http.Request, out any) (int, error) {
	request.Header.Set("User-Agent", "mod-updater")
	request.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(request)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		if len(body) > 0 {
			return resp.StatusCode, fmt.Errorf("modrinth: %s", strings.TrimSpace(string(body)))
		}
		return resp.StatusCode, fmt.Errorf("modrinth: status %d", resp.StatusCode)
	}

	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(out); err != nil {
		return resp.StatusCode, err
	}

	return resp.StatusCode, nil
}

func (c *ModrinthClient) downloadFile(url string, destPath string) error {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "mod-updater")

	resp, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("modrinth download: status %d", resp.StatusCode)
	}

	file, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := io.Copy(file, resp.Body); err != nil {
		return err
	}
	return nil
}

// VersionFabricMeta reads fabric.mod.json from a local jar path when matching current,
// or streams only the needed zip directory/metadata ranges from Modrinth CDN.
func (c *ModrinthClient) VersionFabricMeta(version modrinthVersion, localPath string) (*fabricModMeta, error) {
	if version.ID != "" {
		if meta, ok := c.getFabricCache(version.ID); ok {
			return meta, nil
		}
	}

	if strings.TrimSpace(localPath) != "" {
		if meta, err := readFabricModMetaFile(localPath); err == nil {
			if version.ID != "" {
				c.setFabricCache(version.ID, meta)
			}
			return meta, nil
		}
	}

	file, err := selectDownloadFile(version)
	if err != nil || strings.TrimSpace(file.URL) == "" {
		return nil, err
	}

	meta, err := c.fetchFabricMetaFromURL(file.URL, file.Size)
	if err == nil && version.ID != "" {
		c.setFabricCache(version.ID, meta)
	}
	return meta, err
}

func (c *ModrinthClient) fetchFabricMetaFromURL(jarURL string, knownSize int64) (*fabricModMeta, error) {
	size := knownSize
	if size <= 0 {
		headReq, err := http.NewRequest(http.MethodHead, jarURL, nil)
		if err == nil {
			headReq.Header.Set("User-Agent", "mod-updater")
			if resp, headErr := c.httpClient.Do(headReq); headErr == nil {
				_ = resp.Body.Close()
				if cl, parseErr := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64); parseErr == nil && cl > 0 {
					size = cl
				}
			}
		}
	}

	if size > smallJarBytes {
		rr := &httpRangeReaderAt{
			client: c.httpClient,
			url:    jarURL,
			size:   size,
			chunks: make(map[int64][]byte),
		}
		zr, err := zip.NewReader(rr, size)
		if err == nil {
			return readFabricModMetaFromZip(zr)
		}
		if rr.fullBuf != nil {
			zr2, zerr := zip.NewReader(bytes.NewReader(rr.fullBuf), int64(len(rr.fullBuf)))
			if zerr == nil {
				return readFabricModMetaFromZip(zr2)
			}
		}
	}

	req, err := http.NewRequest(http.MethodGet, jarURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mod-updater")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("modrinth metadata download: status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFallbackBytes))
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	return readFabricModMetaFromZip(zr)
}

type httpRangeReaderAt struct {
	client  *http.Client
	url     string
	size    int64
	mu      sync.Mutex
	chunks  map[int64][]byte
	fullBuf []byte
}

func (r *httpRangeReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("negative offset")
	}
	if off >= r.size {
		return 0, io.EOF
	}
	targetLen := len(p)
	if off+int64(targetLen) > r.size {
		targetLen = int(r.size - off)
	}

	written := 0
	for written < targetLen {
		curOff := off + int64(written)
		chunkStart := (curOff / rangeChunkBytes) * rangeChunkBytes
		chunk, err := r.getChunk(chunkStart)
		if err != nil {
			return written, err
		}
		inChunk := int(curOff - chunkStart)
		if inChunk >= len(chunk) {
			return written, io.EOF
		}
		n := copy(p[written:targetLen], chunk[inChunk:])
		written += n
	}

	if written < len(p) {
		return written, io.EOF
	}
	return written, nil
}

func (r *httpRangeReaderAt) getChunk(chunkStart int64) ([]byte, error) {
	r.mu.Lock()
	if r.fullBuf != nil {
		end := chunkStart + rangeChunkBytes
		if end > int64(len(r.fullBuf)) {
			end = int64(len(r.fullBuf))
		}
		slice := r.fullBuf[chunkStart:end]
		r.mu.Unlock()
		return slice, nil
	}
	if chunk, ok := r.chunks[chunkStart]; ok {
		r.mu.Unlock()
		return chunk, nil
	}
	r.mu.Unlock()

	chunkEnd := chunkStart + rangeChunkBytes - 1
	if chunkEnd >= r.size {
		chunkEnd = r.size - 1
	}

	req, err := http.NewRequest(http.MethodGet, r.url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mod-updater")
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", chunkStart, chunkEnd))

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxFallbackBytes))
		if err != nil {
			return nil, err
		}
		r.mu.Lock()
		r.fullBuf = data
		r.mu.Unlock()
		return r.getChunk(chunkStart)
	}
	if resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("range request failed: status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, rangeChunkBytes+1024))
	if err != nil {
		return nil, err
	}

	r.mu.Lock()
	r.chunks[chunkStart] = data
	r.mu.Unlock()
	return data, nil
}

func (c *ModrinthClient) getFabricCache(versionID string) (*fabricModMeta, bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	cached, ok := c.fabricCache[versionID]
	if !ok {
		return nil, false
	}
	if time.Now().After(cached.expiresAt) {
		delete(c.fabricCache, versionID)
		return nil, false
	}
	return cached.meta, true
}

func (c *ModrinthClient) setFabricCache(versionID string, meta *fabricModMeta) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	c.fabricCache[versionID] = cachedFabricMeta{
		meta:      meta,
		expiresAt: time.Now().Add(cacheTTL),
	}
}

func (c *ModrinthClient) getHashCache(hash string) (*modrinthVersion, bool, bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	cached, ok := c.hashCache[hash]
	if !ok {
		return nil, false, false
	}
	if time.Now().After(cached.expiresAt) {
		delete(c.hashCache, hash)
		return nil, false, false
	}

	return cached.version, true, cached.notFound
}

func (c *ModrinthClient) setHashCache(hash string, version *modrinthVersion, notFound bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	c.hashCache[hash] = cachedVersion{
		version:   version,
		notFound:  notFound,
		expiresAt: time.Now().Add(cacheTTL),
	}
}

func (c *ModrinthClient) getProjectCache(key string) ([]modrinthVersion, bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	cached, ok := c.projectCache[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(cached.expiresAt) {
		delete(c.projectCache, key)
		return nil, false
	}

	return cached.versions, true
}

func (c *ModrinthClient) setProjectCache(key string, versions []modrinthVersion) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	c.projectCache[key] = cachedVersions{
		versions:  versions,
		expiresAt: time.Now().Add(cacheTTL),
	}
}

// VersionByID fetches a specific Modrinth version by ID with in-memory TTL caching.
func (c *ModrinthClient) VersionByID(versionID string) (*modrinthVersion, error) {
	versionID = strings.TrimSpace(versionID)
	if versionID == "" {
		return nil, errors.New("version ID is empty")
	}

	c.cacheMu.Lock()
	if cached, ok := c.versionCache[versionID]; ok && !time.Now().After(cached.expiresAt) {
		c.cacheMu.Unlock()
		if cached.notFound {
			return nil, ErrModrinthNotFound
		}
		return cached.version, nil
	}
	c.cacheMu.Unlock()

	endpoint, err := url.Parse(c.baseURL + "/version/" + url.PathEscape(versionID))
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}

	var payload modrinthVersion
	status, err := c.doJSON(req, &payload)
	if err != nil {
		if status == http.StatusNotFound {
			c.cacheMu.Lock()
			c.versionCache[versionID] = cachedVersion{notFound: true, expiresAt: time.Now().Add(cacheTTL)}
			c.cacheMu.Unlock()
			return nil, ErrModrinthNotFound
		}
		return nil, err
	}

	c.cacheMu.Lock()
	c.versionCache[versionID] = cachedVersion{version: &payload, expiresAt: time.Now().Add(cacheTTL)}
	c.cacheMu.Unlock()
	return &payload, nil
}

// ProjectsByIDs fetches project titles for a batch of Modrinth project IDs.
func (c *ModrinthClient) ProjectsByIDs(ids []string) (map[string]modrinthProject, error) {
	result := make(map[string]modrinthProject, len(ids))
	missing := make([]string, 0, len(ids))

	c.cacheMu.Lock()
	now := time.Now()
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if cached, ok := c.metaCache[id]; ok && !now.After(cached.expiresAt) {
			result[id] = cached.project
			continue
		}
		missing = append(missing, id)
	}
	c.cacheMu.Unlock()

	if len(missing) == 0 {
		return result, nil
	}

	endpoint, err := url.Parse(c.baseURL + "/projects")
	if err != nil {
		return result, err
	}
	q := endpoint.Query()
	q.Set("ids", encodeQueryList(missing))
	endpoint.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return result, err
	}

	var projects []modrinthProject
	if _, err := c.doJSON(req, &projects); err != nil {
		return result, err
	}

	c.cacheMu.Lock()
	exp := time.Now().Add(cacheTTL)
	for _, p := range projects {
		result[p.ID] = p
		c.metaCache[p.ID] = cachedProjectMeta{project: p, expiresAt: exp}
	}
	c.cacheMu.Unlock()
	return result, nil
}

func encodeQueryList(values []string) string {
	encoded, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}
