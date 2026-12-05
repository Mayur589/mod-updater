import { useEffect, useMemo, useRef, useState } from 'react';
import './App.css';
import {
    BrowseDirectories,
    CancelOperation,
    GetConfig,
    SaveConfig,
    ScanMods,
    ResolveMods,
    UpdateMods,
    GetDiagnostics,
    SelectDirectory,
} from '../wailsjs/go/main/App';
import { EventsOff, EventsOn } from '../wailsjs/runtime/runtime';

const loaderOptions = [
    { value: 'fabric', label: 'Fabric' },
    { value: 'forge', label: 'Forge' },
];

const versionSuggestions = ['1.21.4', '1.21.1', '1.20.4', '1.20.1', '1.19.2'];

const emptyConfig = {
    modsDir: '',
    backupDir: '',
    targetVersion: '',
    loader: 'fabric',
    autoRestore: true,
};

const emptyScan = { mods: [], errors: [], backupCount: 0, backupMods: [] };
const emptyUpdateResult = { actions: [], errors: [] };

function normalizeConfigValues(cfg) {
    return {
        modsDir: (cfg?.modsDir || '').trim(),
        backupDir: (cfg?.backupDir || '').trim(),
        targetVersion: (cfg?.targetVersion || '').trim(),
        loader: cfg?.loader || 'fabric',
        autoRestore: Boolean(cfg?.autoRestore),
    };
}

function configsEqual(a, b) {
    const na = normalizeConfigValues(a);
    const nb = normalizeConfigValues(b);
    return (
        na.modsDir === nb.modsDir &&
        na.backupDir === nb.backupDir &&
        na.targetVersion === nb.targetVersion &&
        na.loader === nb.loader &&
        na.autoRestore === nb.autoRestore
    );
}

function resolveKeyForConfig(cfg) {
    const n = normalizeConfigValues(cfg);
    return `${n.modsDir}|${n.targetVersion}|${n.loader}`;
}

function formatError(err, fallback) {
    if (!err) return fallback;
    if (typeof err === 'string') return err;
    if (typeof err.message === 'string' && err.message.trim()) return err.message;
    return fallback;
}

function isCanceledError(err) {
    return formatError(err, '').toLowerCase().includes('context canceled');
}

function formatFileSize(bytes) {
    if (!Number.isFinite(bytes) || bytes < 1024) return `${bytes || 0} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / 1024 / 1024).toFixed(2)} MB`;
}

function pluralize(count, singular, plural = `${singular}s`) {
    return `${count} ${count === 1 ? singular : plural}`;
}

function formatPathTail(path) {
    const trimmed = (path || '').trim();
    if (trimmed.length <= 20) return '';
    const parts = trimmed.split(/[\\/]/).filter(Boolean);
    if (parts.length <= 2) return trimmed;
    return `…/${parts.slice(-2).join('/')}`;
}

function normalizeDirPath(dir) {
    return (dir || '').trim().replace(/[\\/]+$/, '');
}

function isOutsideModsFolder(modsDir, backupDir) {
    const m = normalizeDirPath(modsDir);
    const b = normalizeDirPath(backupDir);
    if (!m || !b) return false;
    return !(b === m || b.startsWith(`${m}/`) || b.startsWith(`${m}\\`));
}

function isSameFolder(a, b) {
    const na = normalizeDirPath(a);
    const nb = normalizeDirPath(b);
    return na !== '' && nb !== '' && na === nb;
}

function getTargetVersionWarning(version) {
    const trimmed = (version || '').trim();
    if (!trimmed) return '';
    const looksValid = /^(\d+\.\d+(?:\.\d+)?(?:-(?:pre|rc)\d+)?|\d{2}w\d{2}[a-z])$/i.test(trimmed);
    return looksValid ? '' : 'Expected a Minecraft version like 1.21.1 or 1.20.4.';
}

function mapActionsToMods(mods, actions, prevFileNames) {
    if (!Array.isArray(actions) || actions.length === 0 || !Array.isArray(mods) || mods.length === 0) {
        return {};
    }

    const byFile = {};
    const remainingActions = [];
    for (const action of actions) {
        byFile[action.fileName] = action;
        remainingActions.push(action);
    }

    const mapped = {};
    const usedActions = new Set();
    for (const mod of mods) {
        const direct = byFile[mod.fileName];
        if (direct) {
            mapped[mod.fileName] = direct;
            usedActions.add(direct);
        }
    }

    for (const mod of mods) {
        if (mapped[mod.fileName] || prevFileNames.has(mod.fileName)) continue;
        const replacement = remainingActions.find(
            (action) =>
                !usedActions.has(action) &&
                (action.action === 'updated' || action.action === 'downgraded' || action.action === 'restored') &&
                action.toVersion &&
                mod.fileName.includes(action.toVersion)
        );
        if (replacement) {
            mapped[mod.fileName] = replacement;
            usedActions.add(replacement);
        }
    }

    return mapped;
}

const actionLabels = {
    updated: 'Updated',
    downgraded: 'Downgraded',
    backed_up: 'Backed up',
    restored: 'Restored',
    up_to_date: 'Up to date',
    skipped: 'Skipped',
};

function getActionLabel(action) {
    return actionLabels[action] || action.replaceAll('_', ' ');
}

function DirectoryField({
    id,
    label,
    value,
    placeholder,
    buttonLabel,
    disabled,
    error,
    note,
    noteKind = 'note',
    headerAction,
    customBody,
    inputRef,
    onChange,
    onSelect,
}) {
    const errorId = error ? `${id}-error` : undefined;
    const tail = formatPathTail(value);
    return (
        <div className="field">
            <div className="field-label-row">
                <label htmlFor={id}>{label}</label>
                {headerAction}
            </div>
            {customBody || (
                <div className="input-row">
                    <input
                        ref={inputRef}
                        id={id}
                        type="text"
                        className="mono-input"
                        value={value}
                        title={value}
                        disabled={disabled}
                        aria-invalid={Boolean(error)}
                        aria-describedby={errorId}
                        onChange={onChange}
                        placeholder={placeholder}
                    />
                    <button
                        type="button"
                        className="browse-button"
                        title={buttonLabel}
                        aria-label={buttonLabel}
                        disabled={disabled}
                        onClick={onSelect}
                    >
                        Browse
                    </button>
                </div>
            )}
            {tail && (
                <span className="field-hint" title={value}>
                    Target: {tail}
                </span>
            )}
            {note && (
                <span className={noteKind === 'warning' ? 'field-note field-warning' : 'field-note'}>
                    {note}
                </span>
            )}
            {error && (
                <p id={errorId} className="field-error" role="alert">
                    {error}
                </p>
            )}
        </div>
    );
}

