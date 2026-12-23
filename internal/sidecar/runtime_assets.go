package sidecar

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	runtimeAssetManifestSchemaVersion = 1
	runtimeAssetReadyMarker           = ".gomoufox-runtime-ready"
	playwrightDriverNodeVersion       = "24.19.0"
	playwrightCoreArchiveMaxBytes     = 32 << 20
	playwrightCoreExtractedMaxBytes   = 64 << 20
	playwrightCoreMaxEntries          = 4096
	playwrightNodeArchiveMaxBytes     = 128 << 20
	playwrightNodeBinaryMaxBytes      = 192 << 20
)

var (
	installPlaywrightDriverForRuntime = installRuntimePlaywrightDriver
	installCamoufoxBrowserForRuntime  = installRuntimeCamoufoxBrowser
	runtimeAssetHTTPClient            = http.DefaultClient
	camoufoxReleaseAssetBaseURL       = "https://github.com/daijro/camoucat/releases/download"
	// The package digest is npm's dist.integrity SHA-512 for
	// playwright-core@1.62.1. Node 24.19.0 and the per-platform SHA-256 values
	// come from Playwright v1.62.1 / playwright-go v0.6201.1 and Node's signed
	// SHASUMS256.txt release manifest.
	playwrightCorePackageURL     = "https://registry.npmjs.org/playwright-core/-/playwright-core-1.62.1.tgz"
	playwrightCorePackageSHA512  = "c0f612c0404963d187ada2125eacaab71d276b42e93b75c45fb8cd0e19ed6dec7bb73512ee42e766c3a516bb85241e078bfae10cc8d71aa1dec0367af2761957"
	playwrightNodeReleaseBaseURL = "https://nodejs.org/dist"
	playwrightNodeAssets         = map[string]playwrightNodeAsset{
		"darwin/arm64": {
			Filename: "node-v24.19.0-darwin-arm64.tar.gz",
			SHA256:   "8294b7aa9b03997481c06babf1e8b270c859358f27da57a11509afe537ac381d",
		},
		"linux/amd64": {
			Filename: "node-v24.19.0-linux-x64.tar.gz",
			SHA256:   "f625d97cd707df4ff96254916fbc5ff014f09c09effe5a1e0ca8f6d41a8789d4",
		},
	}
	runtimeAssetFiles = runtimeAssetFileOperations{
		stat:         os.Stat,
		lstat:        os.Lstat,
		readFile:     os.ReadFile,
		writeFile:    os.WriteFile,
		mkdirAll:     os.MkdirAll,
		mkdirTemp:    os.MkdirTemp,
		remove:       os.Remove,
		removeAll:    os.RemoveAll,
		rename:       os.Rename,
		symlink:      os.Symlink,
		open:         os.Open,
		openFile:     os.OpenFile,
		create:       os.Create,
		walkDir:      filepath.WalkDir,
		abs:          filepath.Abs,
		evalSymlinks: filepath.EvalSymlinks,
		rel:          filepath.Rel,
	}
	runtimeAssetCopy      = io.Copy
	runtimeAssetCopyN     = io.CopyN
	runtimeAssetCloseFile = func(file *os.File) error { return file.Close() }
)

type runtimeAssetFileOperations struct {
	stat         func(string) (os.FileInfo, error)
	lstat        func(string) (os.FileInfo, error)
	readFile     func(string) ([]byte, error)
	writeFile    func(string, []byte, os.FileMode) error
	mkdirAll     func(string, os.FileMode) error
	mkdirTemp    func(string, string) (string, error)
	remove       func(string) error
	removeAll    func(string) error
	rename       func(string, string) error
	symlink      func(string, string) error
	open         func(string) (*os.File, error)
	openFile     func(string, int, os.FileMode) (*os.File, error)
	create       func(string) (*os.File, error)
	walkDir      func(string, fs.WalkDirFunc) error
	abs          func(string) (string, error)
	evalSymlinks func(string) (string, error)
	rel          func(string, string) (string, error)
}

type playwrightNodeAsset struct {
	Filename string
	SHA256   string
}

type RuntimeAssetKind string

const (
	RuntimeAssetNodeJS            RuntimeAssetKind = "nodejs"
	RuntimeAssetLaunchServerJS    RuntimeAssetKind = "launch-server-js"
	RuntimeAssetPlaywrightPackage RuntimeAssetKind = "playwright-package"
	RuntimeAssetCamoufoxBrowser   RuntimeAssetKind = "camoufox-browser"
)

type RuntimeAssetManifest struct {
	SchemaVersion     int                  `json:"schema_version"`
	Runtime           string               `json:"runtime"`
	CamoufoxVersion   string               `json:"camoufox_version"`
	PlaywrightVersion string               `json:"playwright_version"`
	GeneratedAt       string               `json:"generated_at,omitempty"`
	Assets            []RuntimeAssetRecord `json:"assets"`
}

type RuntimeAssetRecord struct {
	Name    string           `json:"name"`
	Kind    RuntimeAssetKind `json:"kind"`
	GOOS    string           `json:"goos"`
	GOARCH  string           `json:"goarch"`
	Path    string           `json:"path"`
	SHA256  string           `json:"sha256"`
	Size    int64            `json:"size,omitempty"`
	Source  string           `json:"source,omitempty"`
	License string           `json:"license,omitempty"`
}

type RuntimeRoot struct {
	Root                 string
	ManifestPath         string
	PlaywrightDriverDir  string
	NodeJS               string
	LaunchServerJS       string
	PlaywrightPackageDir string
	PlaywrightCoreModule string
	BrowserExecutable    string
	BrowserResourcesDir  string
	ReadyMarkerPath      string
}

