export namespace app {
	
	export class AIInterpretResult {
	    text: string;
	    description_zh: string;
	    problem_solved_zh: string;
	
	    static createFrom(source: any = {}) {
	        return new AIInterpretResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.description_zh = source["description_zh"];
	        this.problem_solved_zh = source["problem_solved_zh"];
	    }
	}
	export class AISettings {
	    enabled: boolean;
	    protocol: string;
	    baseURL: string;
	    apiKey: string;
	    model: string;
	    timeoutSec: number;
	
	    static createFrom(source: any = {}) {
	        return new AISettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.protocol = source["protocol"];
	        this.baseURL = source["baseURL"];
	        this.apiKey = source["apiKey"];
	        this.model = source["model"];
	        this.timeoutSec = source["timeoutSec"];
	    }
	}
	export class AppSettings {
	    ai: AISettings;
	    autoRefreshMinutes: number;
	    snapshotPath: string;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ai = this.convertValues(source["ai"], AISettings);
	        this.autoRefreshMinutes = source["autoRefreshMinutes"];
	        this.snapshotPath = source["snapshotPath"];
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
	export class UIPreferences {
	    sidebarWidth: number;
	    sidebarCollapsed: boolean;
	    homeViewKey: string;
	
	    static createFrom(source: any = {}) {
	        return new UIPreferences(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sidebarWidth = source["sidebarWidth"];
	        this.sidebarCollapsed = source["sidebarCollapsed"];
	        this.homeViewKey = source["homeViewKey"];
	    }
	}
	export class RuntimeInfo {
	    appName: string;
	    appTitle: string;
	    version: string;
	    commit: string;
	    go: string;
	    platform: string;
	    debug: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RuntimeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appName = source["appName"];
	        this.appTitle = source["appTitle"];
	        this.version = source["version"];
	        this.commit = source["commit"];
	        this.go = source["go"];
	        this.platform = source["platform"];
	        this.debug = source["debug"];
	    }
	}
	export class Bootstrap {
	    runtime: RuntimeInfo;
	    preferences: UIPreferences;
	    menu: navigation.Node[];
	
	    static createFrom(source: any = {}) {
	        return new Bootstrap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runtime = this.convertValues(source["runtime"], RuntimeInfo);
	        this.preferences = this.convertValues(source["preferences"], UIPreferences);
	        this.menu = this.convertValues(source["menu"], navigation.Node);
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
	export class FillInterpretResult {
	    total: number;
	    succeeded: number;
	    failed: number;
	    skipped: number;
	    errors: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new FillInterpretResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.succeeded = source["succeeded"];
	        this.failed = source["failed"];
	        this.skipped = source["skipped"];
	        this.errors = source["errors"];
	    }
	}
	

}

export namespace gpu {
	
	export class Capabilities {
	    temperature: boolean;
	    power: boolean;
	    fan: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Capabilities(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.temperature = source["temperature"];
	        this.power = source["power"];
	        this.fan = source["fan"];
	    }
	}
	export class Device {
	    name: string;
	    vendor: string;
	    dedicatedTotalBytes: number;
	    sharedTotalBytes: number;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new Device(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.vendor = source["vendor"];
	        this.dedicatedTotalBytes = source["dedicatedTotalBytes"];
	        this.sharedTotalBytes = source["sharedTotalBytes"];
	        this.source = source["source"];
	    }
	}
	export class KillResult {
	    pid: number;
	    killed: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new KillResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.killed = source["killed"];
	        this.message = source["message"];
	    }
	}
	export class Point {
	    time: number;
	    gpuPercent: number;
	    dedicatedUsedBytes: number;
	    sharedUsedBytes: number;
	    powerW: number;
	    powerLimitW: number;
	    tempC: number;
	    fanPercent: number;
	
	    static createFrom(source: any = {}) {
	        return new Point(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.gpuPercent = source["gpuPercent"];
	        this.dedicatedUsedBytes = source["dedicatedUsedBytes"];
	        this.sharedUsedBytes = source["sharedUsedBytes"];
	        this.powerW = source["powerW"];
	        this.powerLimitW = source["powerLimitW"];
	        this.tempC = source["tempC"];
	        this.fanPercent = source["fanPercent"];
	    }
	}
	export class ProcessUsage {
	    pid: number;
	    name: string;
	    gpuPercent: number;
	    dedicatedUsedBytes: number;
	    sharedUsedBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new ProcessUsage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.name = source["name"];
	        this.gpuPercent = source["gpuPercent"];
	        this.dedicatedUsedBytes = source["dedicatedUsedBytes"];
	        this.sharedUsedBytes = source["sharedUsedBytes"];
	    }
	}
	export class Snapshot {
	    device: Device;
	    current: Point;
	    history: Point[];
	    processes: ProcessUsage[];
	    capabilities: Capabilities;
	    windowSec: number;
	    sampledAt: string;
	    elapsedMs: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.device = this.convertValues(source["device"], Device);
	        this.current = this.convertValues(source["current"], Point);
	        this.history = this.convertValues(source["history"], Point);
	        this.processes = this.convertValues(source["processes"], ProcessUsage);
	        this.capabilities = this.convertValues(source["capabilities"], Capabilities);
	        this.windowSec = source["windowSec"];
	        this.sampledAt = source["sampledAt"];
	        this.elapsedMs = source["elapsedMs"];
	        this.message = source["message"];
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

export namespace navigation {
	