function ErrorList({ title, errors }) {
    if (errors.length === 0) {
        return null;
    }

    return (
        <div className="errors" role="alert">
            <h3>{title}</h3>
            <ul>
                {errors.map((error, index) => (
                    <li key={`${error}-${index}`}>{error}</li>
                ))}
            </ul>
        </div>
    );
}

function App() {
    const [config, setConfig] = useState(emptyConfig);
    const [savedConfig, setSavedConfig] = useState(emptyConfig);
    const [scan, setScan] = useState(emptyScan);
    const [hasScanned, setHasScanned] = useState(false);
    const [status, setStatus] = useState('Ready to scan.');
    const [busyAction, setBusyAction] = useState(null);
    const [fieldErrors, setFieldErrors] = useState({});
    const [actionError, setActionError] = useState(null);
    const [resolvedKey, setResolvedKey] = useState('');
    const [resolvedTargetVersion, setResolvedTargetVersion] = useState('');
    const [scannedModsDir, setScannedModsDir] = useState('');
    const [confirmingUpdate, setConfirmingUpdate] = useState(false);
    const [searchQuery, setSearchQuery] = useState('');
    const [statusFilter, setStatusFilter] = useState('all');
    const [updateResult, setUpdateResult] = useState(emptyUpdateResult);
    const [postUpdateActions, setPostUpdateActions] = useState({});
    const [showBackups, setShowBackups] = useState(false);
    const [savedLocally, setSavedLocally] = useState(false);
    const [copiedShaFile, setCopiedShaFile] = useState('');
    const [browsingModsFolder, setBrowsingModsFolder] = useState(false);
    const [folderListing, setFolderListing] = useState(null);
    const [folderLoading, setFolderLoading] = useState(false);
    const [folderError, setFolderError] = useState('');
    const [folderFilter, setFolderFilter] = useState('');
    const [diagnostics, setDiagnostics] = useState(null);
    const [progress, setProgress] = useState({ current: 0, total: 0, message: '' });

    const targetVersionRef = useRef(null);
    const modsDirRef = useRef(null);
    const searchInputRef = useRef(null);
    const confirmRegionRef = useRef(null);
    const saveFeedbackTimerRef = useRef(null);
    const copyTimerRef = useRef(null);

    const isBusy = busyAction !== null;
    const isSaving = busyAction === 'saving';
    const isScanning = busyAction === 'scanning';
    const isResolving = busyAction === 'resolving';
    const isUpdating = busyAction === 'updating';

    const isDirty = useMemo(() => !configsEqual(config, savedConfig), [config, savedConfig]);
    const isResolvedCurrent =
        resolvedKey !== '' && resolvedKey === resolveKeyForConfig(config);
    const isScanStale =
        hasScanned &&
        scannedModsDir !== '' &&
        normalizeDirPath(config.modsDir) !== normalizeDirPath(scannedModsDir);
    const isUpdateReady =
        isResolvedCurrent || (hasScanned && !isScanStale && scan.mods.length === 0 && config.autoRestore);

    const backupMods = useMemo(() => {
        if (hasScanned) return scan.backupMods || [];
        return diagnostics?.backupMods || [];
    }, [hasScanned, scan.backupMods, diagnostics?.backupMods]);

    const backupCount = hasScanned
        ? scan.backupCount ?? backupMods.length
        : diagnostics?.backupCount ?? backupMods.length;

    const backupFolderConflict = useMemo(
        () => isSameFolder(config.modsDir, config.backupDir),
        [config.modsDir, config.backupDir]
    );

    const backupFolderFeedback = useMemo(() => {
        if (backupFolderConflict) {
            return {
                text: 'Backup folder matches Mods folder — incompatible mods would remain in mods.',
                kind: 'warning',
            };
        }
        if (isOutsideModsFolder(config.modsDir, config.backupDir)) {
            return {
                text: 'Backup folder is outside the selected Mods folder.',
                kind: 'note',
            };
        }
        return { text: '', kind: 'note' };
    }, [backupFolderConflict, config.modsDir, config.backupDir]);

    const targetVersionWarning = useMemo(
        () => getTargetVersionWarning(config.targetVersion),
        [config.targetVersion]
    );

    const isMac = useMemo(() => {
        if (diagnostics?.goOS) {
            return diagnostics.goOS.toLowerCase() === 'darwin';
        }
        return typeof navigator !== 'undefined' && /mac/i.test(navigator.platform || '');
    }, [diagnostics?.goOS]);

    const saveShortcut = isMac ? '⌘S' : 'Ctrl+S';

    const preflightCounts = useMemo(() => {
        const counts = { updates: 0, upToDate: 0, backup: 0, unmatched: 0 };
        for (const mod of scan.mods) {
            if (mod.update?.isUpdate) {
                counts.updates += 1;
            } else if (mod.update && !mod.update.isUpdate) {
                counts.upToDate += 1;
            } else if (mod.match && !mod.update && config.targetVersion.trim() !== '') {
                counts.backup += 1;
            } else if (!mod.match && mod.error) {
                counts.unmatched += 1;
            }
        }
        return counts;
    }, [scan.mods, config.targetVersion]);

    const filteredMods = useMemo(() => {
        const query = searchQuery.trim().toLowerCase();
        const activeFilter = isResolvedCurrent ? statusFilter : 'all';
        return scan.mods.filter((mod) => {
            if (activeFilter === 'updates' && !mod.update?.isUpdate) return false;
            if (activeFilter === 'backup' && !(mod.match && !mod.update && config.targetVersion.trim() !== '')) return false;
            if (activeFilter === 'uptodate' && !(mod.update && !mod.update.isUpdate)) return false;
            if (activeFilter === 'unmatched' && !(!mod.match && mod.error)) return false;
            if (!query) return true;
            return (
                mod.fileName.toLowerCase().includes(query) ||
                (mod.match?.name || '').toLowerCase().includes(query)
            );
        });
    }, [scan.mods, searchQuery, statusFilter, isResolvedCurrent, config.targetVersion]);

    const filteredFolders = useMemo(() => {
        const list = folderListing?.folders || [];
        const q = folderFilter.trim().toLowerCase();
        if (!q) return list;
        return list.filter((entry) => entry.label.toLowerCase().includes(q));
    }, [folderListing, folderFilter]);

    const looksLikeModsTarget = useMemo(() => {
        if (!folderListing) return false;
        return Boolean(
            folderListing.hasJarFiles || /(?:^|[\\/])mods$/i.test(folderListing.currentPath || '')
        );
    }, [folderListing]);

    const primaryStep = useMemo(() => {
        if (isScanStale) {
            return 'scan';
        }
        if (isUpdateReady) {
            return 'update';
        }
        if (hasScanned && scan.mods.length > 0) {
            return 'resolve';
        }
        return 'scan';
    }, [isScanStale, isUpdateReady, hasScanned, scan.mods.length]);

    useEffect(() => {
        if (confirmingUpdate && confirmRegionRef.current) {
            confirmRegionRef.current.focus();
        }
    }, [confirmingUpdate]);

    async function refreshDiagnostics() {
        try {
            const info = await GetDiagnostics();
            if (info) {
                setDiagnostics(info);
            }
        } catch (err) {
            console.error(err);
        }
    }

    useEffect(() => {
        let active = true;
        (async () => {
            try {
                const cfg = await GetConfig();
                if (active && cfg) {
                    const merged = { ...emptyConfig, ...cfg };
                    setConfig(merged);
                    setSavedConfig(merged);
                }
                if (active) {
                    setStatus('Config loaded.');
                }
            } catch (err) {
                console.error(err);
                if (active) {
                    const msg = formatError(err, 'Unable to load saved configuration.');
                    setStatus('Failed to load config.');
                    setActionError({ message: `Config load failed: ${msg}` });
                }
            } finally {
                if (active) {
                    await refreshDiagnostics();
                }
            }
        })();

        return () => {
            active = false;
        };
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

    useEffect(() => {
        return () => {
            if (saveFeedbackTimerRef.current) clearTimeout(saveFeedbackTimerRef.current);
            if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
        };
    }, []);

    useEffect(() => {
        const onKeyDown = (event) => {
            if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's') {
                event.preventDefault();
                if (!isBusy && isDirty) {
                    saveConfig();
                }
            } else if (event.key === 'Escape' && !isBusy) {
                if (confirmingUpdate) {
                    setConfirmingUpdate(false);
                } else if (browsingModsFolder) {
                    setBrowsingModsFolder(false);
                }
            } else if (
                event.key === '/' &&
                !event.metaKey &&
                !event.ctrlKey &&
                !event.altKey &&
                searchInputRef.current &&
                !['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement?.tagName || '') &&
                !document.activeElement?.isContentEditable
            ) {
                event.preventDefault();
                searchInputRef.current.focus();
                searchInputRef.current.select();
            }
        };

        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    });

    const clearResolvedState = () => {
        setResolvedKey('');
        setResolvedTargetVersion('');
        setStatusFilter('all');
    };

    const clearLocalSaveFeedback = () => {
        if (saveFeedbackTimerRef.current) {
            clearTimeout(saveFeedbackTimerRef.current);
            saveFeedbackTimerRef.current = null;
        }
        setSavedLocally(false);
    };

    const showLocalSaveFeedback = () => {
        if (saveFeedbackTimerRef.current) {
            clearTimeout(saveFeedbackTimerRef.current);
        }
        setSavedLocally(true);
        saveFeedbackTimerRef.current = setTimeout(() => {
            setSavedLocally(false);
            saveFeedbackTimerRef.current = null;
        }, 3500);
    };

    const updateConfig = (key) => (event) => {
        const { type, checked, value } = event.target;
        setConfig((prev) => ({
            ...prev,
            [key]: type === 'checkbox' ? checked : value,
        }));
        setFieldErrors((prev) => {
            if (!prev[key]) return prev;
            const next = { ...prev };
            delete next[key];
            return next;
        });
        if (key === 'modsDir' || key === 'targetVersion' || key === 'loader') {
            setStatusFilter('all');
            setPostUpdateActions({});
        }
        clearLocalSaveFeedback();
        setConfirmingUpdate(false);
    };

    const discardChanges = () => {
        setConfig(savedConfig);
        setFieldErrors({});
        setStatusFilter('all');
        setPostUpdateActions({});
        clearLocalSaveFeedback();
        setConfirmingUpdate(false);
        if (!hasScanned && updateResult.actions.length === 0) {
            setStatus('Reverted unsaved changes.');
        }
    };

    const persistConfig = async (nextConfig = config) => {
        await SaveConfig(nextConfig);
        const persisted = await GetConfig();
        const synced = persisted ? { ...emptyConfig, ...persisted } : nextConfig;
        setConfig(synced);
        setSavedConfig(synced);
        await refreshDiagnostics();
        return synced;
    };

    const saveConfig = async () => {
        if (isBusy || !isDirty) return;
        const shouldMirrorTopStatus = !hasScanned && updateResult.actions.length === 0;
        setBusyAction('saving');
        setActionError(null);
        if (shouldMirrorTopStatus) {
            setStatus('Saving config...');
        }
        try {
            await persistConfig(config);
            setFieldErrors({});
            showLocalSaveFeedback();
            if (shouldMirrorTopStatus) {
                setStatus('Config saved.');
            }
        } catch (err) {
            console.error(err);
            const msg = formatError(err, 'Unable to write config file.');
            setStatus('Failed to save config.');
            setActionError({ message: `Save failed: ${msg}`, retry: 'save' });
        } finally {
            setBusyAction(null);
        }
    };

    const applyDirectoryValue = (key, selectedPath) => {
        setConfig((prev) => ({ ...prev, [key]: selectedPath }));
        setFieldErrors((prev) => {
            if (!prev[key]) return prev;
            const next = { ...prev };
            delete next[key];
            return next;
        });
        if (key === 'modsDir') {
            setStatusFilter('all');
            setPostUpdateActions({});
        }
        clearLocalSaveFeedback();
        setConfirmingUpdate(false);
    };

    const loadFolderListing = async (targetDir = '') => {
        setFolderLoading(true);
        setFolderError('');
        try {
            const listing = await BrowseDirectories(targetDir);
            setFolderListing(listing);
            setFolderFilter('');
        } catch (err) {
            console.error(err);
            setFolderError(formatError(err, 'Unable to read folder contents.'));
        } finally {
            setFolderLoading(false);
        }
    };

    const toggleModsFolderBrowser = async () => {
        if (isBusy) return;
        if (browsingModsFolder) {
            setBrowsingModsFolder(false);
            return;
        }
        setBrowsingModsFolder(true);
        await loadFolderListing('');
    };

    const applyModsDirFromBrowser = (selectedPath) => {
        if (!selectedPath) return;
        applyDirectoryValue('modsDir', selectedPath);
        setBrowsingModsFolder(false);
    };

    const selectDirectory = async (title, currentValue, key) => {
        if (isBusy) return;
        try {
            const selected = await SelectDirectory(title, currentValue || '');
            if (selected) {
                applyDirectoryValue(key, selected);
                if (key === 'modsDir') {
                    setBrowsingModsFolder(false);
                }
            }
        } catch (err) {
            console.error(err);
            setStatus('Failed to open folder dialog.');
            setActionError({ message: `Folder picker failed: ${formatError(err, 'Unknown error')}` });
        }
    };

    const validateFields = ({ requireModsDir = true, requireTargetVersion = false } = {}) => {
        const errors = {};
        if (requireModsDir && !config.modsDir.trim()) {
            errors.modsDir = 'Enter or choose a Minecraft mods folder.';
        }
        if (requireTargetVersion && !config.targetVersion.trim()) {
            errors.targetVersion = 'Enter a target Minecraft version (e.g. 1.21.1).';
        }
        setFieldErrors(errors);
        if (errors.modsDir) {
            if (browsingModsFolder) setBrowsingModsFolder(false);
            if (modsDirRef.current) modsDirRef.current.focus();
        } else if (errors.targetVersion && targetVersionRef.current) {
            targetVersionRef.current.focus();
        }
        return Object.keys(errors).length === 0;
    };

    const runScan = async () => {
        if (isBusy) return;
        if (!validateFields({ requireModsDir: true })) return;

        setBusyAction('scanning');
        setActionError(null);
        setConfirmingUpdate(false);
        setUpdateResult(emptyUpdateResult);
        setPostUpdateActions({});
        clearLocalSaveFeedback();
        setStatus('Scanning mods folder...');
        try {
            const activeCfg = isDirty ? await persistConfig(config) : config;
            const result = await ScanMods();
            setScan(result || emptyScan);
            setHasScanned(true);
            setScannedModsDir(normalizeDirPath(activeCfg.modsDir));
            clearResolvedState();
            await refreshDiagnostics();
            const count = result?.mods?.length ?? 0;
            setStatus(`Scan complete: ${pluralize(count, 'mod')} found.`);
        } catch (err) {
            console.error(err);
            const msg = formatError(err, 'Check mods folder path.');
            setStatus('Scan failed. Check mods folder path.');
            setActionError({ message: `Scan failed: ${msg}`, retry: 'scan' });
        } finally {
            setBusyAction(null);
        }
    };

    const resolveMods = async () => {
        if (isBusy) return;
        if (!validateFields({ requireModsDir: true, requireTargetVersion: true })) return;

        setBusyAction('resolving');
        setActionError(null);
        setConfirmingUpdate(false);
        setUpdateResult(emptyUpdateResult);
        setPostUpdateActions({});
        clearLocalSaveFeedback();
        setProgress({
            current: 0,
            total: scan.mods.length,
            message: 'Checking Modrinth compatibility...',
        });
        setStatus('Checking Modrinth compatibility...');
        try {
            const activeCfg = isDirty ? await persistConfig(config) : config;
            const result = await ResolveMods();
            setScan(result || emptyScan);
            setHasScanned(true);
            setScannedModsDir(normalizeDirPath(activeCfg.modsDir));
            setResolvedKey(resolveKeyForConfig(activeCfg));
            setResolvedTargetVersion(normalizeConfigValues(activeCfg).targetVersion);
            setStatusFilter('all');
            await refreshDiagnostics();
            const count = result?.mods?.length ?? 0;
            setStatus(`Compatibility check complete: ${pluralize(count, 'mod')} checked.`);
        } catch (err) {
            console.error(err);
            if (isCanceledError(err)) {
                setStatus('Compatibility check canceled.');
            } else {
                const msg = formatError(err, 'Check your internet connection.');
                setStatus('Compatibility check failed.');
                setActionError({ message: `Compatibility check failed: ${msg}`, retry: 'resolve' });
            }
        } finally {
            setBusyAction(null);
        }
    };

    const requestUpdate = async () => {
        if (isBusy || !isUpdateReady) return;
        if (!validateFields({ requireModsDir: true, requireTargetVersion: true })) return;

        if (isDirty) {
            setBusyAction('saving');
            setActionError(null);
            try {
                await persistConfig(config);
            } catch (err) {
                console.error(err);
                const msg = formatError(err, 'Unable to save config before updating.');
                setStatus('Failed to save config.');
                setActionError({ message: `Save failed: ${msg}`, retry: 'save' });
                return;
            } finally {
                setBusyAction(null);
            }
        }

        if (!isResolvedCurrent && !(hasScanned && !isScanStale && scan.mods.length === 0 && config.autoRestore)) {
            setActionError({
                message: 'Run Check Updates for the current folder and target version before updating so you can review changes first.',
                retry: 'resolve',
                retryLabel: 'Check Updates',
            });
            return;
        }

        setActionError(null);
        setConfirmingUpdate(true);
    };

    const confirmUpdate = async () => {
        if (isBusy) return;
        setConfirmingUpdate(false);
        setBusyAction('updating');
        setActionError(null);
        clearLocalSaveFeedback();
        setStatus('Updating mods for target version...');
        setProgress({ current: 0, total: 0, message: '' });
        const prevFileNames = new Set(scan.mods.map((mod) => mod.fileName));
        try {
            const activeCfg = isDirty ? await persistConfig(config) : config;
            const result = await UpdateMods();
            setUpdateResult(result || emptyUpdateResult);
            try {
                const refreshed = await ScanMods();
                const refreshedScan = refreshed || emptyScan;
                setScan(refreshedScan);
                setHasScanned(true);
                setScannedModsDir(normalizeDirPath(activeCfg.modsDir));
                setPostUpdateActions(
                    mapActionsToMods(refreshedScan.mods || [], result?.actions || [], prevFileNames)
                );
                clearResolvedState();
            } catch (scanErr) {
                console.error(scanErr);
            }
            await refreshDiagnostics();
            setStatus('Update finished.');
        } catch (err) {
            console.error(err);
            if (isCanceledError(err)) {
                setStatus('Update canceled.');
            } else {
                const msg = formatError(err, 'Check target version and paths.');
                setStatus('Update failed. Check target version and paths.');
                setActionError({ message: `Update failed: ${msg}`, retry: 'update' });
            }
        } finally {
            setBusyAction(null);
        }
    };

    const cancelActiveOperation = async () => {
        setStatus('Canceling...');
        try {
            await CancelOperation();
        } catch (err) {
            console.error(err);
        }
    };

    const retryFailedAction = () => {
        if (!actionError?.retry || isBusy) return;
        const target = actionError.retry;
        setActionError(null);
        if (target === 'save') saveConfig();
        else if (target === 'scan') runScan();
        else if (target === 'resolve') resolveMods();
        else if (target === 'update') confirmUpdate();
    };

    const copySha1 = async (fileName, sha1) => {
        try {
            if (navigator?.clipboard?.writeText) {
                await navigator.clipboard.writeText(sha1);
                if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
                setCopiedShaFile(fileName);
                copyTimerRef.current = setTimeout(() => {
                    setCopiedShaFile('');
                    copyTimerRef.current = null;
                }, 2000);
            }
        } catch (err) {
            console.error(err);
        }
    };

    const buttonStyleFor = (step) => {
        if (primaryStep === step) return 'primary';
        if (step === 'resolve' && hasScanned && !isScanStale && !isResolvedCurrent) return 'secondary';
        return 'ghost';
    };

    const progressPercent = progress.total > 0
        ? Math.min(100, Math.round((progress.current / progress.total) * 100))
        : 0;

    return (
        <div className="app">
            <header className="hero">
                <div className="hero-title">
                    <h1>Mod Updater</h1>
                    <p className="subtitle">
                        Update Fabric and Forge mods from Modrinth, with automatic backup for incompatible files.
                    </p>
                </div>
                <div className="status-pill" role="status" aria-live="polite">
                    <span className="status-label">Status</span>
                    <span className="status-text">{status}</span>
                </div>
            </header>

            <main className="grid">
                <section className="panel settings-panel" aria-labelledby="settings-heading">
                    <div className="panel-header">
                        <div className="panel-title-group">
                            <h2 id="settings-heading">Settings</h2>
                            {isDirty && <span className="dirty-badge">Unsaved changes</span>}
                            {!isDirty && savedLocally && (
                                <span className="save-badge" role="status">Saved</span>
                            )}
                        </div>
                        <div className="panel-actions">
                            {isDirty && (
                                <button
                                    type="button"
                                    className="ghost"
                                    onClick={discardChanges}
                                    disabled={isBusy}
                                >
                                    Discard
                                </button>
                            )}
                            <button
                                type="button"
                                className={isDirty ? 'secondary' : 'ghost'}
                                title={`Save settings (${saveShortcut})`}
                                onClick={saveConfig}
                                disabled={isBusy || !isDirty}
                            >
                                {isSaving ? 'Saving...' : 'Save'}
                            </button>
                        </div>
                    </div>

                    <div className="settings-stack">
                        <DirectoryField
                            id="modsDir"
                            label="Mods folder"
                            value={config.modsDir}
                            placeholder="/path/to/.minecraft/mods"
                            buttonLabel="Choose mods folder from OS config root"
                            disabled={isBusy}
                            error={fieldErrors.modsDir}
                            inputRef={modsDirRef}
                            headerAction={
                                <button
                                    type="button"
                                    className="field-mode-btn"
                                    aria-expanded={browsingModsFolder}
                                    disabled={isBusy}
                                    onClick={toggleModsFolderBrowser}
                                >
                                    {browsingModsFolder ? 'Type path' : 'Browse folders'}
                                </button>
                            }
                            customBody={
                                browsingModsFolder ? (
                                    <div className="folder-browser" role="region" aria-label="Mods folder navigator">
                                        <div className="folder-shortcuts">
                                            {(folderListing?.shortcuts || []).map((shortcut) => (
                                                <button
                                                    key={shortcut.path}
                                                    type="button"
                                                    className={`folder-shortcut-btn ${
                                                        folderListing?.currentPath === shortcut.path ? 'active' : ''
                                                    }`}
                                                    disabled={isBusy || folderLoading}
                                                    onClick={() => loadFolderListing(shortcut.path)}
                                                >
                                                    {shortcut.label}
                                                </button>
                                            ))}
                                            {folderListing?.parentPath && (
                                                <button
                                                    type="button"
                                                    className="folder-shortcut-btn"
                                                    disabled={isBusy || folderLoading}
                                                    onClick={() => loadFolderListing(folderListing.parentPath)}
                                                >
                                                    Up
                                                </button>
                                            )}
                                        </div>

                                        <div className="folder-current" title={folderListing?.currentPath || ''}>
                                            <span className="folder-current-path mono">
                                                {folderListing?.currentPath || 'Loading OS config folder...'}
                                            </span>
                                            {folderListing?.hasJarFiles && (
                                                <span className="folder-mods-badge">.jar files</span>
                                            )}
                                        </div>

                                        {folderError && (
                                            <p className="field-error" role="alert">
                                                {folderError}
                                            </p>
                                        )}

                                        <input
                                            type="search"
                                            className="folder-filter-input"
                                            value={folderFilter}
                                            disabled={isBusy}
                                            onChange={(e) => setFolderFilter(e.target.value)}
                                            placeholder="Filter subfolders..."
                                            aria-label="Filter subfolders"
                                        />

                                        <ul className="folder-list" aria-label="Subfolders">
                                            {folderLoading ? (
                                                <li className="folder-empty">Reading directory...</li>
                                            ) : filteredFolders.length === 0 ? (
                                                <li className="folder-empty">
                                                    {folderListing?.folders?.length
                                                        ? 'No matching subfolders.'
                                                        : 'No subfolders inside this directory.'}
                                                </li>
                                            ) : (
                                                filteredFolders.map((entry) => {
                                                    const isMods = entry.label.toLowerCase() === 'mods';
                                                    return (
                                                        <li key={entry.path} className="folder-entry">
                                                            <button
                                                                type="button"
                                                                className="folder-entry-btn"
                                                                disabled={isBusy}
                                                                onClick={() => loadFolderListing(entry.path)}
                                                            >
                                                                <span className="folder-entry-name">{entry.label}</span>
                                                                {isMods && <span className="folder-mods-badge">mods</span>}
                                                            </button>
                                                            {isMods && (
                                                                <button
                                                                    type="button"
                                                                    className="ghost folder-pick-btn"
                                                                    disabled={isBusy}
                                                                    onClick={() => applyModsDirFromBrowser(entry.path)}
                                                                >
                                                                    Select
                                                                </button>
                                                            )}
                                                        </li>
                                                    );
                                                })
                                            )}
                                        </ul>

                                        <div className="folder-browser-footer">
                                            <button
                                                type="button"
                                                className={looksLikeModsTarget ? 'primary' : 'secondary'}
                                                disabled={isBusy || folderLoading || !folderListing?.currentPath}
                                                onClick={() => applyModsDirFromBrowser(folderListing?.currentPath)}
                                            >
                                                Use this folder
                                            </button>
                                            <button
                                                type="button"
                                                className="ghost"
                                                disabled={isBusy}
                                                onClick={() =>
                                                    selectDirectory(
                                                        'Select mods folder',
                                                        folderListing?.currentPath || '',
                                                        'modsDir'
                                                    )
                                                }
                                            >
                                                OS Dialog
                                            </button>
                                        </div>
                                    </div>
                                ) : null
                            }
                            onChange={updateConfig('modsDir')}
                            onSelect={() => selectDirectory('Select mods folder', '', 'modsDir')}
                        />

                        <DirectoryField
                            id="backupDir"
                            label="Backup folder"
                            value={config.backupDir}
                            placeholder="/path/to/backup"
                            buttonLabel="Choose backup folder"
                            disabled={isBusy}
                            note={backupFolderFeedback.text}
                            noteKind={backupFolderFeedback.kind}
                            onChange={updateConfig('backupDir')}
                            onSelect={() => selectDirectory('Select backup folder', config.backupDir, 'backupDir')}
                        />

                        <div className="field-group">
                            <div className="field">
                                <label htmlFor="targetVersion">Target Minecraft version</label>
                                <input
                                    ref={targetVersionRef}
                                    id="targetVersion"
                                    type="text"
                                    className="mono-input"
                                    list="mc-version-suggestions"
                                    value={config.targetVersion}
                                    disabled={isBusy}
                                    aria-invalid={Boolean(fieldErrors.targetVersion)}
                                    aria-describedby={fieldErrors.targetVersion ? 'targetVersion-error' : undefined}
                                    onChange={updateConfig('targetVersion')}
                                    placeholder="e.g. 1.21.1"
                                />
                                <datalist id="mc-version-suggestions">
                                    {versionSuggestions.map((version) => (
                                        <option key={version} value={version} />
                                    ))}
                                </datalist>
                                {targetVersionWarning && !fieldErrors.targetVersion && (
                                    <span className="field-note field-warning">{targetVersionWarning}</span>
                                )}
                                {fieldErrors.targetVersion && (
                                    <p id="targetVersion-error" className="field-error" role="alert">
                                        {fieldErrors.targetVersion}
                                    </p>
                                )}
                            </div>
                            <div className="field">
                                <label htmlFor="loader">Loader</label>
                                <select
                                    id="loader"
                                    value={config.loader}
                                    disabled={isBusy}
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
                                disabled={isBusy}
                                onChange={updateConfig('autoRestore')}
                            />
                            <span>Auto-restore backed-up mods when compatible versions appear</span>
                        </label>

                        <div className="settings-footer">
                            <span className="shortcut-hint">
                                Shortcuts: {saveShortcut} saves · / searches mods · Esc closes confirm
                            </span>
                            <details className="help-disclosure">
                                <summary>How matching &amp; backups work</summary>
                                <p className="help-copy">
                                    Mods are matched on Modrinth by file SHA-1. Enter a full Minecraft release like <code>1.21.1</code>. Mods missing from Modrinth are skipped; incompatible mods move to Backup folder and restore automatically when compatible versions release.
                                </p>
                            </details>
                        </div>
                    </div>
                </section>

                <section className="panel workspace-panel" aria-labelledby="mods-heading">
                    <div className="panel-header">
                        <h2 id="mods-heading">Mods</h2>
                        <div className="panel-actions">
                            <button
                                type="button"
                                className={buttonStyleFor('scan')}
                                onClick={runScan}
                                disabled={isBusy}
                            >
                                {isScanning ? 'Scanning...' : 'Scan'}
                            </button>
                            <button
                                type="button"
                                className={buttonStyleFor('resolve')}
                                onClick={resolveMods}
                                disabled={isBusy}
                            >
                                {isResolving ? 'Checking...' : 'Check Updates'}
                            </button>
                            <button
                                type="button"
                                className={buttonStyleFor('update')}
                                onClick={requestUpdate}
                                title={
                                    isUpdateReady
                                        ? 'Apply updates and move incompatible mods to backup'
                                        : 'Run Check Updates first'
                                }
                                disabled={isBusy || !isUpdateReady}
                            >
                                {isUpdating ? 'Updating...' : 'Update'}
                            </button>
                            {(isResolving || isUpdating) && (
                                <button type="button" className="danger" onClick={cancelActiveOperation}>
                                    Cancel
                                </button>
                            )}
                        </div>
                    </div>

                    <p className="workflow-note">
                        Scan and Check Updates are read-only previews. Update replaces compatible mods and moves incompatible ones to Backup folder.
                    </p>

                    {(isResolving || isUpdating) && (
                        <div className="progress inline-progress" role="status" aria-live="polite">
                            <div className="progress-bar">
                                <div className="progress-fill" style={{ width: `${progressPercent}%` }} />
                            </div>
                            <div className="progress-meta">
                                <span className="progress-message">{progress.message || 'Working...'}</span>
                                <span className="progress-pct">
                                    {progress.total ? `${progress.current}/${progress.total} (${progressPercent}%)` : '—'}
                                </span>
                            </div>
                        </div>
                    )}

                    {actionError && (
                        <div className="errors action-error" role="alert">
                            <div className="action-error-row">
                                <span>{actionError.message}</span>
                                <div className="action-error-buttons">
                                    {actionError.retry && (
                                        <button type="button" className="ghost" onClick={retryFailedAction} disabled={isBusy}>
                                            {actionError.retryLabel || 'Try again'}
                                        </button>
                                    )}
                                    <button
                                        type="button"
                                        className="ghost"
                                        onClick={() => setActionError(null)}
                                    >
                                        Dismiss
                                    </button>
                                </div>
                            </div>
                        </div>
                    )}

                    {confirmingUpdate && (
                        <div
                            ref={confirmRegionRef}
                            tabIndex={-1}
                            className="preflight-confirm"
                            role="region"
                            aria-label="Confirm mod update"
                        >
                            <p className="preflight-title">
                                Apply changes for Minecraft {config.targetVersion.trim()} ({config.loader})?
                            </p>
                            <p className="preflight-summary">
                                {scan.mods.length === 0
                                    ? `Mods folder is empty. Update will check ${pluralize(backupCount, 'backed-up mod')} for restore.`
                                    : `${preflightCounts.updates} to update · ${preflightCounts.backup} incompatible → Backup · ${preflightCounts.upToDate} up to date · ${preflightCounts.unmatched} unmatched${
                                        config.autoRestore && backupCount > 0
                                            ? ` · checks ${pluralize(backupCount, 'backed-up mod')} for restore`
                                            : ''
                                    }`}
                            </p>
                            <div className="panel-actions">
                                <button type="button" className="primary" onClick={confirmUpdate} disabled={isBusy}>
                                    Confirm Update
                                </button>
                                <button
                                    type="button"
                                    className="ghost"
                                    onClick={() => setConfirmingUpdate(false)}
                                    disabled={isBusy}
                                >
                                    Cancel
                                </button>
                            </div>
                        </div>
                    )}

                    <div className="meta">
                        <span>{pluralize(scan.mods.length, 'mod')}</span>
                        {backupCount > 0 && (
                            <button
                                type="button"
                                className={`backup-toggle ${showBackups ? 'active' : ''}`}
                                aria-expanded={showBackups}
                                aria-controls="backup-mods-panel"
                                onClick={() => setShowBackups((prev) => !prev)}
                            >
                                <span>Backed-up mods ({backupCount})</span>
                            </button>
                        )}
                        <span>{pluralize(scan.errors.length, 'error')}</span>
                        {isResolvedCurrent && (
                            <span className="preflight-counts">
                                {preflightCounts.updates} to update · {preflightCounts.backup} to backup · {preflightCounts.upToDate} up to date · {preflightCounts.unmatched} unmatched
                            </span>
                        )}
                        {isScanStale ? (
                            <span className="stale-note">Mods folder changed — run Scan or Check Updates again</span>
                        ) : (
                            resolvedKey &&
                            !isResolvedCurrent && (
                                <span className="stale-note">Settings changed — run Check Updates again</span>
                            )
                        )}
                    </div>

                    {showBackups && backupCount > 0 && (
                        <div id="backup-mods-panel" className="backup-drawer" role="region" aria-label="Backed-up mods">
                            <div className="backup-drawer-header">
                                <h3>Backed-up mods ({backupCount})</h3>
                                <button
                                    type="button"
                                    className="ghost dismiss-updates"
                                    onClick={() => setShowBackups(false)}
                                >
                                    Close
                                </button>
                            </div>
                            {backupMods.length > 0 ? (
                                <ul>
                                    {backupMods.map((entry) => (
                                        <li key={entry.path || entry.fileName}>
                                            <span className="backup-file">{entry.fileName}</span>
                                            <span className="chip">{formatFileSize(entry.size)}</span>
                                        </li>
                                    ))}
                                </ul>
                            ) : (
                                <p className="backup-empty">Run Scan or Refresh diagnostics to list backed-up files.</p>
                            )}
                        </div>
                    )}

                    {scan.mods.length > 0 && (
                        <div className="list-toolbar">
                            <input
                                ref={searchInputRef}
                                type="search"
                                className="list-search"
                                value={searchQuery}
                                onChange={(e) => setSearchQuery(e.target.value)}
                                placeholder="Filter mods by name... (/)"
                                aria-label="Filter mods by name"
                            />
                            {isResolvedCurrent && (
                                <div className="filter-pills" role="group" aria-label="Filter mods by status">
                                    {[
                                        ['all', `All (${scan.mods.length})`],
                                        ['updates', `Updates (${preflightCounts.updates})`],
                                        ['backup', `Backup (${preflightCounts.backup})`],
                                        ['uptodate', `Up to date (${preflightCounts.upToDate})`],
                                        ['unmatched', `Unmatched (${preflightCounts.unmatched})`],
                                    ].map(([key, label]) => (
                                        <button
                                            key={key}
                                            type="button"
                                            className={`filter-pill ${statusFilter === key ? 'active' : ''}`}
                                            aria-pressed={statusFilter === key}
                                            onClick={() => setStatusFilter(key)}
                                        >
                                            {label}
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>
                    )}

                    <ErrorList title="Scan errors" errors={scan.errors} />
                    <ErrorList title="Update errors" errors={updateResult.errors} />

                    {updateResult.actions.length > 0 && (
                        <div className="updates">
                            <div className="updates-header">
                                <h3>Last update results</h3>
                                <button
                                    type="button"
                                    className="ghost dismiss-updates"
                                    onClick={() => setUpdateResult(emptyUpdateResult)}
                                >
                                    Dismiss
                                </button>
                            </div>
                            <ul>
                                {updateResult.actions.map((action, index) => (
                                    <li key={`${action.fileName}-${index}`} className={`action ${action.action}`}>
                                        <span className="action-file">{action.fileName}</span>
                                        <span className="action-msg">
                                            <span className="action-badge">{getActionLabel(action.action)}</span>
                                            {action.message ? ` · ${action.message}` : ''}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}

                    <div className="list">
                        {scan.mods.length === 0 ? (
                            <div className="empty">
                                {backupCount > 0 ? (
                                    <div className="empty-filtered">
                                        <p>
                                            No active mods found in Mods folder. {pluralize(backupCount, 'mod')} currently in Backup folder.
                                        </p>
                                        {!showBackups && (
                                            <button
                                                type="button"
                                                className="ghost"
                                                onClick={() => setShowBackups(true)}
                                            >
                                                Inspect backed-up mods ({backupCount})
                                            </button>
                                        )}
                                    </div>
                                ) : (
                                    'No mods scanned yet. Choose your Mods folder and click Scan.'
                                )}
                            </div>
                        ) : filteredMods.length === 0 ? (
                            <div className="empty empty-filtered">
                                <p>No mods match the current filter.</p>
                                <button
                                    type="button"
                                    className="ghost"
                                    onClick={() => {
                                        setSearchQuery('');
                                        setStatusFilter('all');
                                    }}
                                >
                                    Reset filters
                                </button>
                            </div>
                        ) : (
                            filteredMods.map((mod) => {
                                const postAction = postUpdateActions[mod.fileName];
                                const showShaDiagnostic = Boolean(!mod.match && mod.error);
                                return (
                                    <div key={mod.path} className="list-item" title={`SHA1 ${mod.sha1}`}>
                                        <div>
                                            <div className="list-title">{mod.fileName}</div>
                                            {!mod.match && !mod.error && !postAction && (
                                                <div className="list-sub">
                                                    {isScanStale
                                                        ? 'Mods folder changed — run Scan to refresh'
                                                        : 'Ready to check compatibility'}
                                                </div>
                                            )}
                                            {!mod.match && !mod.error && postAction && (
                                                <div className={`list-sub post-action ${postAction.action}`}>
                                                    {getActionLabel(postAction.action)}
                                                    {postAction.toVersion ? ` → ${postAction.toVersion}` : ''}
                                                    {postAction.message ? ` · ${postAction.message}` : ''}
                                                </div>
                                            )}
                                            {mod.match && (
                                                <div className="list-sub">
                                                    Modrinth {mod.match.versionNumber} · {mod.match.name}
                                                </div>
                                            )}
                                            {mod.update && isResolvedCurrent && (
                                                <div className={`list-sub ${mod.update.isUpdate ? 'update' : 'uptodate'}`}>
                                                    {mod.update.isUpdate
                                                        ? `Update available → ${mod.update.versionNumber}`
                                                        : `Up to date for ${resolvedTargetVersion || config.targetVersion.trim()}`}
                                                </div>
                                            )}
                                            {mod.update && !isResolvedCurrent && (
                                                <div className="list-sub stale">
                                                    Checked for {resolvedTargetVersion || 'previous settings'} — run Check Updates again
                                                </div>
                                            )}
                                            {isResolvedCurrent && mod.match && !mod.update && (
                                                <div className="list-sub backup">
                                                    No compatible release for {resolvedTargetVersion || config.targetVersion.trim()} — moves to backup on Update
                                                </div>
                                            )}
                                            {!isResolvedCurrent && mod.match && !mod.update && (
                                                <div className="list-sub stale">
                                                    Checked for {resolvedTargetVersion || 'previous settings'} — compatibility may differ
                                                </div>
                                            )}
                                            {mod.error && (
                                                <div className="list-sub error">
                                                    {mod.error === 'Not found on Modrinth'
                                                        ? 'Not on Modrinth — skipped on Update'
                                                        : mod.error}
                                                </div>
                                            )}
                                            {showShaDiagnostic && (
                                                <details className="sha-disclosure">
                                                    <summary>SHA-1 diagnostic</summary>
                                                    <div className="sha-detail-row">
                                                        <span className="list-sub list-sha">SHA1 {mod.sha1}</span>
                                                        <button
                                                            type="button"
                                                            className="ghost sha-copy-btn"
                                                            aria-label={`Copy SHA-1 for ${mod.fileName}`}
                                                            onClick={() => copySha1(mod.fileName, mod.sha1)}
                                                        >
                                                            {copiedShaFile === mod.fileName ? 'Copied' : 'Copy SHA-1'}
                                                        </button>
                                                    </div>
                                                </details>
                                            )}
                                        </div>
                                        <div className="chip">{formatFileSize(mod.size)}</div>
                                    </div>
                                );
                            })
                        )}
                    </div>
                </section>

                <details className="panel full diagnostics-details">
                    <summary className="diagnostics-summary">
                        <span className="diagnostics-title">
                            <svg className="diagnostics-chevron" viewBox="0 0 24 24" aria-hidden="true">
                                <path d="m9 6 6 6-6 6" />
                            </svg>
                            System Diagnostics
                        </span>
                        <span className="diagnostics-hint">
                            Config &amp; environment
                        </span>
                    </summary>
                    <div className="diagnostics-body">
                        {diagnostics ? (
                            <div className="diagnostics-grid">
                                <div>
                                    <span className="diag-label">Config file</span>
                                    <span className="diag-value mono">{diagnostics.configPath || '—'}</span>
                                </div>
                                <div>
                                    <span className="diag-label">Platform</span>
                                    <span className="diag-value mono">{diagnostics.goOS}/{diagnostics.goArch}</span>
                                </div>
                                <div>
                                    <span className="diag-label">Saved loader</span>
                                    <span className="diag-value">{diagnostics.loader || '—'}</span>
                                </div>
                                <div>
                                    <span className="diag-label">Auto-restore</span>
                                    <span className="diag-value">{diagnostics.autoRestore ? 'On' : 'Off'}</span>
                                </div>
                                <div className="diagnostics-actions">
                                    <button type="button" className="ghost" onClick={refreshDiagnostics} disabled={isBusy}>
                                        Refresh
                                    </button>
                                </div>
                            </div>
                        ) : (
                            <div className="diagnostics-actions">
                                <span className="diag-value">No diagnostics loaded.</span>
                                <button type="button" className="ghost" onClick={refreshDiagnostics} disabled={isBusy}>
                                    Refresh
                                </button>
                            </div>
                        )}
                    </div>
                </details>
            </main>
        </div>
    );
}

export default App;