func RuntimeAssetCacheRoot(cacheDir, goos, goarch string) RuntimeRoot {
	if cacheDir == "" {
		cacheDir = DefaultCacheDir()
	}
	if goos == "" {
		goos = runtime.GOOS
	}
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	root := filepath.Join(cacheDir, "runtime", "v1", CamoufoxBinaryVersion, goos+"-"+goarch)
	return runtimeRootAtPath(root, goos)
}

func runtimeRootAtPath(root, goos string) RuntimeRoot {
	node := "node"
	if goos == "windows" {
		node = "node.exe"
	}
	browser := "camoufox"
	if goos == "windows" {
		browser = "camoufox.exe"
	}
	return RuntimeRoot{
		Root:                 root,
		ManifestPath:         filepath.Join(root, "manifest.json"),
		PlaywrightDriverDir:  filepath.Join(root, "playwright"),
		NodeJS:               filepath.Join(root, "playwright", node),
		LaunchServerJS:       filepath.Join(root, "camoufox", "launchServer.js"),
		PlaywrightPackageDir: filepath.Join(root, "playwright", "package"),
		PlaywrightCoreModule: filepath.Join(root, "camoufox", "node_modules", "playwright-core"),
		BrowserExecutable:    filepath.Join(root, "camoufox", "browser", browser),
		BrowserResourcesDir:  filepath.Join(root, "camoufox", "browser"),
		ReadyMarkerPath:      filepath.Join(root, runtimeAssetReadyMarker),
	}
}

func NewRuntimeAssetManifest(root RuntimeRoot, goos, goarch string) RuntimeAssetManifest {
	if goos == "" {
		goos = runtime.GOOS
	}
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	return RuntimeAssetManifest{
		SchemaVersion:     runtimeAssetManifestSchemaVersion,
		Runtime:           RuntimeNodeDirect,
		CamoufoxVersion:   CamoufoxBinaryVersion,
		PlaywrightVersion: RequiredPlaywrightJSON,
		GeneratedAt:       time.Now().UTC().Format(time.RFC3339),
		Assets: []RuntimeAssetRecord{
			{Name: "node", Kind: RuntimeAssetNodeJS, GOOS: goos, GOARCH: goarch, Path: relPath(root.Root, root.NodeJS), Source: playwrightNodeSource(goos, goarch), License: "Node.js"},
			{Name: "launch-server", Kind: RuntimeAssetLaunchServerJS, GOOS: goos, GOARCH: goarch, Path: relPath(root.Root, root.LaunchServerJS), Source: "gomoufox-release-asset://launch-server", License: "Apache-2.0"},
			{Name: "playwright-package", Kind: RuntimeAssetPlaywrightPackage, GOOS: goos, GOARCH: goarch, Path: relPath(root.Root, root.PlaywrightPackageDir), Source: playwrightCorePackageURL, License: "Apache-2.0"},
			{Name: "camoufox-browser", Kind: RuntimeAssetCamoufoxBrowser, GOOS: goos, GOARCH: goarch, Path: relPath(root.Root, root.BrowserResourcesDir), Source: "gomoufox-release-asset://camoufox-browser", License: "MPL-2.0"},
		},
	}
}

func PopulateRuntimeAssetManifest(root RuntimeRoot, m *RuntimeAssetManifest) error {
	for i := range m.Assets {
		asset := &m.Assets[i]
		if asset.GOOS == "" {
			asset.GOOS = sidecarGOOS
		}
		if asset.GOARCH == "" {
			asset.GOARCH = sidecarGOARCH
		}
		if strings.TrimSpace(asset.Path) == "" || filepath.IsAbs(asset.Path) || strings.Contains(asset.Path, "..") {
			return fmt.Errorf("%w: unsafe runtime asset path %q", ErrVersionMismatch, asset.Path)
		}
		path := filepath.Join(root.Root, asset.Path)
		st, err := runtimeAssetFiles.stat(path)
		if err != nil {
			return fmt.Errorf("%w: stat runtime asset %s: %v", ErrNotInstalled, asset.Kind, err)
		}
		if asset.Kind == RuntimeAssetPlaywrightPackage || asset.Kind == RuntimeAssetCamoufoxBrowser {
			if !st.IsDir() {
				return fmt.Errorf("%w: runtime asset %s is not a directory", ErrVersionMismatch, asset.Kind)
			}
			sum, err := treeSHA256(path)
			if err != nil {
				return err
			}
			asset.Size = 0
			asset.SHA256 = sum
			continue
		}
		if st.IsDir() {
			return fmt.Errorf("%w: runtime asset %s is a directory", ErrVersionMismatch, asset.Kind)
		}
		sum, err := fileSHA256(path)
		if err != nil {
			return err
		}
		asset.Size = st.Size()
		asset.SHA256 = sum
	}
	return nil
}