	export class Node {
	    id: string;
	    label: string;
	    icon?: string;
	    kind: string;
	    viewKey?: string;
	    badge?: string;
	    disabled?: boolean;
	    description?: string;
	    children?: Node[];
	
	    static createFrom(source: any = {}) {
	        return new Node(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.icon = source["icon"];
	        this.kind = source["kind"];
	        this.viewKey = source["viewKey"];
	        this.badge = source["badge"];
	        this.disabled = source["disabled"];
	        this.description = source["description"];
	        this.children = this.convertValues(source["children"], Node);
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
	export class PageDescriptor {
	    id: string;
	    label: string;
	    icon?: string;
	    viewKey: string;
	    groupLabel?: string;
	    description?: string;
	
	    static createFrom(source: any = {}) {
	        return new PageDescriptor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.icon = source["icon"];
	        this.viewKey = source["viewKey"];
	        this.groupLabel = source["groupLabel"];
	        this.description = source["description"];
	    }
	}

}

export namespace ports {
	
	export class Entry {
	    protocol: string;
	    family: string;
	    address: string;
	    port: number;
	    local: string;
	    scope: string;
	    scopeLabel: string;
	    pid: number;
	    process: string;
	    path: string;
	    restricted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.protocol = source["protocol"];
	        this.family = source["family"];
	        this.address = source["address"];
	        this.port = source["port"];
	        this.local = source["local"];
	        this.scope = source["scope"];
	        this.scopeLabel = source["scopeLabel"];
	        this.pid = source["pid"];
	        this.process = source["process"];
	        this.path = source["path"];
	        this.restricted = source["restricted"];
	    }
	}
	export class Summary {
	    total: number;
	    tcp: number;
	    udp: number;
	    exposed: number;
	    loopbackOnly: number;
	    restricted: number;
	    scannedAt: string;
	    elapsedMs: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.tcp = source["tcp"];
	        this.udp = source["udp"];
	        this.exposed = source["exposed"];
	        this.loopbackOnly = source["loopbackOnly"];
	        this.restricted = source["restricted"];
	        this.scannedAt = source["scannedAt"];
	        this.elapsedMs = source["elapsedMs"];
	        this.message = source["message"];
	    }
	}
	export class Snapshot {
	    entries: Entry[];
	    summary: Summary;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entries = this.convertValues(source["entries"], Entry);
	        this.summary = this.convertValues(source["summary"], Summary);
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

export namespace trendshift {
	
	export class BoardBrief {
	    source: string;
	    label: string;
	    url: string;
	    count: number;
	    latest_date: string;
	    snapshot_days: number;
	    has_history: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BoardBrief(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.label = source["label"];
	        this.url = source["url"];
	        this.count = source["count"];
	        this.latest_date = source["latest_date"];
	        this.snapshot_days = source["snapshot_days"];
	        this.has_history = source["has_history"];
	    }
	}
	export class CalendarDay {
	    date: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new CalendarDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.count = source["count"];
	    }
	}
	export class Item {
	    rank: number;
	    repo: string;
	    repo_url: string;
	    stars: number;
	    forks: number;
	    stars_gained: number;
	    score: number;
	    language: string;
	    description: string;
	    description_zh: string;
	    problem_solved_zh: string;
	    tags: string[];
	    period_label: string;
	    repo_created_at: string;
	    mention_platforms: string[];
	    like_count: number;
	    bookmark_count: number;
	    best_ranking: number;
	    featured_count: number;
	    contributors: number;
	    license_name: string;
	    is_new: boolean;
	    times_listed: number;
	    first_seen_date: string;
	    last_seen_date: string;
	    prev_rank: number;
	    rank_change: number;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rank = source["rank"];
	        this.repo = source["repo"];
	        this.repo_url = source["repo_url"];
	        this.stars = source["stars"];
	        this.forks = source["forks"];
	        this.stars_gained = source["stars_gained"];
	        this.score = source["score"];
	        this.language = source["language"];
	        this.description = source["description"];
	        this.description_zh = source["description_zh"];
	        this.problem_solved_zh = source["problem_solved_zh"];
	        this.tags = source["tags"];
	        this.period_label = source["period_label"];
	        this.repo_created_at = source["repo_created_at"];
	        this.mention_platforms = source["mention_platforms"];
	        this.like_count = source["like_count"];
	        this.bookmark_count = source["bookmark_count"];
	        this.best_ranking = source["best_ranking"];
	        this.featured_count = source["featured_count"];
	        this.contributors = source["contributors"];
	        this.license_name = source["license_name"];
	        this.is_new = source["is_new"];
	        this.times_listed = source["times_listed"];
	        this.first_seen_date = source["first_seen_date"];
	        this.last_seen_date = source["last_seen_date"];
	        this.prev_rank = source["prev_rank"];
	        this.rank_change = source["rank_change"];
	    }
	}
	export class ListResult {
	    source: string;
	    label: string;
	    latest_date: string;
	    date: string;
	    is_historical: boolean;
	    snapshot_days: number;
	    has_history: boolean;
	    new_count: number;
	    total: number;
	    items: Item[];
	
