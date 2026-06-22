package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	modrinthBaseURL = "https://api.modrinth.com/v2"
	cacheTTL        = 10 * time.Minute
)

var ErrModrinthNotFound = errors.New("modrinth: version not found")

type ModrinthClient struct {
	httpClient   *http.Client
	baseURL      string
	limiter      <-chan time.Time
	cacheMu      sync.Mutex
	hashCache    map[string]cachedVersion
	projectCache map[string]cachedVersions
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

type modrinthVersion struct {
	ID            string         `json:"id"`
	ProjectID     string         `json:"project_id"`
	Name          string         `json:"name"`
	VersionNumber string         `json:"version_number"`
	GameVersions  []string       `json:"game_versions"`
	Loaders       []string       `json:"loaders"`
	DatePublished time.Time      `json:"date_published"`
	Files         []modrinthFile `json:"files"`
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

func (c *ModrinthClient) LatestCompatibleVersion(projectID, gameVersion string, loader Loader) (*modrinthVersion, error) {
	versions, err := c.ProjectVersions(projectID, gameVersion, loader)
	if err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return nil, nil
	}

	latest := versions[0]
	for _, candidate := range versions[1:] {
		if candidate.DatePublished.After(latest.DatePublished) {
			latest = candidate
		}
	}

	return &latest, nil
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

	_, err = io.Copy(file, resp.Body)
	return err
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

func encodeQueryList(values []string) string {
	encoded, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}