func ValidateRuntimeAssetManifest(m RuntimeAssetManifest, goos, goarch string) error {
	if m.SchemaVersion != runtimeAssetManifestSchemaVersion {
		return fmt.Errorf("%w: runtime asset manifest schema %d", ErrVersionMismatch, m.SchemaVersion)
	}
	if m.Runtime != RuntimeNodeDirect {
		return fmt.Errorf("%w: runtime asset manifest runtime %q", ErrVersionMismatch, m.Runtime)
	}
	if m.CamoufoxVersion != CamoufoxBinaryVersion {
		return fmt.Errorf("%w: runtime asset Camoufox %s", ErrVersionMismatch, m.CamoufoxVersion)
	}
	if m.PlaywrightVersion != RequiredPlaywrightJSON {
		return fmt.Errorf("%w: runtime asset Playwright %s", ErrVersionMismatch, m.PlaywrightVersion)
	}
	required := map[RuntimeAssetKind]bool{
		RuntimeAssetNodeJS:            false,
		RuntimeAssetLaunchServerJS:    false,
		RuntimeAssetPlaywrightPackage: false,
		RuntimeAssetCamoufoxBrowser:   false,
	}
	expectedRoot := runtimeRootAtPath("", goos)
	expectedPaths := map[RuntimeAssetKind]string{
		RuntimeAssetNodeJS:            filepath.ToSlash(expectedRoot.NodeJS),
		RuntimeAssetLaunchServerJS:    filepath.ToSlash(expectedRoot.LaunchServerJS),
		RuntimeAssetPlaywrightPackage: filepath.ToSlash(expectedRoot.PlaywrightPackageDir),
		RuntimeAssetCamoufoxBrowser:   filepath.ToSlash(expectedRoot.BrowserResourcesDir),
	}
	for _, a := range m.Assets {
		if a.GOOS != goos || a.GOARCH != goarch {
			continue
		}
		seen, known := required[a.Kind]
		if !known || seen {
			return fmt.Errorf("%w: duplicate or unknown runtime asset kind %s", ErrVersionMismatch, a.Kind)
		}
		if a.Path != expectedPaths[a.Kind] {
			return fmt.Errorf("%w: unsafe runtime asset path %q for %s", ErrVersionMismatch, a.Path, a.Kind)
		}
		required[a.Kind] = true
	}
	for kind, ok := range required {
		if !ok {
			return fmt.Errorf("%w: runtime asset manifest missing %s for %s/%s", ErrNotInstalled, kind, goos, goarch)
		}
	}
	return nil
}

func LoadRuntimeAssetManifest(path string) (RuntimeAssetManifest, error) {
	var m RuntimeAssetManifest
	raw, err := runtimeAssetFiles.readFile(path)
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return m, fmt.Errorf("decode runtime asset manifest: %w", err)
	}
	return m, nil
}

func WriteRuntimeAssetManifest(path string, m RuntimeAssetManifest) error {
	if err := runtimeAssetFiles.mkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, _ := json.MarshalIndent(m, "", "  ")
	raw = append(raw, '\n')
	return runtimeAssetFiles.writeFile(path, raw, 0o600)
}

func ResolveRuntimeAssets(cacheDir string) (RuntimeRoot, RuntimeAssetManifest, error) {
	root := RuntimeAssetCacheRoot(cacheDir, sidecarGOOS, sidecarGOARCH)
	m, err := LoadRuntimeAssetManifest(root.ManifestPath)
	if err != nil {
		return RuntimeRoot{}, RuntimeAssetManifest{}, fmt.Errorf("%w: load node-direct runtime manifest: %v", ErrNotInstalled, err)
	}
	if _, err := runtimeAssetFiles.stat(root.ReadyMarkerPath); err != nil {
		return RuntimeRoot{}, RuntimeAssetManifest{}, fmt.Errorf("%w: node-direct runtime is not marked ready: %v", ErrNotInstalled, err)
	}
	if err := VerifyRuntimeAssets(root, m, sidecarGOOS, sidecarGOARCH); err != nil {
		return RuntimeRoot{}, RuntimeAssetManifest{}, err
	}
	if err := VerifyRuntimeLaunchServerFresh(root); err != nil {
		return RuntimeRoot{}, RuntimeAssetManifest{}, err
	}
	if err := verifyRuntimePlaywrightCoreModule(root, sidecarGOOS); err != nil {
		return RuntimeRoot{}, RuntimeAssetManifest{}, err
	}
	return root, m, nil
}

func VerifyRuntimeLaunchServerFresh(root RuntimeRoot) error {
	raw, err := runtimeAssetFiles.readFile(root.LaunchServerJS)
	if err != nil {
		return fmt.Errorf("%w: read runtime launch server: %v", ErrNotInstalled, err)
	}
	if string(raw) != runtimeLaunchServerJS {
		return fmt.Errorf("%w: runtime launch server is stale", ErrVersionMismatch)
	}
	return nil
}

func VerifyRuntimeAssets(root RuntimeRoot, m RuntimeAssetManifest, goos, goarch string) error {
	if err := ValidateRuntimeAssetManifest(m, goos, goarch); err != nil {
		return err
	}
	for _, a := range m.Assets {
		if a.GOOS != goos || a.GOARCH != goarch {
			continue
		}
		if err := verifyRuntimeAssetRecord(root, a); err != nil {
			return err
		}
	}
	return nil
}