	    static createFrom(source: any = {}) {
	        return new ListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.label = source["label"];
	        this.latest_date = source["latest_date"];
	        this.date = source["date"];
	        this.is_historical = source["is_historical"];
	        this.snapshot_days = source["snapshot_days"];
	        this.has_history = source["has_history"];
	        this.new_count = source["new_count"];
	        this.total = source["total"];
	        this.items = this.convertValues(source["items"], Item);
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
	export class Meta {
	    snapshot_path: string;
	    generated_at: string;
	    latest_date: string;
	    oldest_date: string;
	    snapshot_days: number;
	    stale_days: number;
	    is_stale: boolean;
	    has_history: boolean;
	    total_repos: number;
	    total_rows: number;
	    profiled_zh: number;
	    load_error: string;
	    refresh_at: string;
	    boards: BoardBrief[];
	
	    static createFrom(source: any = {}) {
	        return new Meta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.snapshot_path = source["snapshot_path"];
	        this.generated_at = source["generated_at"];
	        this.latest_date = source["latest_date"];
	        this.oldest_date = source["oldest_date"];
	        this.snapshot_days = source["snapshot_days"];
	        this.stale_days = source["stale_days"];
	        this.is_stale = source["is_stale"];
	        this.has_history = source["has_history"];
	        this.total_repos = source["total_repos"];
	        this.total_rows = source["total_rows"];
	        this.profiled_zh = source["profiled_zh"];
	        this.load_error = source["load_error"];
	        this.refresh_at = source["refresh_at"];
	        this.boards = this.convertValues(source["boards"], BoardBrief);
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
	export class RepoRecord {
	    source: string;
	    label: string;
	    rank: number;
	    stars: number;
	    stars_gained: number;
	    is_new: boolean;
	    times_listed: number;
	    last_seen_date: string;
	    prev_rank: number;
	    rank_change: number;
	
	    static createFrom(source: any = {}) {
	        return new RepoRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.label = source["label"];
	        this.rank = source["rank"];
	        this.stars = source["stars"];
	        this.stars_gained = source["stars_gained"];
	        this.is_new = source["is_new"];
	        this.times_listed = source["times_listed"];
	        this.last_seen_date = source["last_seen_date"];
	        this.prev_rank = source["prev_rank"];
	        this.rank_change = source["rank_change"];
	    }
	}
	export class RepoDetail {
	    repo: string;
	    repo_url: string;
	    description_zh: string;
	    problem_solved_zh: string;
	    description: string;
	    language: string;
	    tags: string[];
	    records: RepoRecord[];
	
	    static createFrom(source: any = {}) {
	        return new RepoDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repo = source["repo"];
	        this.repo_url = source["repo_url"];
	        this.description_zh = source["description_zh"];
	        this.problem_solved_zh = source["problem_solved_zh"];
	        this.description = source["description"];
	        this.language = source["language"];
	        this.tags = source["tags"];
	        this.records = this.convertValues(source["records"], RepoRecord);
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
	
	export class UpdateResult {
	    success: boolean;
	    output: string;
	    error: string;
	    meta: Meta;
	
	    static createFrom(source: any = {}) {
	        return new UpdateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.output = source["output"];
	        this.error = source["error"];
	        this.meta = this.convertValues(source["meta"], Meta);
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

