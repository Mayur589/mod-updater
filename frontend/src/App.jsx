import { useEffect, useMemo, useRef, useState } from 'react';
import './App.css';
import {
    BrowseDirectories,
    CancelOperation,
    GetConfig,
    GetDiagnostics,
    InstallDependencies,
    ResolveMods,
    SaveConfig,
    ScanMods,
    SelectDirectory,
    UpdateMods,
} from '../wailsjs/go/main/App';
import { EventsOff, EventsOn } from '../wailsjs/runtime/runtime';

const loaderOptions = [
    { value: 'fabric', label: 'Fabric' },
    { value: 'forge', label: 'Forge' },
];

const versionSuggestions = ['26.3', '1.21.4', '1.21.1', '1.20.4', '1.20.1', '1.19.2'];

const emptyConfig = {
    modsDir: '',
    backupDir: '',
    targetVersion: '',
    loader: 'fabric',
    autoRestore: true,
};

const emptyScan = {
    mods: [],
    errors: [],
    backupCount: 0,
    backupMods: [],
    missingDependencies: [],
};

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
    if (!trimmed) return '';
    if (trimmed.length <= 20) return trimmed;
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
    return looksValid ? '' : 'Expected a Minecraft version like 26.3 or 1.21.4.';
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
                (action.action === 'updated' ||
                    action.action === 'downgraded' ||
                    action.action === 'restored' ||
                    action.action === 'installed_dep') &&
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
    downgraded: 'Adjusted',
    backed_up: 'Backed up',
    restored: 'Restored',
    up_to_date: 'Up to date',
    skipped: 'Skipped',
    installed_dep: 'Dependency added',
};

function getActionLabel(action) {
    return actionLabels[action] || action.replaceAll('_', ' ');
}

function isModConflict(mod) {
    return Boolean(mod.match && mod.error);
}