func verifyRuntimeAssetRecord(root RuntimeRoot, a RuntimeAssetRecord) error {
	digest, err := hex.DecodeString(a.SHA256)
	if err != nil || len(digest) != sha256.Size {
		return fmt.Errorf("%w: runtime asset %s has a missing or invalid checksum", ErrVersionMismatch, a.Kind)
	}
	if strings.TrimSpace(a.Path) == "" || filepath.IsAbs(a.Path) || strings.Contains(a.Path, "..") {
		return fmt.Errorf("%w: unsafe runtime asset path %q", ErrVersionMismatch, a.Path)
	}
	path := filepath.Join(root.Root, a.Path)
	st, err := runtimeAssetFiles.stat(path)
	if err != nil {
		return fmt.Errorf("%w: missing runtime asset %s at %s", ErrNotInstalled, a.Kind, path)
	}
	if a.Kind == RuntimeAssetPlaywrightPackage || a.Kind == RuntimeAssetCamoufoxBrowser {
		if !st.IsDir() {
			return fmt.Errorf("%w: runtime asset %s is not a directory", ErrVersionMismatch, a.Kind)
		}
		if a.SHA256 != "" {
			got, err := treeSHA256(path)
			if err != nil {
				return err
			}
			if !strings.EqualFold(got, a.SHA256) {
				return fmt.Errorf("%w: runtime asset %s checksum mismatch", ErrVersionMismatch, a.Kind)
			}
		}
		return nil
	}
	if st.IsDir() {
		return fmt.Errorf("%w: runtime asset %s is a directory", ErrVersionMismatch, a.Kind)
	}
	if a.Size > 0 && st.Size() != a.Size {
		return fmt.Errorf("%w: runtime asset %s size %d != %d", ErrVersionMismatch, a.Kind, st.Size(), a.Size)
	}
	if a.SHA256 != "" {
		got, err := fileSHA256(path)
		if err != nil {
			return err
		}
		if !strings.EqualFold(got, a.SHA256) {
			return fmt.Errorf("%w: runtime asset %s checksum mismatch", ErrVersionMismatch, a.Kind)
		}
	}
	if a.Kind == RuntimeAssetNodeJS && st.Mode().Perm()&0o111 == 0 {
		return fmt.Errorf("%w: runtime asset node is not executable", ErrVersionMismatch)
	}
	return nil
}

func EnsureRuntimeAssets(ctx context.Context, opts InstallOptions) (RuntimeRoot, error) {
	prepared, err := prepareRuntimeAssets(ctx, opts)
	if err != nil {
		return RuntimeRoot{}, err
	}
	defer prepared.cleanup()
	if err := ctx.Err(); err != nil {
		return RuntimeRoot{}, err
	}
	if err := prepared.publish(); err != nil {
		return RuntimeRoot{}, err
	}
	prepared.commit()
	return prepared.root, nil
}

func ensureRuntimePlaywrightCoreModule(root RuntimeRoot, goos string) error {
	if err := verifyRuntimePlaywrightCoreModule(root, goos); err == nil {
		return nil
	}
	parent := filepath.Dir(root.PlaywrightCoreModule)
	if err := runtimeAssetFiles.mkdirAll(parent, 0o700); err != nil {
		return err
	}
	staging, err := runtimeAssetFiles.mkdirTemp(parent, ".playwright-core-")
	if err != nil {
		return err
	}
	defer func() { _ = runtimeAssetFiles.removeAll(staging) }()

	if goos == "windows" {
		if err := copyTree(root.PlaywrightPackageDir, staging); err != nil {
			return fmt.Errorf("copy playwright-core module: %w", err)
		}
	} else {
		if err := runtimeAssetFiles.remove(staging); err != nil {
			return err
		}
		target, err := runtimeAssetFiles.rel(parent, root.PlaywrightPackageDir)
		if err != nil {
			return err
		}
		if err := runtimeAssetFiles.symlink(target, staging); err != nil {
			return fmt.Errorf("link playwright-core module: %w", err)
		}
	}
	if err := replaceRuntimeAsset(staging, root.PlaywrightCoreModule); err != nil {
		return fmt.Errorf("install playwright-core module: %w", err)
	}
	return verifyRuntimePlaywrightCoreModule(root, goos)
}

func verifyRuntimePlaywrightCoreModule(root RuntimeRoot, goos string) error {
	info, err := runtimeAssetFiles.lstat(root.PlaywrightCoreModule)
	if err != nil {
		return fmt.Errorf("%w: playwright-core module is unavailable: %v", ErrNotInstalled, err)
	}
	if goos == "windows" {
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("%w: Windows playwright-core module is not a copied directory", ErrVersionMismatch)
		}
		sourceSum, err := treeSHA256(root.PlaywrightPackageDir)
		if err != nil {
			return fmt.Errorf("%w: hash playwright-core package: %v", ErrNotInstalled, err)
		}
		moduleSum, err := treeSHA256(root.PlaywrightCoreModule)
		if err != nil {
			return fmt.Errorf("%w: hash playwright-core module: %v", ErrNotInstalled, err)
		}
		if sourceSum != moduleSum {
			return fmt.Errorf("%w: Windows playwright-core module differs from the installed package", ErrVersionMismatch)
		}
		return nil
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("%w: playwright-core module is not a symlink", ErrVersionMismatch)
	}
	resolved, err := runtimeAssetFiles.evalSymlinks(root.PlaywrightCoreModule)
	if err != nil {
		return fmt.Errorf("%w: resolve playwright-core module: %v", ErrNotInstalled, err)
	}
	if !sameCanonicalFileTree(resolved, root.PlaywrightPackageDir) {
		return fmt.Errorf("%w: playwright-core module points outside the installed package", ErrVersionMismatch)
	}
	return nil
}

