export namespace main {
	
	export class AppConfig {
	    modsDir: string;
	    backupDir: string;
	    targetVersion: string;
	    loader: string;
	    autoRestore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.modsDir = source["modsDir"];
	        this.backupDir = source["backupDir"];
	        this.targetVersion = source["targetVersion"];
	        this.loader = source["loader"];
	        this.autoRestore = source["autoRestore"];
	    }
	}
	export class ConfigValidation {
	    normalized: AppConfig;
	    backupMatchesMods: boolean;
	    backupOutsideMods: boolean;
	    backupNote: string;
	    backupNoteKind: string;
	    targetVersionWarning: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfigValidation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.normalized = this.convertValues(source["normalized"], AppConfig);
	        this.backupMatchesMods = source["backupMatchesMods"];
	        this.backupOutsideMods = source["backupOutsideMods"];
	        this.backupNote = source["backupNote"];
	        this.backupNoteKind = source["backupNoteKind"];
	        this.targetVersionWarning = source["targetVersionWarning"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Diagnostics {
	    configPath: string;
	    configRootDir: string;
	    goOS: string;
	    goArch: string;
	
	    static createFrom(source: any = {}) {
	        return new Diagnostics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configPath = source["configPath"];
	        this.configRootDir = source["configRootDir"];
	        this.goOS = source["goOS"];
	        this.goArch = source["goArch"];
	    }
	}
	export class DirectoryShortcut {
	    label: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new DirectoryShortcut(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.path = source["path"];
	    }
	}
	export class DirectoryListing {
	    currentPath: string;
	    parentPath: string;
	    folders: DirectoryShortcut[];
	    shortcuts: DirectoryShortcut[];
	    hasJarFiles: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DirectoryListing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentPath = source["currentPath"];
	        this.parentPath = source["parentPath"];
	        this.folders = this.convertValues(source["folders"], DirectoryShortcut);
	        this.shortcuts = this.convertValues(source["shortcuts"], DirectoryShortcut);
	        this.hasJarFiles = source["hasJarFiles"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class MissingDependency {
	    projectId: string;
	    projectName: string;
	    versionId: string;
	    versionNumber: string;
	    fileName: string;
	    requiredBy: string[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new MissingDependency(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.projectName = source["projectName"];
	        this.versionId = source["versionId"];
	        this.versionNumber = source["versionNumber"];
	        this.fileName = source["fileName"];
	        this.requiredBy = source["requiredBy"];
	        this.error = source["error"];
	    }
	}
	export class ModrinthUpdate {
	    versionId: string;
	    name: string;
	    versionNumber: string;
	    isUpdate: boolean;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new ModrinthUpdate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.versionId = source["versionId"];
	        this.name = source["name"];
	        this.versionNumber = source["versionNumber"];
	        this.isUpdate = source["isUpdate"];
	        this.reason = source["reason"];
	    }
	}
	export class ModrinthMatch {
	    projectId: string;
	    versionId: string;
	    name: string;
	    versionNumber: string;
	    gameVersions: string[];
	    loaders: string[];
	
	    static createFrom(source: any = {}) {
	        return new ModrinthMatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectId = source["projectId"];
	        this.versionId = source["versionId"];
	        this.name = source["name"];
	        this.versionNumber = source["versionNumber"];
	        this.gameVersions = source["gameVersions"];
	        this.loaders = source["loaders"];
	    }
	}
	export class ModEntry {
	    fileName: string;
	    path: string;
	    sha1: string;
	    size: number;
	    match?: ModrinthMatch;
	    update?: ModrinthUpdate;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ModEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.path = source["path"];
	        this.sha1 = source["sha1"];
	        this.size = source["size"];
	        this.match = this.convertValues(source["match"], ModrinthMatch);
	        this.update = this.convertValues(source["update"], ModrinthUpdate);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class ScanResult {
	    mods: ModEntry[];
	    errors: string[];
	    backupCount: number;
	    backupMods: ModEntry[];
	    missingDependencies: MissingDependency[];
	
	    static createFrom(source: any = {}) {
	        return new ScanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mods = this.convertValues(source["mods"], ModEntry);
	        this.errors = source["errors"];
	        this.backupCount = source["backupCount"];
	        this.backupMods = this.convertValues(source["backupMods"], ModEntry);
	        this.missingDependencies = this.convertValues(source["missingDependencies"], MissingDependency);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UpdateAction {
	    fileName: string;
	    action: string;
	    fromVersion?: string;
	    toVersion?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateAction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.action = source["action"];
	        this.fromVersion = source["fromVersion"];
	        this.toVersion = source["toVersion"];
	        this.message = source["message"];
	    }
	}
	export class UpdateResult {
	    actions: UpdateAction[];
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new UpdateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actions = this.convertValues(source["actions"], UpdateAction);
	        this.errors = source["errors"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