function isModCompatSwitch(mod) {
    return Boolean(mod.update?.isUpdate && mod.update?.reason);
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
    const tail = value.trim().length > 20 ? formatPathTail(value) : '';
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
        <div className="notice-card errors" role="alert">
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
    const [activeDrawer, setActiveDrawer] = useState('none');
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
    const drawerCloseRef = useRef(null);
    const lastTriggerRef = useRef(null);
    const saveFeedbackTimerRef = useRef(null);
    const copyTimerRef = useRef(null);

    const isBusy = busyAction !== null;
    const isSaving = busyAction === 'saving';
    const isScanning = busyAction === 'scanning';
    const isResolving = busyAction === 'resolving';
    const isUpdating = busyAction === 'updating';
    const isInstallingDeps = busyAction === 'installing_deps';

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

    const missingDeps = useMemo(
        () => (isResolvedCurrent ? scan.missingDependencies || [] : []),
        [isResolvedCurrent, scan.missingDependencies]
    );
    const downloadableDepsCount = useMemo(
        () => missingDeps.filter((dep) => !dep.error && dep.versionId).length,
        [missingDeps]
    );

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

    const hasConfigWarning =
        !config.modsDir.trim() ||
        !config.targetVersion.trim() ||
        isDirty ||
        backupFolderConflict ||
        Boolean(targetVersionWarning);

    const isMac = useMemo(() => {
        if (diagnostics?.goOS) {
            return diagnostics.goOS.toLowerCase() === 'darwin';
        }
        return typeof navigator !== 'undefined' && /mac/i.test(navigator.platform || '');
    }, [diagnostics?.goOS]);

    const saveShortcut = isMac ? '⌘S' : 'Ctrl+S';

    const preflightCounts = useMemo(() => {
        const counts = { updates: 0, compat: 0, upToDate: 0, backup: 0, conflicts: 0, unmatched: 0 };
        for (const mod of scan.mods) {
            if (isModConflict(mod)) {
                counts.conflicts += 1;
            } else if (isModCompatSwitch(mod)) {
                counts.compat += 1;
            } else if (mod.update?.isUpdate) {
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
            if (activeFilter === 'updates' && !(mod.update?.isUpdate && !mod.update?.reason)) return false;
            if (activeFilter === 'compat' && !isModCompatSwitch(mod)) return false;
            if (activeFilter === 'conflicts' && !isModConflict(mod)) return false;
            if (activeFilter === 'backup' && !(mod.match && !mod.update && !mod.error && config.targetVersion.trim() !== '')) return false;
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
        if (isScanStale) return 'scan';
        if (isUpdateReady) return 'update';
        if (hasScanned && scan.mods.length > 0) return 'resolve';
        return 'scan';
    }, [isScanStale, isUpdateReady, hasScanned, scan.mods.length]);

    const loaderLabel = useMemo(
        () => loaderOptions.find((o) => o.value === config.loader)?.label || config.loader,
        [config.loader]
    );

    useEffect(() => {
        if (confirmingUpdate && confirmRegionRef.current) {
            confirmRegionRef.current.focus();
        }
    }, [confirmingUpdate]);

    useEffect(() => {
        if (activeDrawer !== 'none' && drawerCloseRef.current) {
            drawerCloseRef.current.focus();
        }
    }, [activeDrawer]);

    const openDrawer = (name) => {
        lastTriggerRef.current = document.activeElement;
        setActiveDrawer(name);
    };

    const closeDrawer = () => {
        setActiveDrawer('none');
        const trigger = lastTriggerRef.current;
        if (trigger && typeof trigger.focus === 'function') {
            window.requestAnimationFrame(() => trigger.focus());
        }
    };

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
            if (!payload) return;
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
                } else if (activeDrawer !== 'none') {
                    closeDrawer();
                }
            } else if (
                event.key === '/' &&
                activeDrawer === 'none' &&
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

    const openOSConfigBrowser = async () => {
        openDrawer('settings');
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
            errors.targetVersion = 'Enter a target Minecraft version (e.g. 26.3 or 1.21.1).';
        }
        setFieldErrors(errors);
        if (errors.modsDir || errors.targetVersion) {
            setActiveDrawer('settings');
            if (errors.modsDir) {
                if (browsingModsFolder) setBrowsingModsFolder(false);
                setTimeout(() => modsDirRef.current?.focus(), 0);
            } else if (errors.targetVersion) {
                setTimeout(() => targetVersionRef.current?.focus(), 0);
            }
            return false;
        }
        return true;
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
            message: 'Checking Modrinth compatibility & dependencies...',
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

    const installMissingDependencies = async () => {
        if (isBusy) return;
        if (!validateFields({ requireModsDir: true, requireTargetVersion: true })) return;

        setBusyAction('installing_deps');
        setActionError(null);
        setConfirmingUpdate(false);
        clearLocalSaveFeedback();
        setStatus('Installing missing dependencies...');
        setProgress({ current: 0, total: downloadableDepsCount, message: 'Downloading required dependencies...' });
        const prevFileNames = new Set(scan.mods.map((mod) => mod.fileName));
        try {
            const activeCfg = isDirty ? await persistConfig(config) : config;
            const result = await InstallDependencies();
            setUpdateResult(result || emptyUpdateResult);
            try {
                const refreshed = await ResolveMods();
                const refreshedScan = refreshed || emptyScan;
                setScan(refreshedScan);
                setHasScanned(true);
                setScannedModsDir(normalizeDirPath(activeCfg.modsDir));
                setResolvedKey(resolveKeyForConfig(activeCfg));
                setResolvedTargetVersion(normalizeConfigValues(activeCfg).targetVersion);
                setPostUpdateActions(
                    mapActionsToMods(refreshedScan.mods || [], result?.actions || [], prevFileNames)
                );
            } catch (resolveErr) {
                console.error(resolveErr);
            }
            await refreshDiagnostics();
            setStatus('Dependencies installed.');
        } catch (err) {
            console.error(err);
            if (isCanceledError(err)) {
                setStatus('Dependency install canceled.');
            } else {
                const msg = formatError(err, 'Could not install dependencies.');
                setStatus('Dependency install failed.');
                setActionError({ message: `Dependency install failed: ${msg}`, retry: 'deps' });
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
        else if (target === 'deps') installMissingDependencies();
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
        <div className="app-shell">
            <header className="topbar">
                <div className="topbar-left">
                    <div className="brand-mark">
                        <span className="brand-icon" aria-hidden="true">
                            <svg viewBox="0 0 24 24">
                                <rect x="4" y="4" width="7" height="7" rx="1.5" />
                                <rect x="13" y="4" width="7" height="7" rx="1.5" />
                                <rect x="4" y="13" width="7" height="7" rx="1.5" />
                                <path d="M16.5 13v7" />
                                <path d="M13 16.5h7" />
                            </svg>
                        </span>
                        <h1>Mod Updater</h1>
                    </div>

                    <button
                        type="button"
                        className="config-pill"
                        onClick={() => openDrawer('settings')}
                        aria-expanded={activeDrawer === 'settings'}
                        title={config.modsDir || 'Configure mods folder & target version'}
                    >
                        {hasConfigWarning && <span className="config-pill-dot" aria-hidden="true" />}
                        <span className="config-pill-target">
                            {config.targetVersion.trim()
                                ? `MC ${config.targetVersion.trim()} · ${loaderLabel}`
                                : `Set version · ${loaderLabel}`}
                        </span>
                        <span className="config-pill-path">
                            {formatPathTail(config.modsDir) || 'Choose folder'}
                        </span>
                        <span>Settings</span>
                    </button>
                </div>

                <div className="topbar-actions">
                    <div className="workflow-group">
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
                                    ? 'Apply updates, add required dependencies, and backup incompatible mods'
                                    : 'Run Check Updates first'
                            }
                            disabled={isBusy || !isUpdateReady}
                        >
                            {isUpdating ? 'Updating...' : 'Update'}
                        </button>
                        {(isResolving || isUpdating || isInstallingDeps) && (
                            <button type="button" className="danger" onClick={cancelActiveOperation}>
                                Cancel
                            </button>
                        )}
                    </div>

                    <span className="divider-v" aria-hidden="true" />

                    <div className="utility-group">
                        <button
                            type="button"
                            className="ghost"
                            onClick={() => openDrawer('backups')}
                            aria-expanded={activeDrawer === 'backups'}
                        >
                            Backups ({backupCount})
                        </button>
                        <button
                            type="button"
                            className="ghost"
                            onClick={() => openDrawer('diagnostics')}
                            aria-expanded={activeDrawer === 'diagnostics'}
                        >
                            Diagnostics
                        </button>
                    </div>
                </div>
            </header>

            <div className="status-bar" role="status" aria-live="polite">
                <div className="status-live">
                    <span className="status-label">Status</span>
                    <span className="status-text">{status}</span>
                </div>
                <span className="status-shortcut-hint">
                    / search · {saveShortcut} save · Esc close
                </span>
            </div>

            <main className="workbench" aria-labelledby="mods-heading">
                <h2 id="mods-heading" className="sr-only">Mod compatibility workbench</h2>

                <div className="banner-stack">
                    {(isResolving || isUpdating || isInstallingDeps) && (
                        <div className="inline-progress" role="status" aria-live="polite">
                            <div className="progress-bar">
                                <div className="progress-fill" style={{ width: `${progressPercent}%` }} />
                            </div>
                            <div className="progress-meta">
                                <span>{progress.message || 'Working...'}</span>
                                <span>
                                    {progress.total ? `${progress.current}/${progress.total} (${progressPercent}%)` : '—'}
                                </span>
                            </div>
                        </div>
                    )}

                    {isScanStale ? (
                        <div className="notice-card warning" role="status">
                            <div className="notice-content">
                                <strong>Mods folder changed</strong>
                                <p className="notice-sub">Run Scan or Check Updates to refresh the list for the selected directory.</p>
                            </div>
                            <button type="button" className="ghost small-btn" onClick={runScan} disabled={isBusy}>
                                Scan now
                            </button>
                        </div>
                    ) : (
                        resolvedKey &&
                        !isResolvedCurrent && (
                            <div className="notice-card warning" role="status">
                                <div className="notice-content">
                                    <strong>Target settings changed</strong>
                                    <p className="notice-sub">Run Check Updates again so compatibility and dependency checks match {config.targetVersion.trim() || 'your target'} ({loaderLabel}).</p>
                                </div>
                                <button type="button" className="ghost small-btn" onClick={resolveMods} disabled={isBusy}>
                                    Check Updates
                                </button>
                            </div>
                        )
                    )}

                    {isResolvedCurrent && preflightCounts.conflicts > 0 && (
                        <div className="notice-card errors" role="alert">
                            <div className="action-error-row">
                                <div className="notice-content">
                                    <strong>{pluralize(preflightCounts.conflicts, 'mod conflict')} detected</strong>
                                    <p className="notice-sub">
                                        Resolve highlighted incompatible mods before launching Minecraft to prevent a startup crash.
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    className="ghost small-btn"
                                    onClick={() => setStatusFilter('conflicts')}
                                >
                                    Show conflicts
                                </button>
                            </div>
                        </div>
                    )}

                    {missingDeps.length > 0 && (
                        <div className="notice-card deps" role="region" aria-label="Missing required dependencies">
                            <div className="notice-content">
                                <strong>
                                    {pluralize(missingDeps.length, 'missing required dependency', 'missing required dependencies')}
                                </strong>
                                <p className="notice-sub">
                                    Required mods not found in your mods folder. Install now or let Update download them automatically.
                                </p>
                                <div className="dep-chips">
                                    {missingDeps.map((dep) => (
                                        <span key={dep.projectId} className="dep-chip">
                                            <span>
                                                {dep.projectName || dep.projectId}
                                                {dep.versionNumber ? ` (${dep.versionNumber})` : ''}
                                            </span>
                                            {dep.requiredBy?.length > 0 && (
                                                <span className="dep-chip-owner">for {dep.requiredBy.join(', ')}</span>
                                            )}
                                            {dep.error && <span className="list-sub error">· {dep.error}</span>}
                                        </span>
                                    ))}
                                </div>
                            </div>
                            {downloadableDepsCount > 0 && (
                                <button
                                    type="button"
                                    className="primary small-btn"
                                    disabled={isBusy}
                                    onClick={installMissingDependencies}
                                >
                                    {isInstallingDeps ? 'Installing...' : `Install Dependencies (${downloadableDepsCount})`}
                                </button>
                            )}
                        </div>
                    )}

                    {actionError && (
                        <div className="notice-card errors" role="alert">
                            <div className="action-error-row">
                                <span>{actionError.message}</span>
                                <div className="action-error-buttons">
                                    {actionError.retry && (
                                        <button type="button" className="ghost small-btn" onClick={retryFailedAction} disabled={isBusy}>
                                            {actionError.retryLabel || 'Try again'}
                                        </button>
                                    )}
                                    <button
                                        type="button"
                                        className="ghost small-btn"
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
                            <div>
                                <p className="preflight-title">
                                    Apply changes for Minecraft {config.targetVersion.trim()} ({loaderLabel})?
                                </p>
                                <p className="preflight-summary">
                                    {scan.mods.length === 0
                                        ? `Mods folder is empty. Update will check ${pluralize(backupCount, 'backed-up mod')} for restore.`
                                        : `${preflightCounts.updates} to update · ${preflightCounts.compat} compat fixes · ${preflightCounts.backup} → backup · ${downloadableDepsCount} dependencies added · ${preflightCounts.upToDate} up to date · ${preflightCounts.conflicts} conflicts`}
                                </p>
                            </div>
                            <div className="action-error-buttons">
                                <button type="button" className="primary small-btn" onClick={confirmUpdate} disabled={isBusy}>
                                    Confirm Update
                                </button>
                                <button
                                    type="button"
                                    className="ghost small-btn"
                                    onClick={() => setConfirmingUpdate(false)}
                                    disabled={isBusy}
                                >
                                    Cancel
                                </button>
                            </div>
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
                                    className="ghost small-btn"
                                    onClick={() => setUpdateResult(emptyUpdateResult)}
                                >
                                    Dismiss
                                </button>
                            </div>
                            <ul>
                                {updateResult.actions.map((action, index) => (
                                    <li key={`${action.fileName}-${index}`} className={`action-row ${action.action}`}>
                                        <span className="action-file">{action.fileName}</span>
                                        <span className="action-msg">
                                            <span className="action-badge">{getActionLabel(action.action)}</span>
                                            {action.toVersion ? `${action.toVersion} · ` : ''}
                                            {action.message}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                </div>

                <div className="workbench-toolbar">
                    <div className="toolbar-left">
                        {scan.mods.length > 0 && (
                            <input
                                ref={searchInputRef}
                                type="search"
                                className="list-search"
                                value={searchQuery}
                                onChange={(e) => setSearchQuery(e.target.value)}
                                placeholder="Filter mods... (/)"
                                aria-label="Filter mods by name"
                            />
                        )}
                        {scan.mods.length > 0 && (
                            <div className="filter-pills" role="group" aria-label="Filter mods by status">
                                {[
                                    ['all', `All (${scan.mods.length})`, true],
                                    ['updates', `Updates (${preflightCounts.updates})`, true],
                                    ['compat', `Compat Fixes (${preflightCounts.compat})`, preflightCounts.compat > 0 || statusFilter === 'compat'],
                                    ['conflicts', `Conflicts (${preflightCounts.conflicts})`, preflightCounts.conflicts > 0 || statusFilter === 'conflicts'],
                                    ['backup', `Backup (${preflightCounts.backup})`, true],
                                    ['uptodate', `Up to date (${preflightCounts.upToDate})`, true],
                                    ['unmatched', `Unmatched (${preflightCounts.unmatched})`, true],
                                ]
                                    .filter(([, , show]) => show)
                                    .map(([key, label]) => {
                                        const filterDisabled = key !== 'all' && !isResolvedCurrent;
                                        return (
                                            <button
                                                key={key}
                                                type="button"
                                                className={`filter-pill ${statusFilter === key ? 'active' : ''}`}
                                                aria-pressed={statusFilter === key}
                                                disabled={filterDisabled}
                                                title={filterDisabled ? 'Run Check Updates to filter by status' : undefined}
                                                onClick={() => setStatusFilter(key)}
                                            >
                                                {label}
                                            </button>
                                        );
                                    })}
                            </div>
                        )}
                    </div>
                    <div className="meta">
                        <span>{pluralize(scan.mods.length, 'mod')}</span>
                        <span>{pluralize(scan.errors.length, 'error')}</span>
                    </div>
                </div>

                <div className="manifest-list">
                    {scan.mods.length === 0 ? (
                        <div className="empty-state">
                            {!config.modsDir.trim() ? (
                                <>
                                    <p>
                                        Choose your Minecraft mods folder from your OS config directory to scan installed mods and check compatibility.
                                    </p>
                                    <div className="empty-actions">
                                        <button type="button" className="primary" onClick={openOSConfigBrowser}>
                                            Browse OS Config Folder
                                        </button>
                                        <button type="button" className="ghost" onClick={() => openDrawer('settings')}>
                                            Open Settings
                                        </button>
                                    </div>
                                </>
                            ) : backupCount > 0 ? (
                                <>
                                    <p>
                                        No active mods found in Mods folder. {pluralize(backupCount, 'mod')} currently staged in Backups.
                                    </p>
                                    <div className="empty-actions">
                                        <button type="button" className="ghost" onClick={() => openDrawer('backups')}>
                                            Inspect Backups ({backupCount})
                                        </button>
                                        <button type="button" className="primary" onClick={runScan} disabled={isBusy}>
                                            Scan Folder
                                        </button>
                                    </div>
                                </>
                            ) : (
                                <>
                                    <p>
                                        {hasScanned
                                            ? 'No .jar mods found in the configured Mods folder.'
                                            : 'Click Scan to inspect local .jar files, then Check Updates to verify Modrinth versions and inter-mod compatibility.'}
                                    </p>
                                    <div className="empty-actions">
                                        <button type="button" className="primary" onClick={runScan} disabled={isBusy}>
                                            Scan Mods
                                        </button>
                                        <button type="button" className="ghost" onClick={openOSConfigBrowser}>
                                            Change Folder
                                        </button>
                                    </div>
                                </>
                            )}
                        </div>
                    ) : filteredMods.length === 0 ? (
                        <div className="empty-state">
                            <p>No mods match the current search or status filter.</p>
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
                                    <div className="mod-identity">
                                        <div className="list-title">{mod.fileName}</div>
                                        {mod.match && (
                                            <div className="mod-match-sub">
                                                Modrinth {mod.match.versionNumber} · {mod.match.name}
                                            </div>
                                        )}
                                    </div>

                                    <div className="mod-status-col">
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
                                        {mod.update && isResolvedCurrent && (
                                            <div
                                                className={`list-sub ${
                                                    mod.update.isUpdate
                                                        ? mod.update.reason
                                                            ? 'compat'
                                                            : 'update'
                                                        : 'uptodate'
                                                }`}
                                            >
                                                {mod.update.isUpdate
                                                    ? mod.update.reason
                                                        ? `Switch → ${mod.update.versionNumber} (${mod.update.reason})`
                                                        : `Update available → ${mod.update.versionNumber}`
                                                    : `Up to date for ${resolvedTargetVersion || config.targetVersion.trim()}`}
                                            </div>
                                        )}
                                        {mod.update && !isResolvedCurrent && (
                                            <div className="list-sub stale">
                                                Checked for {resolvedTargetVersion || 'previous target'} — run Check Updates again
                                            </div>
                                        )}
                                        {isResolvedCurrent && mod.match && !mod.update && !mod.error && (
                                            <div className="list-sub backup">
                                                No compatible release for {resolvedTargetVersion || config.targetVersion.trim()} — moves to backup on Update
                                            </div>
                                        )}
                                        {!isResolvedCurrent && mod.match && !mod.update && !mod.error && (
                                            <div className="list-sub stale">
                                                Checked for {resolvedTargetVersion || 'previous target'} — compatibility may differ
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
                                                    <span className="list-sha">SHA1 {mod.sha1}</span>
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
            </main>

            {activeDrawer === 'settings' && (
                <div
                    className="drawer-backdrop"
                    onClick={(e) => {
                        if (e.target === e.currentTarget && !isBusy) closeDrawer();
                    }}
                >
                    <section
                        className="drawer-panel"
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby="settings-heading"
                    >
                        <div className="drawer-header">
                            <div className="drawer-title-group">
                                <h2 id="settings-heading">Settings</h2>
                                {isDirty && <span className="dirty-badge">Unsaved changes</span>}
                                {!isDirty && savedLocally && (
                                    <span className="save-badge" role="status">Saved</span>
                                )}
                            </div>
                            <button
                                ref={drawerCloseRef}
                                type="button"
                                className="ghost small-btn"
                                onClick={closeDrawer}
                                disabled={isBusy}
                            >
                                Close
                            </button>
                        </div>

                        <div className="drawer-body">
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
                                                <span className="folder-current-path">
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
                                        placeholder="e.g. 26.3"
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

                            <details className="help-disclosure">
                                <summary>How compatibility, dependencies &amp; backups work</summary>
                                <p className="help-copy">
                                    Check Updates matches mods by SHA-1, inspects inter-mod rules (preventing conflicts like incompatible Sodium/Iris pairings), and detects missing required dependencies. Incompatible mods move safely to Backup folder and restore when updates match.
                                </p>
                            </details>
                        </div>

                        <div className="drawer-footer">
                            {isDirty ? (
                                <button type="button" className="ghost" onClick={discardChanges} disabled={isBusy}>
                                    Discard
                                </button>
                            ) : (
                                <span className="status-shortcut-hint">Shortcut: {saveShortcut}</span>
                            )}
                            <button
                                type="button"
                                className={isDirty ? 'primary' : 'ghost'}
                                title={`Save settings (${saveShortcut})`}
                                onClick={saveConfig}
                                disabled={isBusy || !isDirty}
                            >
                                {isSaving ? 'Saving...' : 'Save'}
                            </button>
                        </div>
                    </section>
                </div>
            )}

            {activeDrawer === 'backups' && (
                <div
                    className="drawer-backdrop"
                    onClick={(e) => {
                        if (e.target === e.currentTarget) closeDrawer();
                    }}
                >
                    <section
                        className="drawer-panel"
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby="backups-heading"
                    >
                        <div className="drawer-header">
                            <h2 id="backups-heading">Backed-up mods ({backupCount})</h2>
                            <button
                                ref={drawerCloseRef}
                                type="button"
                                className="ghost small-btn"
                                onClick={closeDrawer}
                            >
                                Close
                            </button>
                        </div>
                        <div className="drawer-body">
                            <p className="notice-sub">
                                Incompatible mods moved out of your mods folder stay here and restore automatically during Update when Auto-restore is enabled and a compatible version exists.
                            </p>
                            {backupMods.length > 0 ? (
                                <ul className="backup-list">
                                    {backupMods.map((entry) => (
                                        <li key={entry.path || entry.fileName}>
                                            <span className="backup-file">{entry.fileName}</span>
                                            <span className="chip">{formatFileSize(entry.size)}</span>
                                        </li>
                                    ))}
                                </ul>
                            ) : (
                                <div className="empty-state">
                                    <p>No backed-up mod files in Backup folder.</p>
                                </div>
                            )}
                        </div>
                    </section>
                </div>
            )}

            {activeDrawer === 'diagnostics' && (
                <div
                    className="drawer-backdrop"
                    onClick={(e) => {
                        if (e.target === e.currentTarget) closeDrawer();
                    }}
                >
                    <section
                        className="drawer-panel"
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby="diagnostics-heading"
                    >
                        <div className="drawer-header">
                            <h2 id="diagnostics-heading">System Diagnostics</h2>
                            <button
                                ref={drawerCloseRef}
                                type="button"
                                className="ghost small-btn"
                                onClick={closeDrawer}
                            >
                                Close
                            </button>
                        </div>
                        <div className="drawer-body">
                            {diagnostics ? (
                                <div className="diagnostics-grid">
                                    <div className="diag-item">
                                        <span className="diag-label">Config file</span>
                                        <span className="diag-value mono">{diagnostics.configPath || '—'}</span>
                                    </div>
                                    <div className="diag-item">
                                        <span className="diag-label">OS config folder</span>
                                        <span className="diag-value mono">{diagnostics.configRootDir || '—'}</span>
                                    </div>
                                    <div className="diag-item">
                                        <span className="diag-label">Platform</span>
                                        <span className="diag-value mono">{diagnostics.goOS}/{diagnostics.goArch}</span>
                                    </div>
                                    <div className="diag-item">
                                        <span className="diag-label">Saved loader</span>
                                        <span className="diag-value">{diagnostics.loader || '—'}</span>
                                    </div>
                                    <div className="diag-item">
                                        <span className="diag-label">Saved target version</span>
                                        <span className="diag-value mono">{diagnostics.targetVersion || '—'}</span>
                                    </div>
                                    <div className="diag-item">
                                        <span className="diag-label">Auto-restore</span>
                                        <span className="diag-value">{diagnostics.autoRestore ? 'On' : 'Off'}</span>
                                    </div>
                                </div>
                            ) : (
                                <p className="notice-sub">No diagnostics loaded.</p>
                            )}
                        </div>
                        <div className="drawer-footer">
                            <span className="status-shortcut-hint">Reads config.json &amp; backup state</span>
                            <button type="button" className="ghost" onClick={refreshDiagnostics} disabled={isBusy}>
                                Refresh
                            </button>
                        </div>
                    </section>
                </div>
            )}
        </div>
    );
}

export default App;