func installRuntimePlaywrightDriver(ctx context.Context, root RuntimeRoot, opts InstallOptions) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if !opts.ForceReinstall && verifyPinnedPlaywrightDriver(ctx, root.PlaywrightDriverDir) == nil {
		return nil
	}
	if opts.SkipBinaryFetch || os.Getenv("GOMOUFOX_SKIP_FETCH") != "" {
		return fmt.Errorf("%w: pinned Playwright driver is unavailable and fetch is disabled", ErrNotInstalled)
	}

	nodeAsset, ok := playwrightNodeAssets[sidecarGOOS+"/"+sidecarGOARCH]
	if !ok {
		return fmt.Errorf("%w: no pinned Playwright Node.js asset for %s/%s", ErrNotInstalled, sidecarGOOS, sidecarGOARCH)
	}
	coreArchive, err := downloadRuntimeAssetBytes(ctx, playwrightCorePackageURL, playwrightCoreArchiveMaxBytes)
	if err != nil {
		return fmt.Errorf("%w: download pinned playwright-core %s: %v", ErrNotInstalled, RequiredPlaywright, err)
	}
	coreSum := sha512.Sum512(coreArchive)
	if !strings.EqualFold(hex.EncodeToString(coreSum[:]), playwrightCorePackageSHA512) {
		return fmt.Errorf("%w: playwright-core %s archive checksum mismatch", ErrVersionMismatch, RequiredPlaywright)
	}
	nodeURL := strings.TrimRight(playwrightNodeReleaseBaseURL, "/") + "/v" + playwrightDriverNodeVersion + "/" + nodeAsset.Filename
	nodeArchive, err := downloadRuntimeAssetBytes(ctx, nodeURL, playwrightNodeArchiveMaxBytes)
	if err != nil {
		return fmt.Errorf("%w: download pinned Playwright Node.js %s: %v", ErrNotInstalled, playwrightDriverNodeVersion, err)
	}
	nodeSum := sha256.Sum256(nodeArchive)
	if !strings.EqualFold(hex.EncodeToString(nodeSum[:]), nodeAsset.SHA256) {
		return fmt.Errorf("%w: Playwright Node.js %s archive checksum mismatch", ErrVersionMismatch, playwrightDriverNodeVersion)
	}

	parent := filepath.Dir(root.PlaywrightDriverDir)
	if err := runtimeAssetFiles.mkdirAll(parent, 0o700); err != nil {
		return err
	}
	staging, err := runtimeAssetFiles.mkdirTemp(parent, ".playwright-driver-")
	if err != nil {
		return err
	}
	defer func() { _ = runtimeAssetFiles.removeAll(staging) }()
	if err := extractPlaywrightCoreArchive(coreArchive, staging); err != nil {
		return err
	}
	if err := extractPlaywrightNodeArchive(nodeArchive, nodeAsset.Filename, staging); err != nil {
		return err
	}
	if err := verifyPinnedPlaywrightDriver(ctx, staging); err != nil {
		return err
	}
	return replaceRuntimeAsset(staging, root.PlaywrightDriverDir)
}

// EnsureManagedPlaywrightDriver installs the exact driver used by both the
// node-direct and legacy Python runtimes. It avoids playwright-go's retired
// driver CDN without changing the pinned Playwright protocol version.
func EnsureManagedPlaywrightDriver(ctx context.Context, opts InstallOptions) error {
	venvDir := opts.VenvDir
	if venvDir == "" {
		venvDir = DefaultCacheDir()
	}
	opts.VenvDir = venvDir
	lock, err := acquireInstallLock(ctx, venvDir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()
	root := RuntimeAssetCacheRoot(venvDir, sidecarGOOS, sidecarGOARCH)
	return installRuntimePlaywrightDriver(ctx, root, opts)
}

func playwrightNodeSource(goos, goarch string) string {
	asset, ok := playwrightNodeAssets[goos+"/"+goarch]
	if !ok {
		return ""
	}
	return strings.TrimRight(playwrightNodeReleaseBaseURL, "/") + "/v" + playwrightDriverNodeVersion + "/" + asset.Filename
}

func downloadRuntimeAssetBytes(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := runtimeAssetHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	if resp.ContentLength > maxBytes {
		return nil, fmt.Errorf("archive exceeds %d-byte limit", maxBytes)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > maxBytes {
		return nil, fmt.Errorf("archive exceeds %d-byte limit", maxBytes)
	}
	return raw, nil
}

func extractPlaywrightCoreArchive(raw []byte, dst string) error {
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("%w: read playwright-core archive: %v", ErrVersionMismatch, err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(gz)
	var total int64
	entries := 0
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: read playwright-core archive: %v", ErrVersionMismatch, err)
		}
		entries++
		if entries > playwrightCoreMaxEntries {
			return fmt.Errorf("%w: playwright-core archive has too many entries", ErrVersionMismatch)
		}
		name, err := safeRuntimeArchiveMember(header.Name, "package")
		if err != nil {
			return err
		}
		if header.Typeflag == tar.TypeDir {
			if err := runtimeAssetFiles.mkdirAll(filepath.Join(dst, filepath.FromSlash(name)), 0o700); err != nil {
				return err
			}
			continue
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeRegA {
			return fmt.Errorf("%w: unsupported playwright-core archive member %q", ErrVersionMismatch, header.Name)
		}
		if header.Size < 0 || header.Size > playwrightCoreExtractedMaxBytes-total {
			return fmt.Errorf("%w: playwright-core archive exceeds extracted-size limit", ErrVersionMismatch)
		}
		total += header.Size
		target := filepath.Join(dst, filepath.FromSlash(name))
		if err := runtimeAssetFiles.mkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		mode := os.FileMode(0o600)
		if os.FileMode(header.Mode).Perm()&0o111 != 0 {
			mode = 0o700
		}
		out, err := runtimeAssetFiles.openFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, copyErr := runtimeAssetCopyN(out, tr, header.Size)
		closeErr := runtimeAssetCloseFile(out)
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	for _, required := range []string{"cli.js", "package.json"} {
		if st, err := runtimeAssetFiles.stat(filepath.Join(dst, "package", required)); err != nil || !st.Mode().IsRegular() {
			return fmt.Errorf("%w: playwright-core archive missing package/%s", ErrVersionMismatch, required)
		}
	}
	return nil
}

func extractPlaywrightNodeArchive(raw []byte, filename, dst string) error {
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("%w: read Playwright Node.js archive: %v", ErrVersionMismatch, err)
	}
	defer func() { _ = gz.Close() }()
	archiveRoot := strings.TrimSuffix(filename, ".tar.gz")
	wanted := archiveRoot + "/bin/node"
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: read Playwright Node.js archive: %v", ErrVersionMismatch, err)
		}
		if path.Clean(header.Name) != wanted {
			continue
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeRegA {
			return fmt.Errorf("%w: Playwright Node.js binary is not a regular file", ErrVersionMismatch)
		}
		if header.Size <= 0 || header.Size > playwrightNodeBinaryMaxBytes {
			return fmt.Errorf("%w: Playwright Node.js binary has invalid size", ErrVersionMismatch)
		}
		target := filepath.Join(dst, nodeExecutableName())
		out, err := runtimeAssetFiles.openFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
		if err != nil {
			return err
		}
		_, copyErr := runtimeAssetCopyN(out, tr, header.Size)
		closeErr := runtimeAssetCloseFile(out)
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		return nil
	}
	return fmt.Errorf("%w: Playwright Node.js archive missing %s", ErrVersionMismatch, wanted)
}

func safeRuntimeArchiveMember(name, requiredRoot string) (string, error) {
	clean := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	if clean == requiredRoot || !strings.HasPrefix(clean, requiredRoot+"/") || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("%w: unsafe runtime archive member %q", ErrVersionMismatch, name)
	}
	return clean, nil
}

