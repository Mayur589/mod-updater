import { useEffect, useState } from 'react';
import './App.css';
import { GetConfig, SaveConfig, ScanMods, ResolveMods, UpdateMods, GetDiagnostics, SelectDirectory } from "../wailsjs/go/main/App";
import { EventsOff, EventsOn } from "../wailsjs/runtime/runtime";

const loaderOptions = [
    { value: 'fabric', label: 'Fabric' },
    { value: 'forge', label: 'Forge' },
];

const emptyScan = { mods: [], errors: [] };

function App() {
    const [config, setConfig] = useState({
        modsDir: '',
        backupDir: '',
        targetVersion: '',
        loader: 'fabric',
        autoRestore: true,
    });
    const [scan, setScan] = useState(emptyScan);
    const [status, setStatus] = useState('Ready to scan.');
    const [isSaving, setIsSaving] = useState(false);
    const [isScanning, setIsScanning] = useState(false);
    const [isResolving, setIsResolving] = useState(false);
    const [isUpdating, setIsUpdating] = useState(false);
    const [updateResult, setUpdateResult] = useState({ actions: [], errors: [] });
    const [diagnostics, setDiagnostics] = useState(null);
    const [progress, setProgress] = useState({ current: 0, total: 0, message: '' });

    function refreshDiagnostics() {
        GetDiagnostics()
            .then((info) => {
                if (info) {
                    setDiagnostics(info);
                }
            })
            .catch((err) => {
                console.error(err);
            });
    }

    useEffect(() => {
        GetConfig()
            .then((cfg) => {
                if (cfg) {
                    setConfig((prev) => ({ ...prev, ...cfg }));
                }
                setStatus('Config loaded.');
                refreshDiagnostics();
            })
            .catch((err) => {
                console.error(err);
                setStatus('Failed to load config.');
            });
    }, []);

    useEffect(() => {
        const handler = (payload) => {
            if (!payload) {
                return;
            }
            setProgress({
                current: payload.current ?? 0,
                total: payload.total ?? 0,
                message: payload.message ?? '',
            });
        };

        EventsOn('update:progress', handler);
        return () => {
            EventsOff('update:progress');
        };
    }, []);

    const updateConfig = (key) => (event) => {
        const { type, checked, value } = event.target;
        setConfig((prev) => ({
            ...prev,
            [key]: type === 'checkbox' ? checked : value,
        }));
    };

    const saveConfig = async () => {
        setIsSaving(true);
        setStatus('Saving config...');
        try {
            await SaveConfig(config);
            setStatus('Config saved.');
            refreshDiagnostics();
        } catch (err) {
            console.error(err);
            setStatus('Failed to save config.');
        } finally {
            setIsSaving(false);
        }
    };

    const selectDirectory = async (title, currentValue, key) => {
        try {
            const selected = await SelectDirectory(title, currentValue || '');
            if (selected) {
                setConfig((prev) => ({ ...prev, [key]: selected }));
            }
        } catch (err) {
            console.error(err);
            setStatus('Failed to open folder dialog.');
        }
    };

    const runScan = async () => {
        setIsScanning(true);
        setStatus('Scanning mods folder...');
        try {
            const result = await ScanMods();
            setScan(result || emptyScan);
            setStatus(`Scan complete. ${result?.mods?.length ?? 0} mods found.`);
        } catch (err) {
            console.error(err);
            setStatus('Scan failed. Check mods folder path.');
        } finally {
            setIsScanning(false);
        }
    };

    const resolveMods = async () => {
        setIsResolving(true);
        setStatus('Resolving Modrinth matches...');
        try {
            const result = await ResolveMods();
            setScan(result || emptyScan);
            setStatus(`Resolve complete. ${result?.mods?.length ?? 0} mods checked.`);
        } catch (err) {
            console.error(err);
            setStatus('Resolve failed. Check your network connection.');
        } finally {
            setIsResolving(false);
        }
    };

    const updateMods = async () => {
        setIsUpdating(true);
        setStatus('Updating mods for target version...');
        setProgress({ current: 0, total: 0, message: '' });
        try {
            const result = await UpdateMods();
            setUpdateResult(result || { actions: [], errors: [] });
            setStatus('Update finished.');
        } catch (err) {
            console.error(err);
            setStatus('Update failed. Check target version and paths.');
        } finally {
            setIsUpdating(false);
        }
    };

    const progressPercent = progress.total > 0
        ? Math.min(100, Math.round((progress.current / progress.total) * 100))
        : 0;

    return (
        <div className="app">
            <header className="hero">
                <div>
                    <p className="eyebrow">Modrinth-powered</p>
                    <h1>Mod Updater</h1>
                    <p className="subtitle">
                        Scan your mods folder, prepare updates for a target Minecraft version,
                        and keep a safe backup of incompatible mods.
                    </p>
                </div>
                <div className="status-card">
                    <span className="status-label">Status</span>
                    <span className="status-text">{status}</span>
                    {isUpdating && (
                        <div className="progress">
                            <div className="progress-bar">
                                <div className="progress-fill" style={{ width: `${progressPercent}%` }} />
                            </div>
                            <div className="progress-meta">
                                <span>{progress.message || 'Working...'}</span>
                                <span>{progress.total ? `${progressPercent}%` : '—'}</span>
                            </div>
                        </div>
                    )}
                </div>
            </header>

            <main className="grid">
                <section className="panel">
                    <div className="panel-header">
                        <h2>Settings</h2>
                        <button className="primary" onClick={saveConfig} disabled={isSaving}>
                            {isSaving ? 'Saving...' : 'Save'}
                        </button>
                    </div>

                    <div className="field">
                        <label htmlFor="modsDir">Mods folder</label>
                        <div className="input-row">
                            <input
                                id="modsDir"
                                type="text"
                                value={config.modsDir}
                                onChange={updateConfig('modsDir')}
                                placeholder="/path/to/.minecraft/mods"
                            />
                            <button
                                type="button"
                                className="icon-button"
                                onClick={() => selectDirectory('Select mods folder', config.modsDir, 'modsDir')}
                            >
                                <span className="sr-only">Choose mods folder</span>
                                <svg viewBox="0 0 24 24" aria-hidden="true">
                                    <path d="M10 4l2 2h8a2 2 0 0 1 2 2v9a3 3 0 0 1-3 3H5a3 3 0 0 1-3-3V6a2 2 0 0 1 2-2h6zm11 8H3v5a1 1 0 0 0 1 1h15a1 1 0 0 0 1-1v-5z" />
                                </svg>
                            </button>
                        </div>
                    </div>

                    <div className="field">
                        <label htmlFor="backupDir">Backup folder</label>
                        <div className="input-row">
                            <input
                                id="backupDir"
                                type="text"
                                value={config.backupDir}
                                onChange={updateConfig('backupDir')}
                                placeholder="/path/to/backup"
                            />
                            <button
                                type="button"
                                className="icon-button"
                                onClick={() => selectDirectory('Select backup folder', config.backupDir, 'backupDir')}
                            >
                                <span className="sr-only">Choose backup folder</span>
                                <svg viewBox="0 0 24 24" aria-hidden="true">
                                    <path d="M10 4l2 2h8a2 2 0 0 1 2 2v9a3 3 0 0 1-3 3H5a3 3 0 0 1-3-3V6a2 2 0 0 1 2-2h6zm11 8H3v5a1 1 0 0 0 1 1h15a1 1 0 0 0 1-1v-5z" />
                                </svg>
                            </button>
                        </div>
                    </div>

                    <div className="field-group">
                        <div className="field">
                            <label htmlFor="targetVersion">Target Minecraft version</label>
                            <input
                                id="targetVersion"
                                type="text"
                                value={config.targetVersion}
                                onChange={updateConfig('targetVersion')}
                                placeholder="1.21.1"
                            />
                        </div>
                        <div className="field">
                            <label htmlFor="loader">Loader</label>
                            <select
                                id="loader"
                                value={config.loader}
                                onChange={updateConfig('loader')}
                            >
                                {loaderOptions.map((option) => (
                                    <option key={option.value} value={option.value}>
                                        {option.label}
                                    </option>
                                ))}
                            </select>
                        </div>
                    </div>

                    <label className="toggle">
                        <input
                            type="checkbox"
                            checked={config.autoRestore}
                            onChange={updateConfig('autoRestore')}
                        />
                        <span>Auto-restore when a compatible version exists</span>
                    </label>
                </section>

                <section className="panel">
                    <div className="panel-header">
                        <h2>Scan Results</h2>
                        <div className="panel-actions">
                            <button className="ghost" onClick={runScan} disabled={isScanning}>
                                {isScanning ? 'Scanning...' : 'Scan'}
                            </button>
                            <button className="secondary" onClick={resolveMods} disabled={isResolving}>
                                {isResolving ? 'Resolving...' : 'Resolve'}
                            </button>
                            <button className="primary" onClick={updateMods} disabled={isUpdating}>
                                {isUpdating ? 'Updating...' : 'Update'}
                            </button>
                        </div>
                    </div>

                    <div className="meta">
                        <span>{scan.mods.length} mods</span>
                        <span>{scan.errors.length} errors</span>
                    </div>

                    <div className="list">
                        {scan.mods.length === 0 ? (
                            <div className="empty">No mods scanned yet.</div>
                        ) : (
                            scan.mods.map((mod) => (
                                <div key={mod.path} className="list-item">
                                    <div>
                                        <div className="list-title">{mod.fileName}</div>
                                        <div className="list-sub">SHA1 {mod.sha1}</div>
                                        {mod.match && (
                                            <div className="list-sub">
                                                Modrinth {mod.match.versionNumber} · {mod.match.name}
                                            </div>
                                        )}
                                        {mod.update && (
                                            <div className={`list-sub ${mod.update.isUpdate ? 'update' : 'uptodate'}`}>
                                                {mod.update.isUpdate
                                                    ? `Update available → ${mod.update.versionNumber}`
                                                    : 'Up to date for target version'}
                                            </div>
                                        )}
                                        {mod.error && (
                                            <div className="list-sub error">{mod.error}</div>
                                        )}
                                    </div>
                                    <div className="chip">{(mod.size / 1024 / 1024).toFixed(2)} MB</div>
                                </div>
                            ))
                        )}
                    </div>

                    {scan.errors.length > 0 && (
                        <div className="errors">
                            <h3>Scan errors</h3>
                            <ul>
                                {scan.errors.map((error) => (
                                    <li key={error}>{error}</li>
                                ))}
                            </ul>
                        </div>
                    )}

                    {updateResult.actions.length > 0 && (
                        <div className="updates">
                            <h3>Update results</h3>
                            <ul>
                                {updateResult.actions.map((action, index) => (
                                    <li key={`${action.fileName}-${index}`} className={`action ${action.action}`}>
                                        <span>{action.fileName}</span>
                                        <span>{action.message || action.action.replaceAll('_', ' ')}</span>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}

                    {updateResult.errors.length > 0 && (
                        <div className="errors">
                            <h3>Update errors</h3>
                            <ul>
                                {updateResult.errors.map((error) => (
                                    <li key={error}>{error}</li>
                                ))}
                            </ul>
                        </div>
                    )}
                </section>

                <section className="panel full">
                    <div className="panel-header">
                        <h2>Diagnostics</h2>
                        <button className="ghost" onClick={refreshDiagnostics}>Refresh</button>
                    </div>
                    {diagnostics ? (
                        <div className="diagnostics-grid">
                            <div>
                                <span className="diag-label">Config path</span>
                                <span className="diag-value">{diagnostics.configPath || '—'}</span>
                            </div>
                            <div>
                                <span className="diag-label">Platform</span>
                                <span className="diag-value">{diagnostics.goOS}/{diagnostics.goArch}</span>
                            </div>
                            <div>
                                <span className="diag-label">Mods folder</span>
                                <span className="diag-value">{diagnostics.modsDir || '—'}</span>
                            </div>
                            <div>
                                <span className="diag-label">Backup folder</span>
                                <span className="diag-value">{diagnostics.backupDir || '—'}</span>
                            </div>
                            <div>
                                <span className="diag-label">Target version</span>
                                <span className="diag-value">{diagnostics.targetVersion || '—'}</span>
                            </div>
                            <div>
                                <span className="diag-label">Loader</span>
                                <span className="diag-value">{diagnostics.loader || '—'}</span>
                            </div>
                            <div>
                                <span className="diag-label">Auto-restore</span>
                                <span className="diag-value">{diagnostics.autoRestore ? 'On' : 'Off'}</span>
                            </div>
                        </div>
                    ) : (
                        <div className="empty">No diagnostics loaded.</div>
                    )}
                </section>
            </main>
        </div>
    );
}

export default App;