func verifyPinnedPlaywrightDriver(ctx context.Context, driverDir string) error {
	node := filepath.Join(driverDir, nodeExecutableName())
	if st, err := runtimeAssetFiles.stat(node); err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0o111 == 0 {
		return fmt.Errorf("%w: pinned Playwright Node.js executable is unavailable", ErrNotInstalled)
	}
	packageJSON := filepath.Join(driverDir, "package", "package.json")
	raw, err := runtimeAssetFiles.readFile(packageJSON)
	if err != nil {
		return fmt.Errorf("%w: read pinned playwright-core package: %v", ErrNotInstalled, err)
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return fmt.Errorf("%w: decode pinned playwright-core package: %v", ErrVersionMismatch, err)
	}
	if pkg.Version != RequiredPlaywright {
		return fmt.Errorf("%w: installed playwright-core %s, required %s", ErrVersionMismatch, pkg.Version, RequiredPlaywright)
	}
	cli := filepath.Join(driverDir, "package", "cli.js")
	if st, err := runtimeAssetFiles.stat(cli); err != nil || !st.Mode().IsRegular() {
		return fmt.Errorf("%w: pinned Playwright CLI is unavailable", ErrNotInstalled)
	}
	out, err := exec.CommandContext(ctx, node, cli, "--version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: run pinned Playwright CLI: %v", ErrVersionMismatch, err)
	}
	if strings.TrimSpace(string(out)) != "Version "+RequiredPlaywright {
		return fmt.Errorf("%w: pinned Playwright CLI reported an unexpected version", ErrVersionMismatch)
	}
	return nil
}

func replaceRuntimeAsset(source, target string) error {
	replacement := assetReplacement{source: source, target: target}
	if err := replacement.publish(); err != nil {
		return err
	}
	replacement.commit()
	return nil
}

func installRuntimeCamoufoxBrowser(ctx context.Context, root RuntimeRoot, opts InstallOptions) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	explicitSource := firstNonEmpty(opts.CamoufoxPath, os.Getenv(EnvCamoufoxPath))
	if explicitSource != "" {
		if err := validateCamoufoxBrowserDir(explicitSource); err != nil {
			return fmt.Errorf("%w: invalid Camoufox browser asset source %s: %v", ErrNotInstalled, explicitSource, err)
		}
		if !trustUnverifiedCamoufoxPath() {
			if err := verifyCamoufoxManifest(explicitSource); err != nil {
				return fmt.Errorf("%w: offline Camoufox browser path %s failed manifest verification: %v; set %s=1 only for trusted local builds", ErrVersionMismatch, explicitSource, err, EnvTrustUnverifiedCamoufoxPath)
			}
		}
		return copyRuntimeCamoufoxBrowser(explicitSource, root)
	}

	if !opts.ForceReinstall {
		if err := validateCamoufoxBrowserDir(root.BrowserResourcesDir); err == nil {
			if trustUnverifiedCamoufoxPath() || verifyCamoufoxManifest(root.BrowserResourcesDir) == nil {
				return nil
			}
		}
	}

	// Camoufox's Python package fetches the newest supported browser into a
	// global cache. Reuse that cache only when it matches gomoufox's exact pin;
	// a valid but newer tree must not be mistaken for the pinned runtime.
	for _, candidateRoot := range camoufoxBrowserCacheRoots() {
		candidate, err := discoverUsableBrowserDir(candidateRoot)
		if err != nil || verifyCamoufoxManifest(candidate) != nil {
			continue
		}
		return copyRuntimeCamoufoxBrowser(candidate, root)
	}
	return downloadRuntimeCamoufoxBrowser(ctx, root, opts)
}

func copyRuntimeCamoufoxBrowser(source string, root RuntimeRoot) error {
	if sameFileTree(source, root.BrowserResourcesDir) {
		return nil
	}
	parent := filepath.Dir(root.BrowserResourcesDir)
	if err := runtimeAssetFiles.mkdirAll(parent, 0700); err != nil {
		return err
	}
	staging, err := runtimeAssetFiles.mkdirTemp(parent, ".camoufox-browser-")
	if err != nil {
		return err
	}
	defer func() { _ = runtimeAssetFiles.removeAll(staging) }()
	if err := copyTree(source, staging); err != nil {
		return err
	}
	if err := validateCamoufoxBrowserDir(staging); err != nil {
		return err
	}
	if !trustUnverifiedCamoufoxPath() {
		if err := verifyCamoufoxManifest(staging); err != nil {
			return err
		}
	}
	return replaceRuntimeAsset(staging, root.BrowserResourcesDir)
}

func writeRuntimeLaunchServer(root RuntimeRoot) error {
	if err := runtimeAssetFiles.mkdirAll(filepath.Dir(root.LaunchServerJS), 0o700); err != nil {
		return err
	}
	return runtimeAssetFiles.writeFile(root.LaunchServerJS, []byte(runtimeLaunchServerJS), 0o600)
}

const runtimeLaunchServerJS = `"use strict";

const path = require("path");
const playwrightRoot = path.dirname(require.resolve("playwright-core"));
const playwright = require("playwright-core");
const { DispatcherConnection } = require(path.join(playwrightRoot, "lib", "coreBundle.js")).server;

// The upstream 10,000-request cache can exhaust the sidecar's 64 MiB heap.
// Disposing a Request also disposes its Response through the protocol's GC path.
const completedRequestLimit = 512;
const collectDispatchers = DispatcherConnection.prototype.maybeDisposeStaleDispatchers;
function activeObjectIds(connection) {
  const ids = new Set();
  if (connection && connection._activeProgressControllers) {
    for (const controller of connection._activeProgressControllers.values()) {
      if (controller && controller.metadata && controller.metadata.objectId) {
        ids.add(controller.metadata.objectId);
      }
    }
  }
  return ids;
}
function hasActiveOperation(dispatcher, activeIds) {
  if (dispatcher._activeProgressControllers && dispatcher._activeProgressControllers.size) return true;
  if (activeIds.has(dispatcher._guid)) return true;
  for (const child of dispatcher._dispatchers.values()) {
    if (hasActiveOperation(child, activeIds)) return true;
  }
  return false;
}
DispatcherConnection.prototype.maybeDisposeStaleDispatchers = function(bucket) {
  if (bucket === "Request" || bucket === "Response") {
    const requests = this._dispatchersByBucket.get("Request");
    if (requests && requests.size > completedRequestLimit) {
      // This hook runs inside the newest dispatcher's constructor.
      const newestGuid = Array.from(this._dispatchersByBucket.get(bucket) || []).pop();
      const newest = this._dispatcherByGuid.get(newestGuid);
      const constructingRequest = bucket === "Request" ? newest : newest?._parent;
      const activeIds = activeObjectIds(this);
      let completed = 0;
      const candidates = [];
      for (const guid of requests) {
        const dispatcher = this._dispatcherByGuid.get(guid);
        if (!dispatcher) continue;
        const request = dispatcher._object;
        if (request._responseEndTiming < 0 && request._failureText === null) continue;
        completed++;
        if (dispatcher !== constructingRequest && !hasActiveOperation(dispatcher, activeIds)) candidates.push(dispatcher);
      }
      for (const dispatcher of candidates) {
        if (completed <= completedRequestLimit) break;
        dispatcher._dispose("gc");
        completed--;
      }
    }
  }
  return collectDispatchers.call(this, bucket);
};

async function main() {
  let input = "";
  process.stdin.setEncoding("utf8");
  for await (const chunk of process.stdin) input += chunk;
  const encoded = input.trim();
  const payload = encoded ? JSON.parse(Buffer.from(encoded, "base64").toString("utf8")) : {};
  payload.host = "127.0.0.1";
  const browser = await playwright.firefox.launchServer(payload);
  console.log(browser.wsEndpoint());

}

main().catch((err) => {
  console.error(err && err.stack ? err.stack : String(err));
  process.exit(1);
});
`

func downloadRuntimeCamoufoxBrowser(ctx context.Context, root RuntimeRoot, opts InstallOptions) error {
	assetURL, err := camoufoxReleaseAssetURL(CamoufoxBinaryVersion, sidecarGOOS, sidecarGOARCH)
	if err != nil {
		return err
	}
	if opts.SkipBinaryFetch || os.Getenv("GOMOUFOX_SKIP_FETCH") != "" {
		return fmt.Errorf("%w: no Go-managed Camoufox browser asset source found and fetch is disabled; set %s to a verified Camoufox browser directory", ErrNotInstalled, EnvCamoufoxPath)
	}
	binarySizeWarningOnce.Do(func() {
		if binarySizeWarningWriter != nil {
			_, _ = fmt.Fprintln(binarySizeWarningWriter, "gomoufox: Camoufox browser download is approximately 1.7 GB")
		}
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	resp, err := runtimeAssetHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("download Camoufox browser asset: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("download Camoufox browser asset: HTTP %s", resp.Status)
	}
	tmp, err := runtimeAssetFiles.mkdirTemp(filepath.Dir(root.Root), "camoufox-browser-*")
	if err != nil {
		return err
	}
	defer func() { _ = runtimeAssetFiles.removeAll(tmp) }()
	archivePath := filepath.Join(tmp, "camoufox.zip")
	out, err := runtimeAssetFiles.create(archivePath)
	if err != nil {
		return err
	}
	if _, err := runtimeAssetCopy(out, resp.Body); err != nil {
		_ = runtimeAssetCloseFile(out)
		return err
	}
	if err := runtimeAssetCloseFile(out); err != nil {
		return err
	}
	extractDir := filepath.Join(tmp, "extract")
	if err := unzipRuntimeAsset(archivePath, extractDir); err != nil {
		return err
	}
	source, err := discoverDownloadedBrowserDir(extractDir)
	if err != nil {
		return fmt.Errorf("%w: downloaded Camoufox browser asset is unusable: %v", ErrNotInstalled, err)
	}
	if err := verifyCamoufoxManifest(source); err != nil {
		return err
	}
	return copyRuntimeCamoufoxBrowser(source, root)
}

func discoverDownloadedBrowserDir(root string) (string, error) {
	if usable, err := discoverDirectBrowserDir(root); err == nil {
		return usable, nil
	}
	var found string
	err := runtimeAssetFiles.walkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root || !d.IsDir() {
			return nil
		}
		if usable, err := discoverDirectBrowserDir(path); err == nil {
			found = usable
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if found == "" {
		return "", fs.ErrNotExist
	}
	return found, nil
}

func discoverDirectBrowserDir(root string) (string, error) {
	if isExecutableFile(root) {
		return filepath.Dir(root), nil
	}
	st, err := runtimeAssetFiles.stat(root)
	if err != nil {
		return "", err
	}
	if !st.IsDir() {
		return "", fmt.Errorf("not a directory")
	}
	for _, rel := range browserExecutableCandidates() {
		if isExecutableFile(filepath.Join(root, rel)) {
			return root, nil
		}
	}
	return "", fs.ErrNotExist
}

func camoufoxReleaseAssetURL(version, goos, goarch string) (string, error) {
	platform := ""
	switch goos + "/" + goarch {
	case "darwin/arm64":
		platform = "mac.arm64"
	case "darwin/amd64":
		platform = "mac.x86_64"
	case "linux/amd64":
		platform = "lin.x86_64"
	case "linux/arm64":
		platform = "lin.arm64"
	default:
		return "", fmt.Errorf("%w: no Camoufox browser release asset for %s/%s", ErrNotInstalled, goos, goarch)
	}
	plain := strings.TrimPrefix(version, "v")
	return strings.TrimRight(camoufoxReleaseAssetBaseURL, "/") + "/" + version + "/camoucat-" + plain + "-" + platform + ".zip", nil
}

func unzipRuntimeAsset(archivePath, dst string) error {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open Camoufox browser archive: %w", err)
	}
	defer func() { _ = reader.Close() }()
	if err := runtimeAssetFiles.mkdirAll(dst, 0o700); err != nil {
		return err
	}
	for _, f := range reader.File {
		name := filepath.Clean(f.Name)
		if name == "." || filepath.IsAbs(name) || strings.HasPrefix(name, ".."+string(filepath.Separator)) || name == ".." {
			return fmt.Errorf("%w: unsafe Camoufox archive member %q", ErrVersionMismatch, f.Name)
		}
		target := filepath.Join(dst, name)
		if f.FileInfo().IsDir() {
			if err := runtimeAssetFiles.mkdirAll(target, 0o700); err != nil {
				return err
			}
			continue
		}
		if err := runtimeAssetFiles.mkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.FileInfo().Mode()
		if mode.Perm() == 0 {
			mode = 0o600
		}
		dstFile, err := runtimeAssetFiles.openFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm())
		if err != nil {
			_ = src.Close()
			return err
		}
		_, copyErr := runtimeAssetCopy(dstFile, src)
		closeErr := runtimeAssetCloseFile(dstFile)
		_ = src.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func sameFileTree(a, b string) bool {
	absA, errA := runtimeAssetFiles.abs(a)
	absB, errB := runtimeAssetFiles.abs(b)
	return errA == nil && errB == nil && absA == absB
}

func sameCanonicalFileTree(a, b string) bool {
	absA, errA := runtimeAssetFiles.abs(a)
	absB, errB := runtimeAssetFiles.abs(b)
	if errA != nil || errB != nil {
		return false
	}
	if resolved, err := runtimeAssetFiles.evalSymlinks(absA); err == nil {
		absA = resolved
	}
	if resolved, err := runtimeAssetFiles.evalSymlinks(absB); err == nil {
		absB = resolved
	}
	return absA == absB
}

func copyTree(src, dst string) error {
	return runtimeAssetFiles.walkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := runtimeAssetFiles.rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return runtimeAssetFiles.mkdirAll(target, 0o700)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		in, err := runtimeAssetFiles.open(path)
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		out, err := runtimeAssetFiles.openFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		if _, err := runtimeAssetCopy(out, in); err != nil {
			_ = runtimeAssetCloseFile(out)
			return err
		}
		return runtimeAssetCloseFile(out)
	})
}

func fileSHA256(path string) (string, error) {
	f, err := runtimeAssetFiles.open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func treeSHA256(root string) (string, error) {
	info, err := runtimeAssetFiles.lstat(root)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return "", fmt.Errorf("hash tree root is not a directory: %s", root)
	}
	var records []string
	if err := runtimeAssetFiles.walkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := runtimeAssetFiles.rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			records = append(records, "dir\t"+rel+"\t"+info.Mode().Perm().String())
			return nil
		}
		if !info.Mode().IsRegular() {
			records = append(records, "other\t"+rel+"\t"+info.Mode().Type().String())
			return nil
		}
		sum, err := fileSHA256(path)
		if err != nil {
			return err
		}
		records = append(records, fmt.Sprintf("file\t%s\t%d\t%s\t%s", rel, info.Size(), info.Mode().Perm().String(), sum))
		return nil
	}); err != nil {
		return "", err
	}
	sort.Strings(records)
	h := sha256.New()
	for _, record := range records {
		_, _ = io.WriteString(h, record+"\n")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func relPath(root, path string) string {
	rel, err := runtimeAssetFiles.rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func runtimeAssetPlatformSupported(goos, goarch string) bool {
	for _, platform := range camoufoxSupportedPlatforms {
		if platform.GOOS == goos && platform.GOARCH == goarch {
			return true
		}
	}
	return false
}
