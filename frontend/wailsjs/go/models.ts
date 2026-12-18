export namespace ainews {
	
	export class AIHOTLink {
	    aihot: string;
	
	    static createFrom(source: any = {}) {
	        return new AIHOTLink(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aihot = source["aihot"];
	    }
	}
	export class Attribution {
	    name: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new Attribution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	    }
	}
	export class CacheMeta {
	    fromCache: boolean;
	    stale: boolean;
	    fetchedAt: string;
	    expiresAt: string;
	    warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new CacheMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fromCache = source["fromCache"];
	        this.stale = source["stale"];
	        this.fetchedAt = source["fetchedAt"];
	        this.expiresAt = source["expiresAt"];
	        this.warning = source["warning"];
	    }
	}
	export class Notice {
	    type: string;
	    audience: string;
	    message: string;
	    url: string;
	    hint?: string;
	    latest?: string;
	    sunset?: string;
	
	    static createFrom(source: any = {}) {
	        return new Notice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.audience = source["audience"];
	        this.message = source["message"];
	        this.url = source["url"];
	        this.hint = source["hint"];
	        this.latest = source["latest"];
	        this.sunset = source["sunset"];
	    }
	}
	export class DailyEntry {
	    date: string;
	    generatedAt: string;
	    leadTitle: string;
	    leadParagraph: string;
	    links: AIHOTLink;
	    attribution?: Attribution;
	
	    static createFrom(source: any = {}) {
	        return new DailyEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.generatedAt = source["generatedAt"];
	        this.leadTitle = source["leadTitle"];
	        this.leadParagraph = source["leadParagraph"];
	        this.links = this.convertValues(source["links"], AIHOTLink);
	        this.attribution = this.convertValues(source["attribution"], Attribution);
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
	export class DailiesResult {
	    schemaVersion: number;
	    count: number;
	    items: DailyEntry[];
	    notice?: Notice;
	    cache: CacheMeta;
	
	    static createFrom(source: any = {}) {
	        return new DailiesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.count = source["count"];
	        this.items = this.convertValues(source["items"], DailyEntry);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.cache = this.convertValues(source["cache"], CacheMeta);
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
	export class DailyContentLinks {
	    aihot: string;
	    original: string;
	
	    static createFrom(source: any = {}) {
	        return new DailyContentLinks(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aihot = source["aihot"];
	        this.original = source["original"];
	    }
	}
	
	export class SourceRef {
	    id?: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class DailyFlash {
	    id: string;
	    title: string;
	    source: SourceRef;
	    links: DailyContentLinks;
	    publishedAt: string;
	    attribution?: Attribution;
	
	    static createFrom(source: any = {}) {
	        return new DailyFlash(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.source = this.convertValues(source["source"], SourceRef);
	        this.links = this.convertValues(source["links"], DailyContentLinks);
	        this.publishedAt = source["publishedAt"];
	        this.attribution = this.convertValues(source["attribution"], Attribution);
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
	export class DailyLead {
	    title: string;
	    leadParagraph: string;
	
	    static createFrom(source: any = {}) {
	        return new DailyLead(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.leadParagraph = source["leadParagraph"];
	    }
	}
	export class DailySectionItem {
	    id: string;
	    title: string;
	    summary: string;
	    source: SourceRef;
	    links: DailyContentLinks;
	    attribution?: Attribution;
	
	    static createFrom(source: any = {}) {
	        return new DailySectionItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.source = this.convertValues(source["source"], SourceRef);
	        this.links = this.convertValues(source["links"], DailyContentLinks);
	        this.attribution = this.convertValues(source["attribution"], Attribution);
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
	export class DailySection {
	    label: string;
	    items: DailySectionItem[];
	
	    static createFrom(source: any = {}) {
	        return new DailySection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.items = this.convertValues(source["items"], DailySectionItem);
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
	export class DailyReport {
	    date: string;
	    generatedAt: string;
	    windowStart: string;
	    windowEnd: string;
	    links: AIHOTLink;
	    attribution?: Attribution;
	    lead?: DailyLead;
	    sections: DailySection[];
	    flashes: DailyFlash[];
	    highlights: DailySectionItem[];
	
	    static createFrom(source: any = {}) {
	        return new DailyReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.generatedAt = source["generatedAt"];
	        this.windowStart = source["windowStart"];
	        this.windowEnd = source["windowEnd"];
	        this.links = this.convertValues(source["links"], AIHOTLink);
	        this.attribution = this.convertValues(source["attribution"], Attribution);
	        this.lead = this.convertValues(source["lead"], DailyLead);
	        this.sections = this.convertValues(source["sections"], DailySection);
	        this.flashes = this.convertValues(source["flashes"], DailyFlash);
	        this.highlights = this.convertValues(source["highlights"], DailySectionItem);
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
	export class DailyResult {
	    schemaVersion: number;
	    report: DailyReport;
	    notice?: Notice;
	    cache: CacheMeta;
	
	    static createFrom(source: any = {}) {
	        return new DailyResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.report = this.convertValues(source["report"], DailyReport);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.cache = this.convertValues(source["cache"], CacheMeta);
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
	
	
	export class HotTopicLinks {
	    aihot: string;
	    original: string;
	    story?: string;
	
	    static createFrom(source: any = {}) {
	        return new HotTopicLinks(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aihot = source["aihot"];
	        this.original = source["original"];
	        this.story = source["story"];
	    }
	}
	export class HotTopic {
	    rank: number;
	    id: string;
	    storyPublicId: string;
	    title: string;
	    source: SourceRef;
	    links: HotTopicLinks;
	    sourceCount: number;
	    signalCount: number;
	    participantCount: number;
	    sourceNames: string[];
	    latestAt: string;
	
	    static createFrom(source: any = {}) {
	        return new HotTopic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rank = source["rank"];
	        this.id = source["id"];
	        this.storyPublicId = source["storyPublicId"];
	        this.title = source["title"];
	        this.source = this.convertValues(source["source"], SourceRef);
	        this.links = this.convertValues(source["links"], HotTopicLinks);
	        this.sourceCount = source["sourceCount"];
	        this.signalCount = source["signalCount"];
	        this.participantCount = source["participantCount"];
	        this.sourceNames = source["sourceNames"];
	        this.latestAt = source["latestAt"];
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
	
	export class HotTopicsResult {
	    schemaVersion: number;
	    count: number;
	    items: HotTopic[];
	    notice?: Notice;
	    cache: CacheMeta;
	
	    static createFrom(source: any = {}) {
	        return new HotTopicsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.count = source["count"];
	        this.items = this.convertValues(source["items"], HotTopic);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.cache = this.convertValues(source["cache"], CacheMeta);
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
	export class ItemLinks {
	    aihot: string;
	    original: string;
	
	    static createFrom(source: any = {}) {
	        return new ItemLinks(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aihot = source["aihot"];
	        this.original = source["original"];
	    }
	}
	export class Item {
	    id: string;
	    title: string;
	    originalTitle: string;
	    summary: string;
	    source: SourceRef;
	    links: ItemLinks;
	    publishedAt: string;
	    discoveredAt: string;
	    category: string;
	    score?: number;
	    selected: boolean;
	    reason: string;
	    attribution?: Attribution;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.originalTitle = source["originalTitle"];
	        this.summary = source["summary"];
	        this.source = this.convertValues(source["source"], SourceRef);
	        this.links = this.convertValues(source["links"], ItemLinks);
	        this.publishedAt = source["publishedAt"];
	        this.discoveredAt = source["discoveredAt"];
	        this.category = source["category"];
	        this.score = source["score"];
	        this.selected = source["selected"];
	        this.reason = source["reason"];
	        this.attribution = this.convertValues(source["attribution"], Attribution);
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
	
	export class ItemsQuery {
	    mode: string;
	    category: string;
	    window: string;
	    q: string;
	    by: string;
	    ordering: string;
	
	    static createFrom(source: any = {}) {
	        return new ItemsQuery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.category = source["category"];
	        this.window = source["window"];
	        this.q = source["q"];
	        this.by = source["by"];
	        this.ordering = source["ordering"];
	    }
	}
	export class Page {
	    count: number;
	    hasMore: boolean;
	    nextCursor: string;
	
	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.hasMore = source["hasMore"];
	        this.nextCursor = source["nextCursor"];
	    }
	}
	export class ItemsResult {
	    schemaVersion: number;
	    query: ItemsQuery;
	    items: Item[];
	    page: Page;
	    notice?: Notice;
	    cache: CacheMeta;
	
	    static createFrom(source: any = {}) {
	        return new ItemsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.query = this.convertValues(source["query"], ItemsQuery);
	        this.items = this.convertValues(source["items"], Item);
	        this.page = this.convertValues(source["page"], Page);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.cache = this.convertValues(source["cache"], CacheMeta);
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
	export class ListItemsOptions {
	    mode: string;
	    category: string;
	    window: string;
	    by: string;
	    query: string;
	    limit: number;
	    cursor: string;
	    lang: string;
	    forceRefresh: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ListItemsOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.category = source["category"];
	        this.window = source["window"];
	        this.by = source["by"];
	        this.query = source["query"];
	        this.limit = source["limit"];
	        this.cursor = source["cursor"];
	        this.lang = source["lang"];
	        this.forceRefresh = source["forceRefresh"];
	    }
	}
	
	
	export class PeriodEntry {
	    id: string;
	    week?: string;
	    month?: string;
	    periodStart: string;
	    periodEnd: string;
	    generatedAt: string;
	    headline: string;
	    links: AIHOTLink;
	    attribution?: Attribution;
	
	    static createFrom(source: any = {}) {
	        return new PeriodEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.week = source["week"];
	        this.month = source["month"];
	        this.periodStart = source["periodStart"];
	        this.periodEnd = source["periodEnd"];
	        this.generatedAt = source["generatedAt"];
	        this.headline = source["headline"];
	        this.links = this.convertValues(source["links"], AIHOTLink);
	        this.attribution = this.convertValues(source["attribution"], Attribution);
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
	export class PeriodListResult {
	    kind: string;
	    schemaVersion: number;
	    count: number;
	    items: PeriodEntry[];
	    notice?: Notice;
	    cache: CacheMeta;
	
	    static createFrom(source: any = {}) {
	        return new PeriodListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.schemaVersion = source["schemaVersion"];
	        this.count = source["count"];
	        this.items = this.convertValues(source["items"], PeriodEntry);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.cache = this.convertValues(source["cache"], CacheMeta);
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
	export class PeriodReportItem {
	    id: string;
	    title: string;
	    summary: string;
	    source: SourceRef;
	    links: DailyContentLinks;
	    publishedAt: string;
	    attribution?: Attribution;
	
	    static createFrom(source: any = {}) {
	        return new PeriodReportItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.source = this.convertValues(source["source"], SourceRef);
	        this.links = this.convertValues(source["links"], DailyContentLinks);
	        this.publishedAt = source["publishedAt"];
	        this.attribution = this.convertValues(source["attribution"], Attribution);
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
	export class PeriodSection {
	    label: string;
	    summary: string;
	    items: PeriodReportItem[];
	
	    static createFrom(source: any = {}) {
	        return new PeriodSection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.summary = source["summary"];
	        this.items = this.convertValues(source["items"], PeriodReportItem);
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
	export class PeriodReport {
	    id: string;
	    week?: string;
	    month?: string;
	    periodStart: string;
	    periodEnd: string;
	    generatedAt: string;
	    windowStart: string;
	    windowEnd: string;
	    links: AIHOTLink;
	    attribution?: Attribution;
	    headline: string;
	    overview: string;
	    sections: PeriodSection[];
	
	    static createFrom(source: any = {}) {
	        return new PeriodReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.week = source["week"];
	        this.month = source["month"];
	        this.periodStart = source["periodStart"];
	        this.periodEnd = source["periodEnd"];
	        this.generatedAt = source["generatedAt"];
	        this.windowStart = source["windowStart"];
	        this.windowEnd = source["windowEnd"];
	        this.links = this.convertValues(source["links"], AIHOTLink);
	        this.attribution = this.convertValues(source["attribution"], Attribution);
	        this.headline = source["headline"];
	        this.overview = source["overview"];
	        this.sections = this.convertValues(source["sections"], PeriodSection);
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
	
	export class PeriodReportResult {
	    kind: string;
	    schemaVersion: number;
	    report: PeriodReport;
	    notice?: Notice;
	    cache: CacheMeta;
	
	    static createFrom(source: any = {}) {
	        return new PeriodReportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.schemaVersion = source["schemaVersion"];
	        this.report = this.convertValues(source["report"], PeriodReport);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.cache = this.convertValues(source["cache"], CacheMeta);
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
	
	export class ResetContextPost {
	    id: string;
	    author: string;
	    relation: string;
	    text: string;
	    originalText: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetContextPost(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.author = source["author"];
	        this.relation = source["relation"];
	        this.text = source["text"];
	        this.originalText = source["originalText"];
	        this.url = source["url"];
	    }
	}
	export class ResetActivity {
	    id: string;
	    author: string;
	    publishedAt: string;
	    eventIds: string[];
	    kind: string;
	    text: string;
	    originalText: string;
	    context: ResetContextPost[];
	    statusChanged: boolean;
	    action: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetActivity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.author = source["author"];
	        this.publishedAt = source["publishedAt"];
	        this.eventIds = source["eventIds"];
	        this.kind = source["kind"];
	        this.text = source["text"];
	        this.originalText = source["originalText"];
	        this.context = this.convertValues(source["context"], ResetContextPost);
	        this.statusChanged = source["statusChanged"];
	        this.action = source["action"];
	        this.url = source["url"];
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
	
	export class ResetEstimate {
	    from: string;
	    through: string;
	    basis: string;
	    label: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetEstimate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.through = source["through"];
	        this.basis = source["basis"];
	        this.label = source["label"];
	        this.reason = source["reason"];
	    }
	}
	export class ResetPost {
	    id: string;
	    author: string;
	    publishedAt: string;
	    stage: string;
	    text: string;
	    originalText: string;
	    fullText: string;
	    fullOriginalText: string;
	    context: ResetContextPost[];
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetPost(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.author = source["author"];
	        this.publishedAt = source["publishedAt"];
	        this.stage = source["stage"];
	        this.text = source["text"];
	        this.originalText = source["originalText"];
	        this.fullText = source["fullText"];
	        this.fullOriginalText = source["fullOriginalText"];
	        this.context = this.convertValues(source["context"], ResetContextPost);
	        this.url = source["url"];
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
	export class ResetSchedule {
	    precision: string;
	    from: string;
	    through: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetSchedule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.precision = source["precision"];
	        this.from = source["from"];
	        this.through = source["through"];
	        this.label = source["label"];
	    }
	}
	export class ResetPresentation {
	    reportedAt: string;
	    status: string;
	    scopeKnown: boolean;
	    scopeLabel: string;
	    kindExplicit: boolean;
	    timeInferred: boolean;
	    audienceZh: string;
	    productsZh: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetPresentation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reportedAt = source["reportedAt"];
	        this.status = source["status"];
	        this.scopeKnown = source["scopeKnown"];
	        this.scopeLabel = source["scopeLabel"];
	        this.kindExplicit = source["kindExplicit"];
	        this.timeInferred = source["timeInferred"];
	        this.audienceZh = source["audienceZh"];
	        this.productsZh = source["productsZh"];
	    }
	}
	export class ResetEvent {
	    id: string;
	    type: string;
	    label: string;
	    displayLabel: string;
	    presentation?: ResetPresentation;
	    estimate?: ResetEstimate;
	    status: string;
	    title: string;
	    scope: string;
	    createdAt: string;
	    updatedAt: string;
	    confirmedAt: string;
	    occurredOn: string;
	    confirmationBasis: string;
	    schedule?: ResetSchedule;
	    posts: ResetPost[];
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.label = source["label"];
	        this.displayLabel = source["displayLabel"];
	        this.presentation = this.convertValues(source["presentation"], ResetPresentation);
	        this.estimate = this.convertValues(source["estimate"], ResetEstimate);
	        this.status = source["status"];
	        this.title = source["title"];
	        this.scope = source["scope"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.confirmedAt = source["confirmedAt"];
	        this.occurredOn = source["occurredOn"];
	        this.confirmationBasis = source["confirmationBasis"];
	        this.schedule = this.convertValues(source["schedule"], ResetSchedule);
	        this.posts = this.convertValues(source["posts"], ResetPost);
	        this.url = source["url"];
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
	export class ResetMonitor {
	    status: string;
	    lastAttemptAt: string;
	    lastCollectedAt: string;
	    lastVerifiedAt: string;
	    heldWindowCount: number;
	    pendingCount: number;
	    reviewCount: number;
	
	    static createFrom(source: any = {}) {
	        return new ResetMonitor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.lastAttemptAt = source["lastAttemptAt"];
	        this.lastCollectedAt = source["lastCollectedAt"];
	        this.lastVerifiedAt = source["lastVerifiedAt"];
	        this.heldWindowCount = source["heldWindowCount"];
	        this.pendingCount = source["pendingCount"];
	        this.reviewCount = source["reviewCount"];
	    }
	}
	export class ResetOutage {
	    id: string;
	    author: string;
	    publishedAt: string;
	    text: string;
	    originalText: string;
	    recoveredAt: string;
	    resetEventId: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ResetOutage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.author = source["author"];
	        this.publishedAt = source["publishedAt"];
	        this.text = source["text"];
	        this.originalText = source["originalText"];
	        this.recoveredAt = source["recoveredAt"];
	        this.resetEventId = source["resetEventId"];
	        this.url = source["url"];
	    }
	}
	
	
	
	export class ResetsResult {
	    provider: string;
	    recentOnly: boolean;
	    schemaVersion: number;
	    timezone: string;
	    today: string;
	    checkedAt: string;
	    historyFrom: string;
	    count: number;
	    events: ResetEvent[];
	    activities: ResetActivity[];
	    outage?: ResetOutage;
	    monitor?: ResetMonitor;
	    notice?: Notice;
	    cache: CacheMeta;
	
	    static createFrom(source: any = {}) {
	        return new ResetsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.recentOnly = source["recentOnly"];
	        this.schemaVersion = source["schemaVersion"];
	        this.timezone = source["timezone"];
	        this.today = source["today"];
	        this.checkedAt = source["checkedAt"];
	        this.historyFrom = source["historyFrom"];
	        this.count = source["count"];
	        this.events = this.convertValues(source["events"], ResetEvent);
	        this.activities = this.convertValues(source["activities"], ResetActivity);
	        this.outage = this.convertValues(source["outage"], ResetOutage);
	        this.monitor = this.convertValues(source["monitor"], ResetMonitor);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.cache = this.convertValues(source["cache"], CacheMeta);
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
	
	export class StoryNeighborLinks {
	    aihot: string;
	    api: string;
	
	    static createFrom(source: any = {}) {
	        return new StoryNeighborLinks(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aihot = source["aihot"];
	        this.api = source["api"];
	    }
	}
	export class StoryNeighbor {
	    publicId: string;
	    title: string;
	    relation: string;
	    links: StoryNeighborLinks;
	
	    static createFrom(source: any = {}) {
	        return new StoryNeighbor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.publicId = source["publicId"];
	        this.title = source["title"];
	        this.relation = source["relation"];
	        this.links = this.convertValues(source["links"], StoryNeighborLinks);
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
	export class StoryReportLinks {
	    aihot: string;
	    original?: string;
	
	    static createFrom(source: any = {}) {
	        return new StoryReportLinks(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aihot = source["aihot"];
	        this.original = source["original"];
	    }
	}
	export class StoryReportSource {
	    id?: string;
	    name: string;
	    firstParty: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StoryReportSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.firstParty = source["firstParty"];
	    }
	}
	export class StoryReport {
	    id: string;
	    title: string;
	    summary: string;
	    source: StoryReportSource;
	    publishedAt: string;
	    links: StoryReportLinks;
	
	    static createFrom(source: any = {}) {
	        return new StoryReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.source = this.convertValues(source["source"], StoryReportSource);
	        this.publishedAt = source["publishedAt"];
	        this.links = this.convertValues(source["links"], StoryReportLinks);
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
	export class Story {
	    publicId: string;
	    title: string;
	    status: string;
	    sourceCount: number;
	    reportCount: number;
	    firstReportAt: string;
	    latestAt: string;
	    latest: string;
	    digest: string;
	    digestUpdatedAt: string;
	    links: AIHOTLink;
	    reports: StoryReport[];
	    storyline: StoryNeighbor[];
	    related: StoryNeighbor[];
	
	    static createFrom(source: any = {}) {
	        return new Story(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.publicId = source["publicId"];
	        this.title = source["title"];
	        this.status = source["status"];
	        this.sourceCount = source["sourceCount"];
	        this.reportCount = source["reportCount"];
	        this.firstReportAt = source["firstReportAt"];
	        this.latestAt = source["latestAt"];
	        this.latest = source["latest"];
	        this.digest = source["digest"];
	        this.digestUpdatedAt = source["digestUpdatedAt"];
	        this.links = this.convertValues(source["links"], AIHOTLink);
	        this.reports = this.convertValues(source["reports"], StoryReport);
	        this.storyline = this.convertValues(source["storyline"], StoryNeighbor);
	        this.related = this.convertValues(source["related"], StoryNeighbor);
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
	
	
	
	
	
	export class StoryResult {
	    schemaVersion: number;
	    story: Story;
	    notice?: Notice;
	    cache: CacheMeta;
	
	    static createFrom(source: any = {}) {
	        return new StoryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.story = this.convertValues(source["story"], Story);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.cache = this.convertValues(source["cache"], CacheMeta);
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

export namespace app {
	
	export class AICandidate {
	    name: string;
	    protocol: string;
	    baseURL: string;
	    apiKey: string;
	    model: string;
	
	    static createFrom(source: any = {}) {
	        return new AICandidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.protocol = source["protocol"];
	        this.baseURL = source["baseURL"];
	        this.apiKey = source["apiKey"];
	        this.model = source["model"];
	    }
	}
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
	export class AIModelStatus {
	    index: number;
	    name: string;
	    model: string;
	    available: boolean;
	    checked: boolean;
	    lastCheckedAt: string;
	    lastLatencyMs: number;
	    cooldownUntil: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new AIModelStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.name = source["name"];
	        this.model = source["model"];
	        this.available = source["available"];
	        this.checked = source["checked"];
	        this.lastCheckedAt = source["lastCheckedAt"];
	        this.lastLatencyMs = source["lastLatencyMs"];
	        this.cooldownUntil = source["cooldownUntil"];
	        this.reason = source["reason"];
	    }
	}
	export class AINewsNotifySettings {
	    enabled: boolean;
	    intervalMinutes: number;
	    providers: string[];
	
	    static createFrom(source: any = {}) {
	        return new AINewsNotifySettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.intervalMinutes = source["intervalMinutes"];
	        this.providers = source["providers"];
	    }
	}
	export class AISettings {
	    enabled: boolean;
	    timeoutSec: number;
	    autoCheckEnabled: boolean;
	    autoCheckIntervalMin: number;
	    candidates: AICandidate[];
	
	    static createFrom(source: any = {}) {
	        return new AISettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.timeoutSec = source["timeoutSec"];
	        this.autoCheckEnabled = source["autoCheckEnabled"];
	        this.autoCheckIntervalMin = source["autoCheckIntervalMin"];
	        this.candidates = this.convertValues(source["candidates"], AICandidate);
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
	export class AITestResult {
	    index: number;
	    name: string;
	    model: string;
	    ok: boolean;
	    message: string;
	    latencyMs: number;
	
	    static createFrom(source: any = {}) {
	        return new AITestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.name = source["name"];
	        this.model = source["model"];
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.latencyMs = source["latencyMs"];
	    }
	}
	export class AddFavoriteByRefResult {
	    repo: string;
	    repo_url: string;
	    source: string;
	    from_cache: boolean;
	    meta_ok: boolean;
	    interpret_ok: boolean;
	    meta_note: string;
	    interpret_note: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new AddFavoriteByRefResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repo = source["repo"];
	        this.repo_url = source["repo_url"];
	        this.source = source["source"];
	        this.from_cache = source["from_cache"];
	        this.meta_ok = source["meta_ok"];
	        this.interpret_ok = source["interpret_ok"];
	        this.meta_note = source["meta_note"];
	        this.interpret_note = source["interpret_note"];
	        this.message = source["message"];
	    }
	}
	export class AppInfo {
	    appName: string;
	    appTitle: string;
	    version: string;
	    commit: string;
	    buildTime: string;
	    goVersion: string;
	    osVersion: string;
	    arch: string;
	    debug: boolean;
	    executablePath: string;
	    databasePath: string;
	    logPath: string;
	    configPath: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appName = source["appName"];
	        this.appTitle = source["appTitle"];
	        this.version = source["version"];
	        this.commit = source["commit"];
	        this.buildTime = source["buildTime"];
	        this.goVersion = source["goVersion"];
	        this.osVersion = source["osVersion"];
	        this.arch = source["arch"];
	        this.debug = source["debug"];
	        this.executablePath = source["executablePath"];
	        this.databasePath = source["databasePath"];
	        this.logPath = source["logPath"];
	        this.configPath = source["configPath"];
	    }
	}
	export class ResourceBarSettings {
	    showCpu: boolean;
	    showMemory: boolean;
	    showVram: boolean;
	    showTraffic: boolean;
	    showMinimize: boolean;
	    confirmOnQuit: boolean;
	    taskbarMetric: string;
	    trafficBandwidthMbps?: number;
	
	    static createFrom(source: any = {}) {
	        return new ResourceBarSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.showCpu = source["showCpu"];
	        this.showMemory = source["showMemory"];
	        this.showVram = source["showVram"];
	        this.showTraffic = source["showTraffic"];
	        this.showMinimize = source["showMinimize"];
	        this.confirmOnQuit = source["confirmOnQuit"];
	        this.taskbarMetric = source["taskbarMetric"];
	        this.trafficBandwidthMbps = source["trafficBandwidthMbps"];
	    }
	}
	export class AutoUpdateSettings {
	    enabled: boolean;

	    static createFrom(source: any = {}) {
	        return new AutoUpdateSettings(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class AppSettings {
	    ai: AISettings;
	    autoRefreshMinutes: number;
	    autoInterpretOnFetch: boolean;
	    autoStart: boolean;
	    autoStartSupported: boolean;
	    autoUpdate: AutoUpdateSettings;
	    resourceBar: ResourceBarSettings;
	    modules: modules.Config;
	    aiNewsNotify: AINewsNotifySettings;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ai = this.convertValues(source["ai"], AISettings);
	        this.autoRefreshMinutes = source["autoRefreshMinutes"];
	        this.autoInterpretOnFetch = source["autoInterpretOnFetch"];
	        this.autoStart = source["autoStart"];
	        this.autoStartSupported = source["autoStartSupported"];
	        this.autoUpdate = this.convertValues(source["autoUpdate"], AutoUpdateSettings);
	        this.resourceBar = this.convertValues(source["resourceBar"], ResourceBarSettings);
	        this.modules = this.convertValues(source["modules"], modules.Config);
	        this.aiNewsNotify = this.convertValues(source["aiNewsNotify"], AINewsNotifySettings);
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
	export class AutoThemeInfo {
	    dark: boolean;
	    sunrise: string;
	    sunset: string;
	    latitude: number;
	    longitude: number;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new AutoThemeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dark = source["dark"];
	        this.sunrise = source["sunrise"];
	        this.sunset = source["sunset"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	        this.source = source["source"];
	    }
	}

	export class BackupLocalRecord {
	    name: string;
	    path: string;
	    bytes: number;
	    modifiedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupLocalRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.bytes = source["bytes"];
	        this.modifiedAt = source["modifiedAt"];
	    }
	}
	export class BackupOverviewInfo {
	    userDir: string;
	    databaseBytes: number;
	    notesAssetCount: number;
	    notesAssetBytes: number;
	    hasConfigFile: boolean;
	    pending?: backup.PendingInfo;
	    autoBackups: BackupLocalRecord[];
	
	    static createFrom(source: any = {}) {
	        return new BackupOverviewInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.userDir = source["userDir"];
	        this.databaseBytes = source["databaseBytes"];
	        this.notesAssetCount = source["notesAssetCount"];
	        this.notesAssetBytes = source["notesAssetBytes"];
	        this.hasConfigFile = source["hasConfigFile"];
	        this.pending = this.convertValues(source["pending"], backup.PendingInfo);
	        this.autoBackups = this.convertValues(source["autoBackups"], BackupLocalRecord);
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
	    theme: string;
	    locale: string;
	    systemLocale: string;
	
	    static createFrom(source: any = {}) {
	        return new UIPreferences(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sidebarWidth = source["sidebarWidth"];
	        this.sidebarCollapsed = source["sidebarCollapsed"];
	        this.homeViewKey = source["homeViewKey"];
	        this.theme = source["theme"];
	        this.locale = source["locale"];
	        this.systemLocale = source["systemLocale"];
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
	export class DashboardSelf {
	    available: boolean;
	    message: string;
	    name: string;
	    pid: number;
	    processCount: number;
	    threadCount: number;
	
	    static createFrom(source: any = {}) {
	        return new DashboardSelf(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.name = source["name"];
	        this.pid = source["pid"];
	        this.processCount = source["processCount"];
	        this.threadCount = source["threadCount"];
	    }
	}
	export class DashboardGPU {
	    available: boolean;
	    message: string;
	    deviceName: string;
	    vendor: string;
	    source: string;
	    gpuPercent: number;
	    dedicatedUsedMB: number;
	    dedicatedTotalMB: number;
	    sharedUsedMB: number;
	    sharedTotalMB: number;
	    tempC: number;
	    powerW: number;
	    powerLimitW: number;
	    fanPercent: number;
	    hasTemp: boolean;
	    hasPower: boolean;
	    hasFan: boolean;
	    sampledAt: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardGPU(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.deviceName = source["deviceName"];
	        this.vendor = source["vendor"];
	        this.source = source["source"];
	        this.gpuPercent = source["gpuPercent"];
	        this.dedicatedUsedMB = source["dedicatedUsedMB"];
	        this.dedicatedTotalMB = source["dedicatedTotalMB"];
	        this.sharedUsedMB = source["sharedUsedMB"];
	        this.sharedTotalMB = source["sharedTotalMB"];
	        this.tempC = source["tempC"];
	        this.powerW = source["powerW"];
	        this.powerLimitW = source["powerLimitW"];
	        this.fanPercent = source["fanPercent"];
	        this.hasTemp = source["hasTemp"];
	        this.hasPower = source["hasPower"];
	        this.hasFan = source["hasFan"];
	        this.sampledAt = source["sampledAt"];
	    }
	}
	export class DashboardPorts {
	    available: boolean;
	    message: string;
	    total: number;
	    uniquePorts: number;
	    tcp: number;
	    udp: number;
	    exposed: number;
	    loopbackOnly: number;
	    restricted: number;
	    processes: number;
	    scannedAt: string;
	    elapsedMs: number;
	    protocol: DashboardCount[];
	    ranges: DashboardCount[];
	    families: DashboardCount[];
	    topProcesses: DashboardCount[];
	
	    static createFrom(source: any = {}) {
	        return new DashboardPorts(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.total = source["total"];
	        this.uniquePorts = source["uniquePorts"];
	        this.tcp = source["tcp"];
	        this.udp = source["udp"];
	        this.exposed = source["exposed"];
	        this.loopbackOnly = source["loopbackOnly"];
	        this.restricted = source["restricted"];
	        this.processes = source["processes"];
	        this.scannedAt = source["scannedAt"];
	        this.elapsedMs = source["elapsedMs"];
	        this.protocol = this.convertValues(source["protocol"], DashboardCount);
	        this.ranges = this.convertValues(source["ranges"], DashboardCount);
	        this.families = this.convertValues(source["families"], DashboardCount);
	        this.topProcesses = this.convertValues(source["topProcesses"], DashboardCount);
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
	export class DashboardRepo {
	    repo: string;
	    stars: number;
	    language: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardRepo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repo = source["repo"];
	        this.stars = source["stars"];
	        this.language = source["language"];
	    }
	}
	export class DashboardCount {
	    name: string;
	    value: number;
	
	    static createFrom(source: any = {}) {
	        return new DashboardCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	    }
	}
	export class DashboardTrend {
	    available: boolean;
	    loadError: string;
	    totalRepos: number;
	    totalRows: number;
	    snapshotDays: number;
	    latestDate: string;
	    oldestDate: string;
	    generatedAt: string;
	    staleDays: number;
	    isStale: boolean;
	    profiledZh: number;
	    newCount: number;
	    languages: DashboardCount[];
	    licenses: DashboardCount[];
	    tags: DashboardCount[];
	    daily: DashboardCount[];
	    topRepos: DashboardRepo[];
	
	    static createFrom(source: any = {}) {
	        return new DashboardTrend(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.loadError = source["loadError"];
	        this.totalRepos = source["totalRepos"];
	        this.totalRows = source["totalRows"];
	        this.snapshotDays = source["snapshotDays"];
	        this.latestDate = source["latestDate"];
	        this.oldestDate = source["oldestDate"];
	        this.generatedAt = source["generatedAt"];
	        this.staleDays = source["staleDays"];
	        this.isStale = source["isStale"];
	        this.profiledZh = source["profiledZh"];
	        this.newCount = source["newCount"];
	        this.languages = this.convertValues(source["languages"], DashboardCount);
	        this.licenses = this.convertValues(source["licenses"], DashboardCount);
	        this.tags = this.convertValues(source["tags"], DashboardCount);
	        this.daily = this.convertValues(source["daily"], DashboardCount);
	        this.topRepos = this.convertValues(source["topRepos"], DashboardRepo);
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
	export class DashboardFile {
	    name: string;
	    path: string;
	    bytes: number;
	    modifiedAt: string;
	    exists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DashboardFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.bytes = source["bytes"];
	        this.modifiedAt = source["modifiedAt"];
	        this.exists = source["exists"];
	    }
	}
	export class DashboardSystem {
	    uptimeSec: number;
	    startedAt: string;
	    version: string;
	    commit: string;
	    buildTime: string;
	    goVersion: string;
	    platform: string;
	    debug: boolean;
	    goroutines: number;
	    heapAllocMB: number;
	    autoRefreshOn: boolean;
	    autoRefreshMinutes: number;
	    groups: number;
	    pages: number;
	    files: DashboardFile[];
	
	    static createFrom(source: any = {}) {
	        return new DashboardSystem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uptimeSec = source["uptimeSec"];
	        this.startedAt = source["startedAt"];
	        this.version = source["version"];
	        this.commit = source["commit"];
	        this.buildTime = source["buildTime"];
	        this.goVersion = source["goVersion"];
	        this.platform = source["platform"];
	        this.debug = source["debug"];
	        this.goroutines = source["goroutines"];
	        this.heapAllocMB = source["heapAllocMB"];
	        this.autoRefreshOn = source["autoRefreshOn"];
	        this.autoRefreshMinutes = source["autoRefreshMinutes"];
	        this.groups = source["groups"];
	        this.pages = source["pages"];
	        this.files = this.convertValues(source["files"], DashboardFile);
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
	export class Dashboard {
	    generatedAt: string;
	    system: DashboardSystem;
	    trend: DashboardTrend;
	    ports: DashboardPorts;
	    gpu: DashboardGPU;
	    self: DashboardSelf;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Dashboard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.generatedAt = source["generatedAt"];
	        this.system = this.convertValues(source["system"], DashboardSystem);
	        this.trend = this.convertValues(source["trend"], DashboardTrend);
	        this.ports = this.convertValues(source["ports"], DashboardPorts);
	        this.gpu = this.convertValues(source["gpu"], DashboardGPU);
	        this.self = this.convertValues(source["self"], DashboardSelf);
	        this.warnings = source["warnings"];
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
	
	
	
	export class DashboardPoem {
	    available: boolean;
	    message: string;
	    title: string;
	    author: string;
	    dynasty: string;
	    type: string;
	    content: string[];
	    fetchedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardPoem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.title = source["title"];
	        this.author = source["author"];
	        this.dynasty = source["dynasty"];
	        this.type = source["type"];
	        this.content = source["content"];
	        this.fetchedAt = source["fetchedAt"];
	    }
	}
	
	
	export class DashboardResources {
	    available: boolean;
	    message: string;
	    warming: boolean;
	    generatedAt: string;
	    cpuPercent: number;
	    logicalCpus: number;
	    appCount: number;
	    processCount: number;
	    memoryBytes: number;
	    totalMemoryBytes: number;
	    memoryPercent: number;
	    gpuAvailable: boolean;
	    dedicatedUsedBytes: number;
	    dedicatedTotalBytes: number;
	    vramPercent: number;
	    trafficAvailable: boolean;
	    trafficWarming: boolean;
	    rxBytesPerSec: number;
	    txBytesPerSec: number;
	    sessionRxBytes: number;
	    sessionTxBytes: number;
	    linkSpeedBps: number;
	    trafficPercent: number;
	    activeAdapters: number;
	    primaryAdapter: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardResources(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.warming = source["warming"];
	        this.generatedAt = source["generatedAt"];
	        this.cpuPercent = source["cpuPercent"];
	        this.logicalCpus = source["logicalCpus"];
	        this.appCount = source["appCount"];
	        this.processCount = source["processCount"];
	        this.memoryBytes = source["memoryBytes"];
	        this.totalMemoryBytes = source["totalMemoryBytes"];
	        this.memoryPercent = source["memoryPercent"];
	        this.gpuAvailable = source["gpuAvailable"];
	        this.dedicatedUsedBytes = source["dedicatedUsedBytes"];
	        this.dedicatedTotalBytes = source["dedicatedTotalBytes"];
	        this.vramPercent = source["vramPercent"];
	        this.trafficAvailable = source["trafficAvailable"];
	        this.trafficWarming = source["trafficWarming"];
	        this.rxBytesPerSec = source["rxBytesPerSec"];
	        this.txBytesPerSec = source["txBytesPerSec"];
	        this.sessionRxBytes = source["sessionRxBytes"];
	        this.sessionTxBytes = source["sessionTxBytes"];
	        this.linkSpeedBps = source["linkSpeedBps"];
	        this.trafficPercent = source["trafficPercent"];
	        this.activeAdapters = source["activeAdapters"];
	        this.primaryAdapter = source["primaryAdapter"];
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
	export class MusicArtist {
	    id: string;
	    name: string;
	    cover_url: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicArtist(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.cover_url = source["cover_url"];
	    }
	}
	export class MusicCredentialState {
	    logged_in: boolean;
	    reason: string;
	    message: string;
	    nickname: string;
	    user_id: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicCredentialState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.logged_in = source["logged_in"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	        this.nickname = source["nickname"];
	        this.user_id = source["user_id"];
	    }
	}
	export class MusicDLNADevice {
	    id: string;
	    name: string;
	    host: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicDLNADevice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	    }
	}
	export class MusicDLNADevicesResult {
	    devices: MusicDLNADevice[];
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicDLNADevicesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.devices = this.convertValues(source["devices"], MusicDLNADevice);
	        this.reason = source["reason"];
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
	export class MusicDLNAResult {
	    ok: boolean;
	    reason: string;
	    message: string;
	    device_id: string;
	    device_name: string;
	    track_id: string;
	    volume: number;
	    transport_state: string;
	    position_sec: number;
	
	    static createFrom(source: any = {}) {
	        return new MusicDLNAResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	        this.device_id = source["device_id"];
	        this.device_name = source["device_name"];
	        this.track_id = source["track_id"];
	        this.volume = source["volume"];
	        this.transport_state = source["transport_state"];
	        this.position_sec = source["position_sec"];
	    }
	}
	export class MusicDLNAStatus {
	    active: boolean;
	    device_id: string;
	    device_name: string;
	    track_id: string;
	    volume: number;
	    transport_state: string;
	    position_sec: number;
	
	    static createFrom(source: any = {}) {
	        return new MusicDLNAStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.device_id = source["device_id"];
	        this.device_name = source["device_name"];
	        this.track_id = source["track_id"];
	        this.volume = source["volume"];
	        this.transport_state = source["transport_state"];
	        this.position_sec = source["position_sec"];
	    }
	}
	export class MusicDiscoveryPlaylist {
	    id: string;
	    name: string;
	    cover_url: string;
	    track_count: number;
	    play_count: number;
	    update_frequency: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicDiscoveryPlaylist(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.cover_url = source["cover_url"];
	        this.track_count = source["track_count"];
	        this.play_count = source["play_count"];
	        this.update_frequency = source["update_frequency"];
	        this.description = source["description"];
	    }
	}
	export class MusicTrack {
	    id: string;
	    title: string;
	    artist: string;
	    album: string;
	    cover_url: string;
	    duration_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new MusicTrack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.artist = source["artist"];
	        this.album = source["album"];
	        this.cover_url = source["cover_url"];
	        this.duration_ms = source["duration_ms"];
	    }
	}
	export class MusicDiscoveryResult {
	    hot_playlists: MusicDiscoveryPlaylist[];
	    personal_playlists: MusicDiscoveryPlaylist[];
	    daily_tracks: MusicTrack[];
	    charts: MusicDiscoveryPlaylist[];
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicDiscoveryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hot_playlists = this.convertValues(source["hot_playlists"], MusicDiscoveryPlaylist);
	        this.personal_playlists = this.convertValues(source["personal_playlists"], MusicDiscoveryPlaylist);
	        this.daily_tracks = this.convertValues(source["daily_tracks"], MusicTrack);
	        this.charts = this.convertValues(source["charts"], MusicDiscoveryPlaylist);
	        this.reason = source["reason"];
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
	export class MusicLikeResult {
	    track_id: string;
	    liked: boolean;
	    cloud_synced: boolean;
	    reason: string;
	    message: string;
	    cloud_message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicLikeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.track_id = source["track_id"];
	        this.liked = source["liked"];
	        this.cloud_synced = source["cloud_synced"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	        this.cloud_message = source["cloud_message"];
	    }
	}
	export class MusicLikeStateResult {
	    ids: string[];
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicLikeStateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ids = source["ids"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	    }
	}
	export class MusicLikedTrack {
	    track_id: string;
	    title: string;
	    artist: string;
	    album: string;
	    cover_url: string;
	    duration_ms: number;
	    created_at: number;
	
	    static createFrom(source: any = {}) {
	        return new MusicLikedTrack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.track_id = source["track_id"];
	        this.title = source["title"];
	        this.artist = source["artist"];
	        this.album = source["album"];
	        this.cover_url = source["cover_url"];
	        this.duration_ms = source["duration_ms"];
	        this.created_at = source["created_at"];
	    }
	}
	export class MusicLikedListResult {
	    tracks: MusicLikedTrack[];
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicLikedListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tracks = this.convertValues(source["tracks"], MusicLikedTrack);
	        this.reason = source["reason"];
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
	
	export class MusicLyricWord {
	    text: string;
	    start_ms: number;
	    end_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new MusicLyricWord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.start_ms = source["start_ms"];
	        this.end_ms = source["end_ms"];
	    }
	}
	export class MusicLyricLine {
	    start_ms: number;
	    end_ms: number;
	    text: string;
	    words: MusicLyricWord[];
	
	    static createFrom(source: any = {}) {
	        return new MusicLyricLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start_ms = source["start_ms"];
	        this.end_ms = source["end_ms"];
	        this.text = source["text"];
	        this.words = this.convertValues(source["words"], MusicLyricWord);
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
	
	export class MusicLyrics {
	    track_id: string;
	    lines: MusicLyricLine[];
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicLyrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.track_id = source["track_id"];
	        this.lines = this.convertValues(source["lines"], MusicLyricLine);
	        this.reason = source["reason"];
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
	export class MusicPlayback {
	    track_id: string;
	    duration_ms: number;
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicPlayback(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.track_id = source["track_id"];
	        this.duration_ms = source["duration_ms"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	    }
	}
	export class MusicPlayAllResult {
	    playlist_id: string;
	    tracks: MusicTrack[];
	    first: MusicPlayback;
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicPlayAllResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.playlist_id = source["playlist_id"];
	        this.tracks = this.convertValues(source["tracks"], MusicTrack);
	        this.first = this.convertValues(source["first"], MusicPlayback);
	        this.reason = source["reason"];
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
	
	export class MusicPlaylist {
	    id: string;
	    name: string;
	    cover_url: string;
	    track_count: number;
	    ownership: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicPlaylist(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.cover_url = source["cover_url"];
	        this.track_count = source["track_count"];
	        this.ownership = source["ownership"];
	    }
	}
	export class MusicPlaylistDetailResult {
	    playlist: MusicPlaylist;
	    tracks: MusicTrack[];
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicPlaylistDetailResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.playlist = this.convertValues(source["playlist"], MusicPlaylist);
	        this.tracks = this.convertValues(source["tracks"], MusicTrack);
	        this.reason = source["reason"];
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
	export class MusicPlaylistsResult {
	    playlists: MusicPlaylist[];
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicPlaylistsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.playlists = this.convertValues(source["playlists"], MusicPlaylist);
	        this.reason = source["reason"];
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
	export class MusicQRProgress {
	    key: string;
	    status: number;
	    message: string;
	    logged_in: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MusicQRProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.status = source["status"];
	        this.message = source["message"];
	        this.logged_in = source["logged_in"];
	    }
	}
	export class MusicQRSession {
	    key: string;
	    qr_url: string;
	    qr_image: string;
	    expires_in: number;
	    status: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicQRSession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.qr_url = source["qr_url"];
	        this.qr_image = source["qr_image"];
	        this.expires_in = source["expires_in"];
	        this.status = source["status"];
	        this.message = source["message"];
	    }
	}
	export class MusicSearchResult {
	    tracks: MusicTrack[];
	    playlists: MusicPlaylist[];
	    artists: MusicArtist[];
	    reason: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MusicSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tracks = this.convertValues(source["tracks"], MusicTrack);
	        this.playlists = this.convertValues(source["playlists"], MusicPlaylist);
	        this.artists = this.convertValues(source["artists"], MusicArtist);
	        this.reason = source["reason"];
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
	
	export class ProcessNameStatus {
	    aiEnabled: boolean;
	    builtinCount: number;
	    cachedCount: number;
	    pendingCount: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProcessNameStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aiEnabled = source["aiEnabled"];
	        this.builtinCount = source["builtinCount"];
	        this.cachedCount = source["cachedCount"];
	        this.pendingCount = source["pendingCount"];
	        this.message = source["message"];
	    }
	}
	
	export class ResourceOverview {
	    resources: DashboardResources;
	    settings: ResourceBarSettings;
	    taskbarAvailable: boolean;
	    trayAvailable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ResourceOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.resources = this.convertValues(source["resources"], DashboardResources);
	        this.settings = this.convertValues(source["settings"], ResourceBarSettings);
	        this.taskbarAvailable = source["taskbarAvailable"];
	        this.trayAvailable = source["trayAvailable"];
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
	
	
	export class UpdateInstallResult {
	    started: boolean;
	    restarting: boolean;
	    manualInstall: boolean;
	    path: string;
	    message: string;

	    static createFrom(source: any = {}) {
	        return new UpdateInstallResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.started = source["started"];
	        this.restarting = source["restarting"];
	        this.manualInstall = source["manualInstall"];
	        this.path = source["path"];
	        this.message = source["message"];
	    }
	}
	export class UpdateStatus {
	    state: string;
	    message: string;
	    currentVersion: string;
	    latestVersion: string;
	    releaseName: string;
	    releaseNotes: string;
	    releaseURL: string;
	    publishedAt: string;
	    assetName: string;
	    assetURL: string;
	    assetSize: number;
	    downloadedBytes: number;
	    percent: number;
	    downloadPath: string;
	    manualInstall: boolean;
	    notify: boolean;
	    updatedAt: string;

	    static createFrom(source: any = {}) {
	        return new UpdateStatus(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.message = source["message"];
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.releaseName = source["releaseName"];
	        this.releaseNotes = source["releaseNotes"];
	        this.releaseURL = source["releaseURL"];
	        this.publishedAt = source["publishedAt"];
	        this.assetName = source["assetName"];
	        this.assetURL = source["assetURL"];
	        this.assetSize = source["assetSize"];
	        this.downloadedBytes = source["downloadedBytes"];
	        this.percent = source["percent"];
	        this.downloadPath = source["downloadPath"];
	        this.manualInstall = source["manualInstall"];
	        this.notify = source["notify"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class WorkbenchSearchHit {
	    kind: string;
	    id: string;
	    title: string;
	    subtitle: string;
	    viewKey: string;
	    extra?: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkbenchSearchHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.id = source["id"];
	        this.title = source["title"];
	        this.subtitle = source["subtitle"];
	        this.viewKey = source["viewKey"];
	        this.extra = source["extra"];
	    }
	}
	export class WorkbenchSearchResult {
	    query: string;
	    hits: WorkbenchSearchHit[];
	
	    static createFrom(source: any = {}) {
	        return new WorkbenchSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.hits = this.convertValues(source["hits"], WorkbenchSearchHit);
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
	export class ZreadBrief {
	    overview: string;
	    highlights: string[];
	    latest: string[];
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ZreadBrief(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.overview = source["overview"];
	        this.highlights = source["highlights"];
	        this.latest = source["latest"];
	        this.url = source["url"];
	    }
	}

}

export namespace backup {
	
	export class ExportResult {
	    zipPath: string;
	    fileCount: number;
	    totalBytes: number;
	    zipBytes: number;
	    notesAssetCount: number;
	    includesSecrets: boolean;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.zipPath = source["zipPath"];
	        this.fileCount = source["fileCount"];
	        this.totalBytes = source["totalBytes"];
	        this.zipBytes = source["zipBytes"];
	        this.notesAssetCount = source["notesAssetCount"];
	        this.includesSecrets = source["includesSecrets"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class FileEntry {
	    path: string;
	    size: number;
	    sha256: string;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.size = source["size"];
	        this.sha256 = source["sha256"];
	    }
	}
	export class Manifest {
	    schemaVersion: number;
	    appVersion: string;
	    createdAt: string;
	    includesSecrets: boolean;
	    files: FileEntry[];
	
	    static createFrom(source: any = {}) {
	        return new Manifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.appVersion = source["appVersion"];
	        this.createdAt = source["createdAt"];
	        this.includesSecrets = source["includesSecrets"];
	        this.files = this.convertValues(source["files"], FileEntry);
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
	export class InspectResult {
	    zipPath: string;
	    manifest: Manifest;
	    fileCount: number;
	    totalBytes: number;
	    notesAssetCount: number;
	
	    static createFrom(source: any = {}) {
	        return new InspectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.zipPath = source["zipPath"];
	        this.manifest = this.convertValues(source["manifest"], Manifest);
	        this.fileCount = source["fileCount"];
	        this.totalBytes = source["totalBytes"];
	        this.notesAssetCount = source["notesAssetCount"];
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
	
	export class PendingInfo {
	    sourceZip: string;
	    preRestoreBackup: string;
	    stagedAt: string;
	    manifest: Manifest;
	
	    static createFrom(source: any = {}) {
	        return new PendingInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceZip = source["sourceZip"];
	        this.preRestoreBackup = source["preRestoreBackup"];
	        this.stagedAt = source["stagedAt"];
	        this.manifest = this.convertValues(source["manifest"], Manifest);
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

export namespace badge {
	
	export class Status {
	    id: string;
	    name: string;
	    category: string;
	    description: string;
	    icon: string;
	    unit: string;
	    target: number;
	    earned: boolean;
	    earnedAt: number;
	    progress: number;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.description = source["description"];
	        this.icon = source["icon"];
	        this.unit = source["unit"];
	        this.target = source["target"];
	        this.earned = source["earned"];
	        this.earnedAt = source["earnedAt"];
	        this.progress = source["progress"];
	    }
	}
	export class Summary {
	    earned: number;
	    total: number;
	    badges: Status[];
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.earned = source["earned"];
	        this.total = source["total"];
	        this.badges = this.convertValues(source["badges"], Status);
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

export namespace checkin {
	
	export class AwardPreview {
	    streak: number;
	    stone: number;
	    cultivation: number;
	
	    static createFrom(source: any = {}) {
	        return new AwardPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.streak = source["streak"];
	        this.stone = source["stone"];
	        this.cultivation = source["cultivation"];
	    }
	}
	export class Goal {
	    id: number;
	    title: string;
	    durationDays: number;
	    startDay: string;
	    endDay: string;
	    createdAt: number;
	    archivedAt: number;
	    renewCount: number;
	
	    static createFrom(source: any = {}) {
	        return new Goal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.durationDays = source["durationDays"];
	        this.startDay = source["startDay"];
	        this.endDay = source["endDay"];
	        this.createdAt = source["createdAt"];
	        this.archivedAt = source["archivedAt"];
	        this.renewCount = source["renewCount"];
	    }
	}
	export class Record {
	    id: number;
	    goalId: number;
	    day: string;
	    at: number;
	    backfill: boolean;
	    streak: number;
	    stone: number;
	    cultivation: number;
	    stoneLedgerId: number;
	    cultivationLedgerId: number;
	
	    static createFrom(source: any = {}) {
	        return new Record(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.goalId = source["goalId"];
	        this.day = source["day"];
	        this.at = source["at"];
	        this.backfill = source["backfill"];
	        this.streak = source["streak"];
	        this.stone = source["stone"];
	        this.cultivation = source["cultivation"];
	        this.stoneLedgerId = source["stoneLedgerId"];
	        this.cultivationLedgerId = source["cultivationLedgerId"];
	    }
	}
	export class GoalDetail {
	    goal: Goal;
	    records: Record[];
	    currentStreak: number;
	    bestStreak: number;
	    checkedToday: boolean;
	    nextAward: AwardPreview;
	    remainingDays: number;
	    elapsedDays: number;
	    progress: number;
	
	    static createFrom(source: any = {}) {
	        return new GoalDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.goal = this.convertValues(source["goal"], Goal);
	        this.records = this.convertValues(source["records"], Record);
	        this.currentStreak = source["currentStreak"];
	        this.bestStreak = source["bestStreak"];
	        this.checkedToday = source["checkedToday"];
	        this.nextAward = this.convertValues(source["nextAward"], AwardPreview);
	        this.remainingDays = source["remainingDays"];
	        this.elapsedDays = source["elapsedDays"];
	        this.progress = source["progress"];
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
	export class HeatCell {
	    date: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new HeatCell(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.count = source["count"];
	    }
	}
	export class Heatmap {
	    heatmap: HeatCell[];
	    heatStart: string;
	    heatEnd: string;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new Heatmap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.heatmap = this.convertValues(source["heatmap"], HeatCell);
	        this.heatStart = source["heatStart"];
	        this.heatEnd = source["heatEnd"];
	        this.total = source["total"];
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

export namespace countdown {
	
	export class CalendarOccurrence {
	    countdownId: number;
	    title: string;
	    category: string;
	    date: string;
	    timeOfDay: string;
	    allDay: boolean;
	    calendarType: string;
	    lunarLabel: string;
	    cycleNumber: number;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new CalendarOccurrence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.countdownId = source["countdownId"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.date = source["date"];
	        this.timeOfDay = source["timeOfDay"];
	        this.allDay = source["allDay"];
	        this.calendarType = source["calendarType"];
	        this.lunarLabel = source["lunarLabel"];
	        this.cycleNumber = source["cycleNumber"];
	        this.note = source["note"];
	    }
	}
	export class Reminder {
	    preset?: string;
	    value: number;
	    unit: string;
	
	    static createFrom(source: any = {}) {
	        return new Reminder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.preset = source["preset"];
	        this.value = source["value"];
	        this.unit = source["unit"];
	    }
	}
	export class RecurrenceRule {
	    mode: string;
	    freq?: string;
	    interval?: number;
	    weekdays?: number[];
	    monthMode?: string;
	    monthDays?: number[];
	    yearMode?: string;
	    yearMonths?: number[];
	    nthWeek?: number;
	    nthWeekday?: number;
	    endType?: string;
	    endUntil?: string;
	    endCount?: number;
	
	    static createFrom(source: any = {}) {
	        return new RecurrenceRule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.freq = source["freq"];
	        this.interval = source["interval"];
	        this.weekdays = source["weekdays"];
	        this.monthMode = source["monthMode"];
	        this.monthDays = source["monthDays"];
	        this.yearMode = source["yearMode"];
	        this.yearMonths = source["yearMonths"];
	        this.nthWeek = source["nthWeek"];
	        this.nthWeekday = source["nthWeekday"];
	        this.endType = source["endType"];
	        this.endUntil = source["endUntil"];
	        this.endCount = source["endCount"];
	    }
	}
	export class Detail {
	    id: number;
	    title: string;
	    category: string;
	    calendarType: string;
	    allDay: boolean;
	    targetYear: number;
	    targetMonth: number;
	    targetDay: number;
	    targetLeap: boolean;
	    timeOfDay: string;
	    startSolarDate: string;
	    recurrence: RecurrenceRule;
	    reminders: Reminder[];
	    pinned: boolean;
	    note: string;
	    createdAt: number;
	    updatedAt: number;
	    archivedAt: number;
	    nextOccurrenceAt: number;
	    nextSolarDate: string;
	    nextLunarLabel: string;
	    startLunarLabel: string;
	    daysRemaining: number;
	    elapsedDays: number;
	    state: string;
	    cycleNumber: number;
	    occurrenceIndex: number;
	    dashboardEligible: boolean;
	    dashboardReason: string;
	    earliestReminderAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Detail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.calendarType = source["calendarType"];
	        this.allDay = source["allDay"];
	        this.targetYear = source["targetYear"];
	        this.targetMonth = source["targetMonth"];
	        this.targetDay = source["targetDay"];
	        this.targetLeap = source["targetLeap"];
	        this.timeOfDay = source["timeOfDay"];
	        this.startSolarDate = source["startSolarDate"];
	        this.recurrence = this.convertValues(source["recurrence"], RecurrenceRule);
	        this.reminders = this.convertValues(source["reminders"], Reminder);
	        this.pinned = source["pinned"];
	        this.note = source["note"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.archivedAt = source["archivedAt"];
	        this.nextOccurrenceAt = source["nextOccurrenceAt"];
	        this.nextSolarDate = source["nextSolarDate"];
	        this.nextLunarLabel = source["nextLunarLabel"];
	        this.startLunarLabel = source["startLunarLabel"];
	        this.daysRemaining = source["daysRemaining"];
	        this.elapsedDays = source["elapsedDays"];
	        this.state = source["state"];
	        this.cycleNumber = source["cycleNumber"];
	        this.occurrenceIndex = source["occurrenceIndex"];
	        this.dashboardEligible = source["dashboardEligible"];
	        this.dashboardReason = source["dashboardReason"];
	        this.earliestReminderAt = source["earliestReminderAt"];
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
	export class Input {
	    title: string;
	    category: string;
	    calendarType: string;
	    allDay: boolean;
	    targetYear: number;
	    targetMonth: number;
	    targetDay: number;
	    targetLeap: boolean;
	    timeOfDay: string;
	    recurrence: RecurrenceRule;
	    reminders: Reminder[];
	    pinned: boolean;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new Input(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.category = source["category"];
	        this.calendarType = source["calendarType"];
	        this.allDay = source["allDay"];
	        this.targetYear = source["targetYear"];
	        this.targetMonth = source["targetMonth"];
	        this.targetDay = source["targetDay"];
	        this.targetLeap = source["targetLeap"];
	        this.timeOfDay = source["timeOfDay"];
	        this.recurrence = this.convertValues(source["recurrence"], RecurrenceRule);
	        this.reminders = this.convertValues(source["reminders"], Reminder);
	        this.pinned = source["pinned"];
	        this.note = source["note"];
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
	export class PreviewOccurrence {
	    solarDate: string;
	    timeOfDay: string;
	    lunarLabel: string;
	    cycleNumber: number;
	    index: number;
	    at: number;
	
	    static createFrom(source: any = {}) {
	        return new PreviewOccurrence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.solarDate = source["solarDate"];
	        this.timeOfDay = source["timeOfDay"];
	        this.lunarLabel = source["lunarLabel"];
	        this.cycleNumber = source["cycleNumber"];
	        this.index = source["index"];
	        this.at = source["at"];
	    }
	}
	

}

export namespace favorites {
	
	export class Favorite {
	    repo: string;
	    source: string;
	    repo_url: string;
	    language: string;
	    description: string;
	    description_zh: string;
	    problem_solved_zh: string;
	    tags: string[];
	    stars: number;
	    forks: number;
	    score: number;
	    note: string;
	    created_at: number;
	
	    static createFrom(source: any = {}) {
	        return new Favorite(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repo = source["repo"];
	        this.source = source["source"];
	        this.repo_url = source["repo_url"];
	        this.language = source["language"];
	        this.description = source["description"];
	        this.description_zh = source["description_zh"];
	        this.problem_solved_zh = source["problem_solved_zh"];
	        this.tags = source["tags"];
	        this.stars = source["stars"];
	        this.forks = source["forks"];
	        this.score = source["score"];
	        this.note = source["note"];
	        this.created_at = source["created_at"];
	    }
	}
	export class Input {
	    repo: string;
	    source: string;
	    repo_url: string;
	    language: string;
	    description: string;
	    description_zh: string;
	    problem_solved_zh: string;
	    tags: string[];
	    stars: number;
	    forks: number;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new Input(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repo = source["repo"];
	        this.source = source["source"];
	        this.repo_url = source["repo_url"];
	        this.language = source["language"];
	        this.description = source["description"];
	        this.description_zh = source["description_zh"];
	        this.problem_solved_zh = source["problem_solved_zh"];
	        this.tags = source["tags"];
	        this.stars = source["stars"];
	        this.forks = source["forks"];
	        this.score = source["score"];
	    }
	}

}

export namespace game {
	
	export class LedgerEntry {
	    id: number;
	    at: number;
	    kind: string;
	    currency: string;
	    amount: number;
	    reason: string;
	    refType: string;
	    refId: number;
	    priority: number;
	    meta: string;
	
	    static createFrom(source: any = {}) {
	        return new LedgerEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.at = source["at"];
	        this.kind = source["kind"];
	        this.currency = source["currency"];
	        this.amount = source["amount"];
	        this.reason = source["reason"];
	        this.refType = source["refType"];
	        this.refId = source["refId"];
	        this.priority = source["priority"];
	        this.meta = source["meta"];
	    }
	}
	export class Profile {
	    stone: number;
	    cultivation: number;
	    realm: string;
	    realmIndex: number;
	    realmProgress: number;
	    nextRealmAt: number;
	    currentStreak: number;
	    bestStreak: number;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stone = source["stone"];
	        this.cultivation = source["cultivation"];
	        this.realm = source["realm"];
	        this.realmIndex = source["realmIndex"];
	        this.realmProgress = source["realmProgress"];
	        this.nextRealmAt = source["nextRealmAt"];
	        this.currentStreak = source["currentStreak"];
	        this.bestStreak = source["bestStreak"];
	    }
	}
	export class Redemption {
	    id: number;
	    rewardId: number;
	    title: string;
	    cost: number;
	    status: string;
	    createdAt: number;
	    fulfilledAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Redemption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.rewardId = source["rewardId"];
	        this.title = source["title"];
	        this.cost = source["cost"];
	        this.status = source["status"];
	        this.createdAt = source["createdAt"];
	        this.fulfilledAt = source["fulfilledAt"];
	    }
	}
	export class Reward {
	    id: number;
	    title: string;
	    cost: number;
	    icon: string;
	    preset: boolean;
	    sortOrder: number;
	    archived: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Reward(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.cost = source["cost"];
	        this.icon = source["icon"];
	        this.preset = source["preset"];
	        this.sortOrder = source["sortOrder"];
	        this.archived = source["archived"];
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
	export class MonitorPoint {
	    ts: number;
	    gpuPercent: number;
	    dedicatedUsedBytes: number;
	    sharedUsedBytes: number;
	    powerW: number;
	    powerLimitW: number;
	    tempC: number;
	    fanPercent: number;
	    procGpuPercent: number;
	    procDedicatedBytes: number;
	    procSharedBytes: number;
	    procCpuPercent: number;
	    procMemoryBytes: number;
	    present: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MonitorPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ts = source["ts"];
	        this.gpuPercent = source["gpuPercent"];
	        this.dedicatedUsedBytes = source["dedicatedUsedBytes"];
	        this.sharedUsedBytes = source["sharedUsedBytes"];
	        this.powerW = source["powerW"];
	        this.powerLimitW = source["powerLimitW"];
	        this.tempC = source["tempC"];
	        this.fanPercent = source["fanPercent"];
	        this.procGpuPercent = source["procGpuPercent"];
	        this.procDedicatedBytes = source["procDedicatedBytes"];
	        this.procSharedBytes = source["procSharedBytes"];
	        this.procCpuPercent = source["procCpuPercent"];
	        this.procMemoryBytes = source["procMemoryBytes"];
	        this.present = source["present"];
	    }
	}
	export class MonitorState {
	    active: boolean;
	    pid: number;
	    name: string;
	    startedAt: number;
	    intervalMs: number;
	    windowSec: number;
	    pointCount: number;
	    lastSampleAt: number;
	    message: string;
	    deviceName: string;
	    dedicatedTotalBytes: number;
	    sharedTotalBytes: number;
	    totalMemoryBytes: number;
	    logicalCpus: number;
	    capabilities: Capabilities;
	
	    static createFrom(source: any = {}) {
	        return new MonitorState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.pid = source["pid"];
	        this.name = source["name"];
	        this.startedAt = source["startedAt"];
	        this.intervalMs = source["intervalMs"];
	        this.windowSec = source["windowSec"];
	        this.pointCount = source["pointCount"];
	        this.lastSampleAt = source["lastSampleAt"];
	        this.message = source["message"];
	        this.deviceName = source["deviceName"];
	        this.dedicatedTotalBytes = source["dedicatedTotalBytes"];
	        this.sharedTotalBytes = source["sharedTotalBytes"];
	        this.totalMemoryBytes = source["totalMemoryBytes"];
	        this.logicalCpus = source["logicalCpus"];
	        this.capabilities = this.convertValues(source["capabilities"], Capabilities);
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
	export class MonitorData {
	    state: MonitorState;
	    points: MonitorPoint[];
	
	    static createFrom(source: any = {}) {
	        return new MonitorData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = this.convertValues(source["state"], MonitorState);
	        this.points = this.convertValues(source["points"], MonitorPoint);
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

export namespace hardware {
	
	export class CPU {
	    model: string;
	    vendor: string;
	    physicalCores: number;
	    logicalCores: number;
	    nominalMHz: number;
	    architecture: string;
	
	    static createFrom(source: any = {}) {
	        return new CPU(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model = source["model"];
	        this.vendor = source["vendor"];
	        this.physicalCores = source["physicalCores"];
	        this.logicalCores = source["logicalCores"];
	        this.nominalMHz = source["nominalMHz"];
	        this.architecture = source["architecture"];
	    }
	}
	export class GPU {
	    name: string;
	    vendor: string;
	    dedicatedTotalBytes: number;
	    sharedTotalBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new GPU(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.vendor = source["vendor"];
	        this.dedicatedTotalBytes = source["dedicatedTotalBytes"];
	        this.sharedTotalBytes = source["sharedTotalBytes"];
	    }
	}
	export class MemoryModule {
	    slot: string;
	    bank: string;
	    manufacturer: string;
	    partNumber: string;
	    capacityBytes: number;
	    type: string;
	    typeInferred: boolean;
	    speedMTs: number;
	    configuredMTs: number;
	
	    static createFrom(source: any = {}) {
	        return new MemoryModule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.slot = source["slot"];
	        this.bank = source["bank"];
	        this.manufacturer = source["manufacturer"];
	        this.partNumber = source["partNumber"];
	        this.capacityBytes = source["capacityBytes"];
	        this.type = source["type"];
	        this.typeInferred = source["typeInferred"];
	        this.speedMTs = source["speedMTs"];
	        this.configuredMTs = source["configuredMTs"];
	    }
	}
	export class Memory {
	    totalBytes: number;
	    installedBytes: number;
	    type: string;
	    speedMTs: number;
	    slotsUsed: number;
	    slotsTotal: number;
	    modules: MemoryModule[];
	
	    static createFrom(source: any = {}) {
	        return new Memory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalBytes = source["totalBytes"];
	        this.installedBytes = source["installedBytes"];
	        this.type = source["type"];
	        this.speedMTs = source["speedMTs"];
	        this.slotsUsed = source["slotsUsed"];
	        this.slotsTotal = source["slotsTotal"];
	        this.modules = this.convertValues(source["modules"], MemoryModule);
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
	
	export class System {
	    os: string;
	    boardVendor: string;
	    boardModel: string;
	    biosVendor: string;
	    biosVersion: string;
	
	    static createFrom(source: any = {}) {
	        return new System(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.os = source["os"];
	        this.boardVendor = source["boardVendor"];
	        this.boardModel = source["boardModel"];
	        this.biosVendor = source["biosVendor"];
	        this.biosVersion = source["biosVersion"];
	    }
	}
	export class Spec {
	    available: boolean;
	    message: string;
	    cpu: CPU;
	    memory: Memory;
	    gpu: GPU;
	    system: System;
	
	    static createFrom(source: any = {}) {
	        return new Spec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.cpu = this.convertValues(source["cpu"], CPU);
	        this.memory = this.convertValues(source["memory"], Memory);
	        this.gpu = this.convertValues(source["gpu"], GPU);
	        this.system = this.convertValues(source["system"], System);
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

export namespace health {
	
	export class DynamicAdjustmentItem {
	    taskId: string;
	    taskTitle: string;
	    taskIcon: string;
	    oldRemainingSec: number;
	    addedSec: number;
	    newRemainingSec: number;
	    nextTriggerAt: string;
	    safeGapSec: number;
	
	    static createFrom(source: any = {}) {
	        return new DynamicAdjustmentItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.taskId = source["taskId"];
	        this.taskTitle = source["taskTitle"];
	        this.taskIcon = source["taskIcon"];
	        this.oldRemainingSec = source["oldRemainingSec"];
	        this.addedSec = source["addedSec"];
	        this.newRemainingSec = source["newRemainingSec"];
	        this.nextTriggerAt = source["nextTriggerAt"];
	        this.safeGapSec = source["safeGapSec"];
	    }
	}
	export class ActiveLock {
	    sessionId: string;
	    primaryTaskId: string;
	    mergedTaskIds: string[];
	    title: string;
	    desc: string;
	    icon: string;
	    totalSec: number;
	    remainingSec: number;
	    strictMode: boolean;
	    keyboardLocked: boolean;
	    waitingConfirm: boolean;
	    canSnooze: boolean;
	    snoozeBlockedHint: string;
	    snoozeMinutes: number;
	    currentSnooze: number;
	    maxSnoozeCount: number;
	    bgImageUrl: string;
	    startedAt: number;
	    plannedDynamicAdjustments: DynamicAdjustmentItem[];
	
	    static createFrom(source: any = {}) {
	        return new ActiveLock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.primaryTaskId = source["primaryTaskId"];
	        this.mergedTaskIds = source["mergedTaskIds"];
	        this.title = source["title"];
	        this.desc = source["desc"];
	        this.icon = source["icon"];
	        this.totalSec = source["totalSec"];
	        this.remainingSec = source["remainingSec"];
	        this.strictMode = source["strictMode"];
	        this.keyboardLocked = source["keyboardLocked"];
	        this.waitingConfirm = source["waitingConfirm"];
	        this.canSnooze = source["canSnooze"];
	        this.snoozeBlockedHint = source["snoozeBlockedHint"];
	        this.snoozeMinutes = source["snoozeMinutes"];
	        this.currentSnooze = source["currentSnooze"];
	        this.maxSnoozeCount = source["maxSnoozeCount"];
	        this.bgImageUrl = source["bgImageUrl"];
	        this.startedAt = source["startedAt"];
	        this.plannedDynamicAdjustments = this.convertValues(source["plannedDynamicAdjustments"], DynamicAdjustmentItem);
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
	export class Capabilities {
	    platform: string;
	    keyboardHookSupported: boolean;
	    multiMonitorSupported: boolean;
	    mediaControlSupported: boolean;
	    idleDetectionSupported: boolean;
	    sessionLockSupported: boolean;
	    nativeAudioSupported: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Capabilities(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.keyboardHookSupported = source["keyboardHookSupported"];
	        this.multiMonitorSupported = source["multiMonitorSupported"];
	        this.mediaControlSupported = source["mediaControlSupported"];
	        this.idleDetectionSupported = source["idleDetectionSupported"];
	        this.sessionLockSupported = source["sessionLockSupported"];
	        this.nativeAudioSupported = source["nativeAudioSupported"];
	    }
	}
	export class Settings {
	    strictMode: boolean;
	    allowStrictSnooze: boolean;
	    autoUnlock: boolean;
	    lockMediaMode: string;
	    maxSnoozeCount: number;
	    enableMerge: boolean;
	    mergeThresholdSec: number;
	    enableDynamicSpacing: boolean;
	    dynamicSpacingStrategy: string;
	    resetOnIdle: boolean;
	    idleThresholdSec: number;
	    soundEnabled: boolean;
	    soundPreset: string;
	    soundVolume: number;
	    customSoundPath: string;
	    lockBgImagePath: string;
	    preNotifyToast: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.strictMode = source["strictMode"];
	        this.allowStrictSnooze = source["allowStrictSnooze"];
	        this.autoUnlock = source["autoUnlock"];
	        this.lockMediaMode = source["lockMediaMode"];
	        this.maxSnoozeCount = source["maxSnoozeCount"];
	        this.enableMerge = source["enableMerge"];
	        this.mergeThresholdSec = source["mergeThresholdSec"];
	        this.enableDynamicSpacing = source["enableDynamicSpacing"];
	        this.dynamicSpacingStrategy = source["dynamicSpacingStrategy"];
	        this.resetOnIdle = source["resetOnIdle"];
	        this.idleThresholdSec = source["idleThresholdSec"];
	        this.soundEnabled = source["soundEnabled"];
	        this.soundPreset = source["soundPreset"];
	        this.soundVolume = source["soundVolume"];
	        this.customSoundPath = source["customSoundPath"];
	        this.lockBgImagePath = source["lockBgImagePath"];
	        this.preNotifyToast = source["preNotifyToast"];
	    }
	}
	export class TaskConfig {
	    id: string;
	    title: string;
	    desc: string;
	    icon: string;
	    builtin: boolean;
	    enabled: boolean;
	    scheduleType: string;
	    intervalMinutes: number;
	    dailyTimes: string[];
	    lockDurationSec: number;
	    preNotifySec: number;
	    snoozeMinutes: number;
	    autoResetOnIdle: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TaskConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.desc = source["desc"];
	        this.icon = source["icon"];
	        this.builtin = source["builtin"];
	        this.enabled = source["enabled"];
	        this.scheduleType = source["scheduleType"];
	        this.intervalMinutes = source["intervalMinutes"];
	        this.dailyTimes = source["dailyTimes"];
	        this.lockDurationSec = source["lockDurationSec"];
	        this.preNotifySec = source["preNotifySec"];
	        this.snoozeMinutes = source["snoozeMinutes"];
	        this.autoResetOnIdle = source["autoResetOnIdle"];
	    }
	}
	export class Config {
	    tasks: TaskConfig[];
	    settings: Settings;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tasks = this.convertValues(source["tasks"], TaskConfig);
	        this.settings = this.convertValues(source["settings"], Settings);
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
	export class DailyStats {
	    day: string;
	    sitBreaks: number;
	    waterCups: number;
	    eyeRests: number;
	    customRests: number;
	    totalRests: number;
	    totalSnooze: number;
	    workMinutes: number;
	
	    static createFrom(source: any = {}) {
	        return new DailyStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.day = source["day"];
	        this.sitBreaks = source["sitBreaks"];
	        this.waterCups = source["waterCups"];
	        this.eyeRests = source["eyeRests"];
	        this.customRests = source["customRests"];
	        this.totalRests = source["totalRests"];
	        this.totalSnooze = source["totalSnooze"];
	        this.workMinutes = source["workMinutes"];
	    }
	}
	export class DailyTrendPoint {
	    day: string;
	    totalRests: number;
	    workMinutes: number;
	
	    static createFrom(source: any = {}) {
	        return new DailyTrendPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.day = source["day"];
	        this.totalRests = source["totalRests"];
	        this.workMinutes = source["workMinutes"];
	    }
	}
	export class DynamicAdjustEvent {
	    triggerTaskIds: string[];
	    triggerTitle: string;
	    restDurationSec: number;
	    safeGapSec: number;
	    activeTaskCount: number;
	    adjustments: DynamicAdjustmentItem[];
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new DynamicAdjustEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.triggerTaskIds = source["triggerTaskIds"];
	        this.triggerTitle = source["triggerTitle"];
	        this.restDurationSec = source["restDurationSec"];
	        this.safeGapSec = source["safeGapSec"];
	        this.activeTaskCount = source["activeTaskCount"];
	        this.adjustments = this.convertValues(source["adjustments"], DynamicAdjustmentItem);
	        this.createdAt = source["createdAt"];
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
	
	export class DynamicScheduleState {
	    enabled: boolean;
	    active: boolean;
	    strategy: string;
	    activeTaskCount: number;
	    minIntervalSec: number;
	    safeGapSec: number;
	    adjustCountSession: number;
	    lastEvent?: DynamicAdjustEvent;
	
	    static createFrom(source: any = {}) {
	        return new DynamicScheduleState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.active = source["active"];
	        this.strategy = source["strategy"];
	        this.activeTaskCount = source["activeTaskCount"];
	        this.minIntervalSec = source["minIntervalSec"];
	        this.safeGapSec = source["safeGapSec"];
	        this.adjustCountSession = source["adjustCountSession"];
	        this.lastEvent = this.convertValues(source["lastEvent"], DynamicAdjustEvent);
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
	export class LogEntry {
	    id: number;
	    day: string;
	    taskId: string;
	    taskTitle: string;
	    taskIcon: string;
	    kind: string;
	    durationSec: number;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new LogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.day = source["day"];
	        this.taskId = source["taskId"];
	        this.taskTitle = source["taskTitle"];
	        this.taskIcon = source["taskIcon"];
	        this.kind = source["kind"];
	        this.durationSec = source["durationSec"];
	        this.createdAt = source["createdAt"];
	    }
	}
	
	export class SoundPreset {
	    id: string;
	    name: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new SoundPreset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	    }
	}
	export class TaskRuntime {
	    id: string;
	    remainingSec: number;
	    totalSec: number;
	    enabled: boolean;
	    taskPaused: boolean;
	    snoozed: boolean;
	    snoozeRemaining: number;
	    snoozeCount: number;
	    nextTriggerAt: string;
	    dynamicShiftSec: number;
	    dynamicShiftCount: number;
	    dynamicReason: string;
	    dynamicPreviewAddSec: number;
	    dynamicPreviewSource: string;
	
	    static createFrom(source: any = {}) {
	        return new TaskRuntime(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.remainingSec = source["remainingSec"];
	        this.totalSec = source["totalSec"];
	        this.enabled = source["enabled"];
	        this.taskPaused = source["taskPaused"];
	        this.snoozed = source["snoozed"];
	        this.snoozeRemaining = source["snoozeRemaining"];
	        this.snoozeCount = source["snoozeCount"];
	        this.nextTriggerAt = source["nextTriggerAt"];
	        this.dynamicShiftSec = source["dynamicShiftSec"];
	        this.dynamicShiftCount = source["dynamicShiftCount"];
	        this.dynamicReason = source["dynamicReason"];
	        this.dynamicPreviewAddSec = source["dynamicPreviewAddSec"];
	        this.dynamicPreviewSource = source["dynamicPreviewSource"];
	    }
	}
	export class Snapshot {
	    config: Config;
	    runtimes: TaskRuntime[];
	    paused: boolean;
	    systemLocked: boolean;
	    isIdle: boolean;
	    idleSeconds: number;
	    activeLock?: ActiveLock;
	    dynamicSchedule: DynamicScheduleState;
	    todayStats: DailyStats;
	    trend7Days: DailyTrendPoint[];
	    recentLogs: LogEntry[];
	    soundPresets: SoundPreset[];
	    capabilities: Capabilities;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config = this.convertValues(source["config"], Config);
	        this.runtimes = this.convertValues(source["runtimes"], TaskRuntime);
	        this.paused = source["paused"];
	        this.systemLocked = source["systemLocked"];
	        this.isIdle = source["isIdle"];
	        this.idleSeconds = source["idleSeconds"];
	        this.activeLock = this.convertValues(source["activeLock"], ActiveLock);
	        this.dynamicSchedule = this.convertValues(source["dynamicSchedule"], DynamicScheduleState);
	        this.todayStats = this.convertValues(source["todayStats"], DailyStats);
	        this.trend7Days = this.convertValues(source["trend7Days"], DailyTrendPoint);
	        this.recentLogs = this.convertValues(source["recentLogs"], LogEntry);
	        this.soundPresets = this.convertValues(source["soundPresets"], SoundPreset);
	        this.capabilities = this.convertValues(source["capabilities"], Capabilities);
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

export namespace investledger {
	
	export class Allocation {
	    assetType: string;
	    label: string;
	    balance: number;
	    ratio: number;
	
	    static createFrom(source: any = {}) {
	        return new Allocation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.assetType = source["assetType"];
	        this.label = source["label"];
	        this.balance = source["balance"];
	        this.ratio = source["ratio"];
	    }
	}
	export class Analysis {
	    sampleDays: number;
	    startDate: string;
	    endDate: string;
	    cumulativeReturn: number;
	    annualizedVolatility: number;
	    maxDrawdown: number;
	    winRate: number;
	    bestDayReturn: number;
	    bestDayDate: string;
	    worstDayReturn: number;
	    worstDayDate: string;
	    recent30Return: number;
	    currentStreak: number;
	    streakKind: string;
	    observations: string[];
	
	    static createFrom(source: any = {}) {
	        return new Analysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sampleDays = source["sampleDays"];
	        this.startDate = source["startDate"];
	        this.endDate = source["endDate"];
	        this.cumulativeReturn = source["cumulativeReturn"];
	        this.annualizedVolatility = source["annualizedVolatility"];
	        this.maxDrawdown = source["maxDrawdown"];
	        this.winRate = source["winRate"];
	        this.bestDayReturn = source["bestDayReturn"];
	        this.bestDayDate = source["bestDayDate"];
	        this.worstDayReturn = source["worstDayReturn"];
	        this.worstDayDate = source["worstDayDate"];
	        this.recent30Return = source["recent30Return"];
	        this.currentStreak = source["currentStreak"];
	        this.streakKind = source["streakKind"];
	        this.observations = source["observations"];
	    }
	}
	export class AssetLookup {
	    code: string;
	    name: string;
	    assetType: string;
	    nav: number;
	    navDate: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new AssetLookup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.assetType = source["assetType"];
	        this.nav = source["nav"];
	        this.navDate = source["navDate"];
	        this.source = source["source"];
	    }
	}
	export class DailyProfitPoint {
	    date: string;
	    profit: number;
	
	    static createFrom(source: any = {}) {
	        return new DailyProfitPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.profit = source["profit"];
	    }
	}
	export class Snapshot {
	    id: number;
	    holdingId: number;
	    date: string;
	    balance: number;
	    nav: number;
	    dailyProfit: number;
	    cumulativeProfit: number;
	    source: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.holdingId = source["holdingId"];
	        this.date = source["date"];
	        this.balance = source["balance"];
	        this.nav = source["nav"];
	        this.dailyProfit = source["dailyProfit"];
	        this.cumulativeProfit = source["cumulativeProfit"];
	        this.source = source["source"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class Summary {
	    id: number;
	    platform: string;
	    code: string;
	    name: string;
	    assetType: string;
	    assetTypeLabel: string;
	    buyDate: string;
	    principal: number;
	    shares: number;
	    shareBasis: string;
	    currentBalance: number;
	    nav: number;
	    navDate: string;
	    dailyProfit: number;
	    totalProfit: number;
	    profitRate: number;
	    annualizedRate: number;
	    holdingDays: number;
	    note: string;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.platform = source["platform"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.assetType = source["assetType"];
	        this.assetTypeLabel = source["assetTypeLabel"];
	        this.buyDate = source["buyDate"];
	        this.principal = source["principal"];
	        this.shares = source["shares"];
	        this.shareBasis = source["shareBasis"];
	        this.currentBalance = source["currentBalance"];
	        this.nav = source["nav"];
	        this.navDate = source["navDate"];
	        this.dailyProfit = source["dailyProfit"];
	        this.totalProfit = source["totalProfit"];
	        this.profitRate = source["profitRate"];
	        this.annualizedRate = source["annualizedRate"];
	        this.holdingDays = source["holdingDays"];
	        this.note = source["note"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class HistoryResult {
	    holding: Summary;
	    snapshots: Snapshot[];
	    analysis: Analysis;
	
	    static createFrom(source: any = {}) {
	        return new HistoryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.holding = this.convertValues(source["holding"], Summary);
	        this.snapshots = this.convertValues(source["snapshots"], Snapshot);
	        this.analysis = this.convertValues(source["analysis"], Analysis);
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
	export class HoldingInput {
	    platform: string;
	    code: string;
	    name: string;
	    assetType: string;
	    buyDate: string;
	    principal: number;
	    shares: number;
	    shareBasis: string;
	    currentBalance: number;
	    nav: number;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new HoldingInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.assetType = source["assetType"];
	        this.buyDate = source["buyDate"];
	        this.principal = source["principal"];
	        this.shares = source["shares"];
	        this.shareBasis = source["shareBasis"];
	        this.currentBalance = source["currentBalance"];
	        this.nav = source["nav"];
	        this.note = source["note"];
	    }
	}
	export class Totals {
	    principal: number;
	    currentBalance: number;
	    dailyProfit: number;
	    totalProfit: number;
	    profitRate: number;
	
	    static createFrom(source: any = {}) {
	        return new Totals(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.principal = source["principal"];
	        this.currentBalance = source["currentBalance"];
	        this.dailyProfit = source["dailyProfit"];
	        this.totalProfit = source["totalProfit"];
	        this.profitRate = source["profitRate"];
	    }
	}
	export class Overview {
	    holdings: Summary[];
	    totals: Totals;
	    allocation: Allocation[];
	    daily: DailyProfitPoint[];
	
	    static createFrom(source: any = {}) {
	        return new Overview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.holdings = this.convertValues(source["holdings"], Summary);
	        this.totals = this.convertValues(source["totals"], Totals);
	        this.allocation = this.convertValues(source["allocation"], Allocation);
	        this.daily = this.convertValues(source["daily"], DailyProfitPoint);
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
	export class RefreshResult {
	    updated: number;
	    skipped: number;
	    latestDate: string;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new RefreshResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.updated = source["updated"];
	        this.skipped = source["skipped"];
	        this.latestDate = source["latestDate"];
	        this.errors = source["errors"];
	    }
	}
	export class Report {
	    id: number;
	    holdingId: number;
	    kind: string;
	    title: string;
	    content: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.holdingId = source["holdingId"];
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.content = source["content"];
	        this.createdAt = source["createdAt"];
	    }
	}
	
	export class SnapshotInput {
	    date: string;
	    balance: number;
	    nav: number;
	
	    static createFrom(source: any = {}) {
	        return new SnapshotInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.balance = source["balance"];
	        this.nav = source["nav"];
	    }
	}
	export class StockBoardCount {
	    key: string;
	    name: string;
	    exchange: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new StockBoardCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.exchange = source["exchange"];
	        this.count = source["count"];
	    }
	}
	export class StockExchangeCount {
	    key: string;
	    name: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new StockExchangeCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.count = source["count"];
	    }
	}
	export class StockHoldingPrefill {
	    code: string;
	    name: string;
	    assetType: string;
	    nav: number;
	
	    static createFrom(source: any = {}) {
	        return new StockHoldingPrefill(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.assetType = source["assetType"];
	        this.nav = source["nav"];
	    }
	}
	export class StockIndustryGroup {
	    name: string;
	    count: number;
	    avgChange: number;
	    marketCap: number;
	
	    static createFrom(source: any = {}) {
	        return new StockIndustryGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.count = source["count"];
	        this.avgChange = source["avgChange"];
	        this.marketCap = source["marketCap"];
	    }
	}
	export class StockRow {
	    code: string;
	    name: string;
	    exchange: string;
	    board: string;
	    secId: string;
	    price: number;
	    changePct: number;
	    fetchedAt: number;
	    industry: string;
	    marketCap: number;
	    pe: number;
	    pb: number;
	    amount: number;
	    turnover: number;
	    listedAt: number;
	    watched: boolean;
	    inPortfolio: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StockRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.exchange = source["exchange"];
	        this.board = source["board"];
	        this.secId = source["secId"];
	        this.price = source["price"];
	        this.changePct = source["changePct"];
	        this.fetchedAt = source["fetchedAt"];
	        this.industry = source["industry"];
	        this.marketCap = source["marketCap"];
	        this.pe = source["pe"];
	        this.pb = source["pb"];
	        this.amount = source["amount"];
	        this.turnover = source["turnover"];
	        this.listedAt = source["listedAt"];
	        this.watched = source["watched"];
	        this.inPortfolio = source["inPortfolio"];
	    }
	}
	export class StockMarketListResult {
	    rows: StockRow[];
	    total: number;
	    page: number;
	    pageSize: number;
	    fetchedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new StockMarketListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rows = this.convertValues(source["rows"], StockRow);
	        this.total = source["total"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.fetchedAt = source["fetchedAt"];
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
	export class StockMarketOverview {
	    total: number;
	    fetchedAt: number;
	    hasCache: boolean;
	    exchanges: StockExchangeCount[];
	    boards: StockBoardCount[];
	
	    static createFrom(source: any = {}) {
	        return new StockMarketOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.fetchedAt = source["fetchedAt"];
	        this.hasCache = source["hasCache"];
	        this.exchanges = this.convertValues(source["exchanges"], StockExchangeCount);
	        this.boards = this.convertValues(source["boards"], StockBoardCount);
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
	export class StockMarketRefreshResult {
	    total: number;
	    fetchedAt: number;
	    boards: StockBoardCount[];
	    source: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new StockMarketRefreshResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.fetchedAt = source["fetchedAt"];
	        this.boards = this.convertValues(source["boards"], StockBoardCount);
	        this.source = source["source"];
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

export namespace modules {
	
	export class Config {
	    todo: boolean;
	    invest: boolean;
	    music: boolean;
	    notes: boolean;
	    trendshift: boolean;
	    ainews: boolean;
	    health: boolean;
	    tools: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.todo = source["todo"];
	        this.invest = source["invest"];
	        this.music = source["music"];
	        this.notes = source["notes"];
	        this.trendshift = source["trendshift"];
	        this.ainews = source["ainews"];
	        this.health = source["health"];
	        this.tools = source["tools"];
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

}

export namespace note {
	
	export class Note {
	    id: number;
	    title: string;
	    body: string;
	    tags: string[];
	    createdAt: number;
	    updatedAt: number;
	    deletedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Note(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.body = source["body"];
	        this.tags = source["tags"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.deletedAt = source["deletedAt"];
	    }
	}
	export class Summary {
	    id: number;
	    title: string;
	    tags: string[];
	    excerpt: string;
	    createdAt: number;
	    updatedAt: number;
	    deletedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.tags = source["tags"];
	        this.excerpt = source["excerpt"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.deletedAt = source["deletedAt"];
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

export namespace processes {
	
	export class ProcessDetail {
	    pid: number;
	    name: string;
	    executablePath: string;
	    parentPid: number;
	    threadCount: number;
	    startedAt: string;
	    cpuPercent: number;
	    memoryBytes: number;
	    privateBytes: number;
	    gpuPercent: number;
	    dedicatedUsedBytes: number;
	    sharedUsedBytes: number;
	    restricted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProcessDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.name = source["name"];
	        this.executablePath = source["executablePath"];
	        this.parentPid = source["parentPid"];
	        this.threadCount = source["threadCount"];
	        this.startedAt = source["startedAt"];
	        this.cpuPercent = source["cpuPercent"];
	        this.memoryBytes = source["memoryBytes"];
	        this.privateBytes = source["privateBytes"];
	        this.gpuPercent = source["gpuPercent"];
	        this.dedicatedUsedBytes = source["dedicatedUsedBytes"];
	        this.sharedUsedBytes = source["sharedUsedBytes"];
	        this.restricted = source["restricted"];
	    }
	}
	export class AppRow {
	    key: string;
	    name: string;
	    executable: string;
	    nameZh: string;
	    nameEn: string;
	    processCount: number;
	    cpuPercent: number;
	    memoryBytes: number;
	    privateBytes: number;
	    memoryPercent: number;
	    dedicatedUsedBytes: number;
	    sharedUsedBytes: number;
	    vramPercent: number;
	    gpuPercent: number;
	    threadCount: number;
	    processes: ProcessDetail[];
	    protectedReason: string;
	
	    static createFrom(source: any = {}) {
	        return new AppRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.executable = source["executable"];
	        this.nameZh = source["nameZh"];
	        this.nameEn = source["nameEn"];
	        this.processCount = source["processCount"];
	        this.cpuPercent = source["cpuPercent"];
	        this.memoryBytes = source["memoryBytes"];
	        this.privateBytes = source["privateBytes"];
	        this.memoryPercent = source["memoryPercent"];
	        this.dedicatedUsedBytes = source["dedicatedUsedBytes"];
	        this.sharedUsedBytes = source["sharedUsedBytes"];
	        this.vramPercent = source["vramPercent"];
	        this.gpuPercent = source["gpuPercent"];
	        this.threadCount = source["threadCount"];
	        this.processes = this.convertValues(source["processes"], ProcessDetail);
	        this.protectedReason = source["protectedReason"];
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
	export class Host {
	    totalMemoryBytes: number;
	    logicalCpus: number;
	    gpuName: string;
	    gpuAvailable: boolean;
	    dedicatedTotalBytes: number;
	    sharedTotalBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new Host(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalMemoryBytes = source["totalMemoryBytes"];
	        this.logicalCpus = source["logicalCpus"];
	        this.gpuName = source["gpuName"];
	        this.gpuAvailable = source["gpuAvailable"];
	        this.dedicatedTotalBytes = source["dedicatedTotalBytes"];
	        this.sharedTotalBytes = source["sharedTotalBytes"];
	    }
	}
	export class MonitorPoint {
	    ts: number;
	    cpuPercent: number;
	    memoryBytes: number;
	    dedicatedUsedBytes: number;
	    totalCpuPercent: number;
	    totalMemoryBytes: number;
	    totalDedicatedBytes: number;
	    present: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MonitorPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ts = source["ts"];
	        this.cpuPercent = source["cpuPercent"];
	        this.memoryBytes = source["memoryBytes"];
	        this.dedicatedUsedBytes = source["dedicatedUsedBytes"];
	        this.totalCpuPercent = source["totalCpuPercent"];
	        this.totalMemoryBytes = source["totalMemoryBytes"];
	        this.totalDedicatedBytes = source["totalDedicatedBytes"];
	        this.present = source["present"];
	    }
	}
	export class MonitorState {
	    active: boolean;
	    key: string;
	    name: string;
	    startedAt: number;
	    intervalMs: number;
	    windowSec: number;
	    pointCount: number;
	    lastSampleAt: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new MonitorState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.key = source["key"];
	        this.name = source["name"];
	        this.startedAt = source["startedAt"];
	        this.intervalMs = source["intervalMs"];
	        this.windowSec = source["windowSec"];
	        this.pointCount = source["pointCount"];
	        this.lastSampleAt = source["lastSampleAt"];
	        this.message = source["message"];
	    }
	}
	export class MonitorData {
	    state: MonitorState;
	    points: MonitorPoint[];
	
	    static createFrom(source: any = {}) {
	        return new MonitorData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = this.convertValues(source["state"], MonitorState);
	        this.points = this.convertValues(source["points"], MonitorPoint);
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
	
	
	
	export class Totals {
	    processCount: number;
	    appCount: number;
	    cpuPercent: number;
	    memoryBytes: number;
	    memoryPercent: number;
	    dedicatedUsedBytes: number;
	    vramPercent: number;
	
	    static createFrom(source: any = {}) {
	        return new Totals(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.processCount = source["processCount"];
	        this.appCount = source["appCount"];
	        this.cpuPercent = source["cpuPercent"];
	        this.memoryBytes = source["memoryBytes"];
	        this.memoryPercent = source["memoryPercent"];
	        this.dedicatedUsedBytes = source["dedicatedUsedBytes"];
	        this.vramPercent = source["vramPercent"];
	    }
	}
	export class Snapshot {
	    generatedAt: string;
	    host: Host;
	    totals: Totals;
	    apps: AppRow[];
	    available: boolean;
	    message: string;
	    warming: boolean;
	    elapsedMs: number;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.generatedAt = source["generatedAt"];
	        this.host = this.convertValues(source["host"], Host);
	        this.totals = this.convertValues(source["totals"], Totals);
	        this.apps = this.convertValues(source["apps"], AppRow);
	        this.available = source["available"];
	        this.message = source["message"];
	        this.warming = source["warming"];
	        this.elapsedMs = source["elapsedMs"];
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
	export class TerminateItem {
	    pid: number;
	    name: string;
	    parentPid: number;
	    depth: number;
	    status: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new TerminateItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.name = source["name"];
	        this.parentPid = source["parentPid"];
	        this.depth = source["depth"];
	        this.status = source["status"];
	        this.message = source["message"];
	    }
	}
	export class TerminateResult {
	    key: string;
	    name: string;
	    requested: number;
	    killed: number;
	    skipped: number;
	    failed: number;
	    gone: number;
	    items: TerminateItem[];
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new TerminateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.requested = source["requested"];
	        this.killed = source["killed"];
	        this.skipped = source["skipped"];
	        this.failed = source["failed"];
	        this.gone = source["gone"];
	        this.items = this.convertValues(source["items"], TerminateItem);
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

export namespace stockmarket {
	
	export class AIDecisionCard {
	    score: number;
	    rating: string;
	    trend: string;
	    valuationLevel: string;
	    riskLevel: string;
	    supportLevels: number[];
	    resistanceLevels: number[];
	    oneLineThesis: string;
	    catalysts: string[];
	    risks: string[];
	
	    static createFrom(source: any = {}) {
	        return new AIDecisionCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.score = source["score"];
	        this.rating = source["rating"];
	        this.trend = source["trend"];
	        this.valuationLevel = source["valuationLevel"];
	        this.riskLevel = source["riskLevel"];
	        this.supportLevels = source["supportLevels"];
	        this.resistanceLevels = source["resistanceLevels"];
	        this.oneLineThesis = source["oneLineThesis"];
	        this.catalysts = source["catalysts"];
	        this.risks = source["risks"];
	    }
	}
	export class BarometerHistoryPoint {
	    tradeDate: string;
	    sentiment: number;
	    shChangePct: number;
	    totalAmount: number;
	    upCount: number;
	    downCount: number;
	    upDownRatio: number;
	    ztCount: number;
	    dtCount: number;
	    leadSectors: string[];
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new BarometerHistoryPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tradeDate = source["tradeDate"];
	        this.sentiment = source["sentiment"];
	        this.shChangePct = source["shChangePct"];
	        this.totalAmount = source["totalAmount"];
	        this.upCount = source["upCount"];
	        this.downCount = source["downCount"];
	        this.upDownRatio = source["upDownRatio"];
	        this.ztCount = source["ztCount"];
	        this.dtCount = source["dtCount"];
	        this.leadSectors = source["leadSectors"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class CapitalFlowDay {
	    date: string;
	    mainNet: number;
	    superLargeNet: number;
	    largeNet: number;
	    mediumNet: number;
	    smallNet: number;
	    mainRatio: number;
	
	    static createFrom(source: any = {}) {
	        return new CapitalFlowDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.mainNet = source["mainNet"];
	        this.superLargeNet = source["superLargeNet"];
	        this.largeNet = source["largeNet"];
	        this.mediumNet = source["mediumNet"];
	        this.smallNet = source["smallNet"];
	        this.mainRatio = source["mainRatio"];
	    }
	}
	export class DistributionBucket {
	    key: string;
	    label: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new DistributionBucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.count = source["count"];
	    }
	}
	export class FinancialPeriod {
	    reportDate: string;
	    reportName: string;
	    reportType: string;
	    revenue: number;
	    revenueYoY: number;
	    netProfit: number;
	    netProfitYoY: number;
	    deductNetProfit: number;
	    deductNetProfitYoY: number;
	    roe: number;
	    roic: number;
	    grossMargin: number;
	    netMargin: number;
	    debtRatio: number;
	    currentRatio: number;
	    eps: number;
	    bps: number;
	    ocfPerShare: number;
	    cashProfitRatio: number;
	
	    static createFrom(source: any = {}) {
	        return new FinancialPeriod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reportDate = source["reportDate"];
	        this.reportName = source["reportName"];
	        this.reportType = source["reportType"];
	        this.revenue = source["revenue"];
	        this.revenueYoY = source["revenueYoY"];
	        this.netProfit = source["netProfit"];
	        this.netProfitYoY = source["netProfitYoY"];
	        this.deductNetProfit = source["deductNetProfit"];
	        this.deductNetProfitYoY = source["deductNetProfitYoY"];
	        this.roe = source["roe"];
	        this.roic = source["roic"];
	        this.grossMargin = source["grossMargin"];
	        this.netMargin = source["netMargin"];
	        this.debtRatio = source["debtRatio"];
	        this.currentRatio = source["currentRatio"];
	        this.eps = source["eps"];
	        this.bps = source["bps"];
	        this.ocfPerShare = source["ocfPerShare"];
	        this.cashProfitRatio = source["cashProfitRatio"];
	    }
	}
	export class IndexQuote {
	    code: string;
	    symbol: string;
	    name: string;
	    region: string;
	    price: number;
	    prevClose: number;
	    change: number;
	    changePct: number;
	    amount: number;
	    amplitude: number;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new IndexQuote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.symbol = source["symbol"];
	        this.name = source["name"];
	        this.region = source["region"];
	        this.price = source["price"];
	        this.prevClose = source["prevClose"];
	        this.change = source["change"];
	        this.changePct = source["changePct"];
	        this.amount = source["amount"];
	        this.amplitude = source["amplitude"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class KLineBar {
	    date: string;
	    open: number;
	    close: number;
	    high: number;
	    low: number;
	    volume: number;
	    amount: number;
	    amplitude: number;
	    changePct: number;
	    turnover: number;
	
	    static createFrom(source: any = {}) {
	        return new KLineBar(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.open = source["open"];
	        this.close = source["close"];
	        this.high = source["high"];
	        this.low = source["low"];
	        this.volume = source["volume"];
	        this.amount = source["amount"];
	        this.amplitude = source["amplitude"];
	        this.changePct = source["changePct"];
	        this.turnover = source["turnover"];
	    }
	}
	export class KLineIndicatorSeries {
	    ma5: number[];
	    ma10: number[];
	    ma20: number[];
	    ma60: number[];
	    dif: number[];
	    dea: number[];
	    macdHist: number[];
	    rsi14: number[];
	    bollUpper: number[];
	    bollMid: number[];
	    bollLower: number[];
	
	    static createFrom(source: any = {}) {
	        return new KLineIndicatorSeries(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ma5 = source["ma5"];
	        this.ma10 = source["ma10"];
	        this.ma20 = source["ma20"];
	        this.ma60 = source["ma60"];
	        this.dif = source["dif"];
	        this.dea = source["dea"];
	        this.macdHist = source["macdHist"];
	        this.rsi14 = source["rsi14"];
	        this.bollUpper = source["bollUpper"];
	        this.bollMid = source["bollMid"];
	        this.bollLower = source["bollLower"];
	    }
	}
	export class LimitUpStock {
	    code: string;
	    name: string;
	    industry: string;
	    price: number;
	    changePct: number;
	    continuousDays: number;
	    openCount: number;
	    firstSealTime: string;
	    sealAmount: number;
	    turnover: number;
	    amount: number;
	
	    static createFrom(source: any = {}) {
	        return new LimitUpStock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.industry = source["industry"];
	        this.price = source["price"];
	        this.changePct = source["changePct"];
	        this.continuousDays = source["continuousDays"];
	        this.openCount = source["openCount"];
	        this.firstSealTime = source["firstSealTime"];
	        this.sealAmount = source["sealAmount"];
	        this.turnover = source["turnover"];
	        this.amount = source["amount"];
	    }
	}
	export class SectorItem {
	    code: string;
	    name: string;
	    type: string;
	    stockCount: number;
	    changePct: number;
	    amount: number;
	    turnover: number;
	    netInflow: number;
	    netInflowRatio: number;
	    leadCode: string;
	    leadName: string;
	    leadChangePct: number;
	
	    static createFrom(source: any = {}) {
	        return new SectorItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.stockCount = source["stockCount"];
	        this.changePct = source["changePct"];
	        this.amount = source["amount"];
	        this.turnover = source["turnover"];
	        this.netInflow = source["netInflow"];
	        this.netInflowRatio = source["netInflowRatio"];
	        this.leadCode = source["leadCode"];
	        this.leadName = source["leadName"];
	        this.leadChangePct = source["leadChangePct"];
	    }
	}
	export class SentimentFactor {
	    key: string;
	    label: string;
	    score: number;
	    weight: number;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new SentimentFactor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.score = source["score"];
	        this.weight = source["weight"];
	        this.detail = source["detail"];
	    }
	}
	export class SentimentScore {
	    score: number;
	    level: string;
	    levelKey: string;
	    summary: string;
	    factors: SentimentFactor[];
	
	    static createFrom(source: any = {}) {
	        return new SentimentScore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.score = source["score"];
	        this.level = source["level"];
	        this.levelKey = source["levelKey"];
	        this.summary = source["summary"];
	        this.factors = this.convertValues(source["factors"], SentimentFactor);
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
	export class MarketBreadth {
	    activeCount: number;
	    upCount: number;
	    downCount: number;
	    flatCount: number;
	    ztCount: number;
	    dtCount: number;
	    zbCount: number;
	    zbRate: number;
	    poolDate: string;
	    distribution: DistributionBucket[];
	    totalAmount: number;
	    prevTotalAmount: number;
	    amountDeltaRatio: number;
	    mainNetInflow: number;
	    marketFlows: CapitalFlowDay[];
	
	    static createFrom(source: any = {}) {
	        return new MarketBreadth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.activeCount = source["activeCount"];
	        this.upCount = source["upCount"];
	        this.downCount = source["downCount"];
	        this.flatCount = source["flatCount"];
	        this.ztCount = source["ztCount"];
	        this.dtCount = source["dtCount"];
	        this.zbCount = source["zbCount"];
	        this.zbRate = source["zbRate"];
	        this.poolDate = source["poolDate"];
	        this.distribution = this.convertValues(source["distribution"], DistributionBucket);
	        this.totalAmount = source["totalAmount"];
	        this.prevTotalAmount = source["prevTotalAmount"];
	        this.amountDeltaRatio = source["amountDeltaRatio"];
	        this.mainNetInflow = source["mainNetInflow"];
	        this.marketFlows = this.convertValues(source["marketFlows"], CapitalFlowDay);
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
	export class MarketBarometer {
	    tradeDate: string;
	    indices: IndexQuote[];
	    globalIndices: IndexQuote[];
	    breadth: MarketBreadth;
	    sentiment: SentimentScore;
	    limitUpLadder: LimitUpStock[];
	    leadIndustries: SectorItem[];
	    lagIndustries: SectorItem[];
	    leadConcepts: SectorItem[];
	    topInflowSectors: SectorItem[];
	    history: BarometerHistoryPoint[];
	    isTradingSession: boolean;
	    fetchedAt: number;
	    sources: string[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new MarketBarometer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tradeDate = source["tradeDate"];
	        this.indices = this.convertValues(source["indices"], IndexQuote);
	        this.globalIndices = this.convertValues(source["globalIndices"], IndexQuote);
	        this.breadth = this.convertValues(source["breadth"], MarketBreadth);
	        this.sentiment = this.convertValues(source["sentiment"], SentimentScore);
	        this.limitUpLadder = this.convertValues(source["limitUpLadder"], LimitUpStock);
	        this.leadIndustries = this.convertValues(source["leadIndustries"], SectorItem);
	        this.lagIndustries = this.convertValues(source["lagIndustries"], SectorItem);
	        this.leadConcepts = this.convertValues(source["leadConcepts"], SectorItem);
	        this.topInflowSectors = this.convertValues(source["topInflowSectors"], SectorItem);
	        this.history = this.convertValues(source["history"], BarometerHistoryPoint);
	        this.isTradingSession = source["isTradingSession"];
	        this.fetchedAt = source["fetchedAt"];
	        this.sources = source["sources"];
	        this.warnings = source["warnings"];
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
	
	export class NewsStockRef {
	    code: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new NewsStockRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	    }
	}
	export class NewsItem {
	    id: string;
	    source: string;
	    publishedAt: number;
	    timeText: string;
	    title: string;
	    summary: string;
	    importance: string;
	    category: string;
	    relatedSectors: string[];
	    relatedStocks: NewsStockRef[];
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new NewsItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.source = source["source"];
	        this.publishedAt = source["publishedAt"];
	        this.timeText = source["timeText"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.importance = source["importance"];
	        this.category = source["category"];
	        this.relatedSectors = source["relatedSectors"];
	        this.relatedStocks = this.convertValues(source["relatedStocks"], NewsStockRef);
	        this.url = source["url"];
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
	export class NewsFeedResult {
	    items: NewsItem[];
	    total: number;
	    fetchedAt: number;
	    sources: string[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new NewsFeedResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], NewsItem);
	        this.total = source["total"];
	        this.fetchedAt = source["fetchedAt"];
	        this.sources = source["sources"];
	        this.warnings = source["warnings"];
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
	
	
	export class PolicyImpactItem {
	    event: string;
	    direction: string;
	    sector: string;
	    logic: string;
	    stocks: NewsStockRef[];
	    sustainability: string;
	
	    static createFrom(source: any = {}) {
	        return new PolicyImpactItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.event = source["event"];
	        this.direction = source["direction"];
	        this.sector = source["sector"];
	        this.logic = source["logic"];
	        this.stocks = this.convertValues(source["stocks"], NewsStockRef);
	        this.sustainability = source["sustainability"];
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
	export class PolicyDigest {
	    id: number;
	    kind: string;
	    title: string;
	    sourceRef: string;
	    impacts: PolicyImpactItem[];
	    content: string;
	    modelName: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new PolicyDigest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.sourceRef = source["sourceRef"];
	        this.impacts = this.convertValues(source["impacts"], PolicyImpactItem);
	        this.content = source["content"];
	        this.modelName = source["modelName"];
	        this.createdAt = source["createdAt"];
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
	
	
	export class SectorOverview {
	    industries: SectorItem[];
	    concepts: SectorItem[];
	    fetchedAt: number;
	    sources: string[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new SectorOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.industries = this.convertValues(source["industries"], SectorItem);
	        this.concepts = this.convertValues(source["concepts"], SectorItem);
	        this.fetchedAt = source["fetchedAt"];
	        this.sources = source["sources"];
	        this.warnings = source["warnings"];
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
	
	
	export class StockAIAnalysis {
	    id: number;
	    code: string;
	    name: string;
	    mode: string;
	    modelName: string;
	    focus: string;
	    priceAtAnalysis: number;
	    changeAtAnalysis: number;
	    peAtAnalysis: number;
	    pbAtAnalysis: number;
	    sentimentAtTime: number;
	    decision: AIDecisionCard;
	    content: string;
	    debateLog: string;
	    createdAt: number;
	    currentPrice: number;
	    returnSincePct: number;
	    hasLiveReturn: boolean;
	    followupCount: number;
	
	    static createFrom(source: any = {}) {
	        return new StockAIAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.mode = source["mode"];
	        this.modelName = source["modelName"];
	        this.focus = source["focus"];
	        this.priceAtAnalysis = source["priceAtAnalysis"];
	        this.changeAtAnalysis = source["changeAtAnalysis"];
	        this.peAtAnalysis = source["peAtAnalysis"];
	        this.pbAtAnalysis = source["pbAtAnalysis"];
	        this.sentimentAtTime = source["sentimentAtTime"];
	        this.decision = this.convertValues(source["decision"], AIDecisionCard);
	        this.content = source["content"];
	        this.debateLog = source["debateLog"];
	        this.createdAt = source["createdAt"];
	        this.currentPrice = source["currentPrice"];
	        this.returnSincePct = source["returnSincePct"];
	        this.hasLiveReturn = source["hasLiveReturn"];
	        this.followupCount = source["followupCount"];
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
	export class StockAIFollowup {
	    id: number;
	    analysisId: number;
	    role: string;
	    content: string;
	    modelName: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new StockAIFollowup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.analysisId = source["analysisId"];
	        this.role = source["role"];
	        this.content = source["content"];
	        this.modelName = source["modelName"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class StockAIAnalysisDetail {
	    analysis: StockAIAnalysis;
	    followups: StockAIFollowup[];
	
	    static createFrom(source: any = {}) {
	        return new StockAIAnalysisDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.analysis = this.convertValues(source["analysis"], StockAIAnalysis);
	        this.followups = this.convertValues(source["followups"], StockAIFollowup);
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
	
	export class StockNewsItem {
	    id: string;
	    title: string;
	    summary: string;
	    date: string;
	    source: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new StockNewsItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.date = source["date"];
	        this.source = source["source"];
	        this.url = source["url"];
	    }
	}
	export class StockNoticeItem {
	    id: string;
	    title: string;
	    date: string;
	    category: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new StockNoticeItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.date = source["date"];
	        this.category = source["category"];
	        this.url = source["url"];
	    }
	}
	export class ValuationPoint {
	    date: string;
	    pe: number;
	    pb: number;
	
	    static createFrom(source: any = {}) {
	        return new ValuationPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.pe = source["pe"];
	        this.pb = source["pb"];
	    }
	}
	export class ValuationLevel {
	    peTtm: number;
	    pbMrq: number;
	    pePct1Y: number;
	    pePct3Y: number;
	    pePct5Y: number;
	    pbPct1Y: number;
	    pbPct3Y: number;
	    pbPct5Y: number;
	    peMedian: number;
	    peMin: number;
	    peMax: number;
	    pbMedian: number;
	    pbMin: number;
	    pbMax: number;
	    peLevel: string;
	    pbLevel: string;
	    level: string;
	    industryName: string;
	    industryPeMedian: number;
	    industryPbMedian: number;
	    industryPeerCount: number;
	    sampleDays: number;
	    history: ValuationPoint[];
	
	    static createFrom(source: any = {}) {
	        return new ValuationLevel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.peTtm = source["peTtm"];
	        this.pbMrq = source["pbMrq"];
	        this.pePct1Y = source["pePct1Y"];
	        this.pePct3Y = source["pePct3Y"];
	        this.pePct5Y = source["pePct5Y"];
	        this.pbPct1Y = source["pbPct1Y"];
	        this.pbPct3Y = source["pbPct3Y"];
	        this.pbPct5Y = source["pbPct5Y"];
	        this.peMedian = source["peMedian"];
	        this.peMin = source["peMin"];
	        this.peMax = source["peMax"];
	        this.pbMedian = source["pbMedian"];
	        this.pbMin = source["pbMin"];
	        this.pbMax = source["pbMax"];
	        this.peLevel = source["peLevel"];
	        this.pbLevel = source["pbLevel"];
	        this.level = source["level"];
	        this.industryName = source["industryName"];
	        this.industryPeMedian = source["industryPeMedian"];
	        this.industryPbMedian = source["industryPbMedian"];
	        this.industryPeerCount = source["industryPeerCount"];
	        this.sampleDays = source["sampleDays"];
	        this.history = this.convertValues(source["history"], ValuationPoint);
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
	export class TechnicalSnapshot {
	    ma5: number;
	    ma10: number;
	    ma20: number;
	    ma60: number;
	    maAlignment: string;
	    macdDif: number;
	    macdDea: number;
	    macdHist: number;
	    macdSignal: string;
	    rsi14: number;
	    rsiState: string;
	    bollUpper: number;
	    bollMid: number;
	    bollLower: number;
	    bollPosition: number;
	    volumeRatio: number;
	    volatility20d: number;
	    volatility60d: number;
	    maxDrawdown1Y: number;
	    maxDrawdownStart: string;
	    maxDrawdownEnd: string;
	    high52w: number;
	    low52w: number;
	    price52wPct: number;
	    return1M: number;
	    return3M: number;
	    return6M: number;
	    return1Y: number;
	    excess1M: number;
	    excess3M: number;
	    excess6M: number;
	    excess1Y: number;
	    beta: number;
	    signals: string[];
	    series: KLineIndicatorSeries;
	
	    static createFrom(source: any = {}) {
	        return new TechnicalSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ma5 = source["ma5"];
	        this.ma10 = source["ma10"];
	        this.ma20 = source["ma20"];
	        this.ma60 = source["ma60"];
	        this.maAlignment = source["maAlignment"];
	        this.macdDif = source["macdDif"];
	        this.macdDea = source["macdDea"];
	        this.macdHist = source["macdHist"];
	        this.macdSignal = source["macdSignal"];
	        this.rsi14 = source["rsi14"];
	        this.rsiState = source["rsiState"];
	        this.bollUpper = source["bollUpper"];
	        this.bollMid = source["bollMid"];
	        this.bollLower = source["bollLower"];
	        this.bollPosition = source["bollPosition"];
	        this.volumeRatio = source["volumeRatio"];
	        this.volatility20d = source["volatility20d"];
	        this.volatility60d = source["volatility60d"];
	        this.maxDrawdown1Y = source["maxDrawdown1Y"];
	        this.maxDrawdownStart = source["maxDrawdownStart"];
	        this.maxDrawdownEnd = source["maxDrawdownEnd"];
	        this.high52w = source["high52w"];
	        this.low52w = source["low52w"];
	        this.price52wPct = source["price52wPct"];
	        this.return1M = source["return1M"];
	        this.return3M = source["return3M"];
	        this.return6M = source["return6M"];
	        this.return1Y = source["return1Y"];
	        this.excess1M = source["excess1M"];
	        this.excess3M = source["excess3M"];
	        this.excess6M = source["excess6M"];
	        this.excess1Y = source["excess1Y"];
	        this.beta = source["beta"];
	        this.signals = source["signals"];
	        this.series = this.convertValues(source["series"], KLineIndicatorSeries);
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
	export class StockRealtimeQuote {
	    code: string;
	    name: string;
	    exchange: string;
	    board: string;
	    secId: string;
	    industry: string;
	    price: number;
	    prevClose: number;
	    open: number;
	    high: number;
	    low: number;
	    change: number;
	    changePct: number;
	    volume: number;
	    amount: number;
	    turnover: number;
	    volumeRatio: number;
	    amplitude: number;
	    pe: number;
	    pb: number;
	    marketCap: number;
	    floatCap: number;
	    limitUp: number;
	    limitDown: number;
	    high52w: number;
	    low52w: number;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new StockRealtimeQuote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.exchange = source["exchange"];
	        this.board = source["board"];
	        this.secId = source["secId"];
	        this.industry = source["industry"];
	        this.price = source["price"];
	        this.prevClose = source["prevClose"];
	        this.open = source["open"];
	        this.high = source["high"];
	        this.low = source["low"];
	        this.change = source["change"];
	        this.changePct = source["changePct"];
	        this.volume = source["volume"];
	        this.amount = source["amount"];
	        this.turnover = source["turnover"];
	        this.volumeRatio = source["volumeRatio"];
	        this.amplitude = source["amplitude"];
	        this.pe = source["pe"];
	        this.pb = source["pb"];
	        this.marketCap = source["marketCap"];
	        this.floatCap = source["floatCap"];
	        this.limitUp = source["limitUp"];
	        this.limitDown = source["limitDown"];
	        this.high52w = source["high52w"];
	        this.low52w = source["low52w"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class StockDeepProfile {
	    code: string;
	    name: string;
	    industry: string;
	    period: string;
	    quote: StockRealtimeQuote;
	    concepts: string[];
	    inPortfolio: boolean;
	    holdingId: number;
	    watched: boolean;
	    kline: KLineBar[];
	    technical: TechnicalSnapshot;
	    valuation: ValuationLevel;
	    financials: FinancialPeriod[];
	    capitalFlow: CapitalFlowDay[];
	    notices: StockNoticeItem[];
	    news: StockNewsItem[];
	    fetchedAt: number;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new StockDeepProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.industry = source["industry"];
	        this.period = source["period"];
	        this.quote = this.convertValues(source["quote"], StockRealtimeQuote);
	        this.concepts = source["concepts"];
	        this.inPortfolio = source["inPortfolio"];
	        this.holdingId = source["holdingId"];
	        this.watched = source["watched"];
	        this.kline = this.convertValues(source["kline"], KLineBar);
	        this.technical = this.convertValues(source["technical"], TechnicalSnapshot);
	        this.valuation = this.convertValues(source["valuation"], ValuationLevel);
	        this.financials = this.convertValues(source["financials"], FinancialPeriod);
	        this.capitalFlow = this.convertValues(source["capitalFlow"], CapitalFlowDay);
	        this.notices = this.convertValues(source["notices"], StockNoticeItem);
	        this.news = this.convertValues(source["news"], StockNewsItem);
	        this.fetchedAt = source["fetchedAt"];
	        this.warnings = source["warnings"];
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

export namespace todo {
	
	export class AgeBucket {
	    label: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new AgeBucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.count = source["count"];
	    }
	}
	export class DailyCount {
	    date: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new DailyCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.count = source["count"];
	    }
	}
	export class DueBucket {
	    key: string;
	    label: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new DueBucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.count = source["count"];
	    }
	}
	export class HeatCell {
	    date: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new HeatCell(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.count = source["count"];
	    }
	}
	export class PriorityBucket {
	    priority: number;
	    total: number;
	    done: number;
	    todo: number;
	
	    static createFrom(source: any = {}) {
	        return new PriorityBucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.priority = source["priority"];
	        this.total = source["total"];
	        this.done = source["done"];
	        this.todo = source["todo"];
	    }
	}
	export class ReorderItem {
	    id: number;
	    parent_id: number;
	    order_no: number;
	
	    static createFrom(source: any = {}) {
	        return new ReorderItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parent_id = source["parent_id"];
	        this.order_no = source["order_no"];
	    }
	}
	export class Stats {
	    total: number;
	    done: number;
	    unfinished: number;
	    dropped: number;
	    frozen: number;
	    failed: number;
	    running: number;
	    completedYesterday: number;
	    createdYesterday: number;
	    completedLast7Days: number;
	    completedPrev7Days: number;
	    createdLast7Days: number;
	    unfinishedByAge: AgeBucket[];
	    unfinishedWithin3d: number;
	    unfinishedWithin7d: number;
	    unfinishedWithin30d: number;
	    avgAgeDays: number;
	    dailyCompleted: DailyCount[];
	    dailyCreated: DailyCount[];
	    heatmap: HeatCell[];
	    heatStart: string;
	    heatEnd: string;
	    byPriority: PriorityBucket[];
	    dueHealth: DueBucket[];
	    overdueUnfinished: number;
	    currentStreak: number;
	    bestStreak: number;
	    activeDays30: number;
	    avgCycleHours: number;
	    medianCycleHours: number;
	    dueDone: number;
	    onTimeDone: number;
	    onTimeRate: number;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.done = source["done"];
	        this.unfinished = source["unfinished"];
	        this.dropped = source["dropped"];
	        this.frozen = source["frozen"];
	        this.failed = source["failed"];
	        this.running = source["running"];
	        this.completedYesterday = source["completedYesterday"];
	        this.createdYesterday = source["createdYesterday"];
	        this.completedLast7Days = source["completedLast7Days"];
	        this.completedPrev7Days = source["completedPrev7Days"];
	        this.createdLast7Days = source["createdLast7Days"];
	        this.unfinishedByAge = this.convertValues(source["unfinishedByAge"], AgeBucket);
	        this.unfinishedWithin3d = source["unfinishedWithin3d"];
	        this.unfinishedWithin7d = source["unfinishedWithin7d"];
	        this.unfinishedWithin30d = source["unfinishedWithin30d"];
	        this.avgAgeDays = source["avgAgeDays"];
	        this.dailyCompleted = this.convertValues(source["dailyCompleted"], DailyCount);
	        this.dailyCreated = this.convertValues(source["dailyCreated"], DailyCount);
	        this.heatmap = this.convertValues(source["heatmap"], HeatCell);
	        this.heatStart = source["heatStart"];
	        this.heatEnd = source["heatEnd"];
	        this.byPriority = this.convertValues(source["byPriority"], PriorityBucket);
	        this.dueHealth = this.convertValues(source["dueHealth"], DueBucket);
	        this.overdueUnfinished = source["overdueUnfinished"];
	        this.currentStreak = source["currentStreak"];
	        this.bestStreak = source["bestStreak"];
	        this.activeDays30 = source["activeDays30"];
	        this.avgCycleHours = source["avgCycleHours"];
	        this.medianCycleHours = source["medianCycleHours"];
	        this.dueDone = source["dueDone"];
	        this.onTimeDone = source["onTimeDone"];
	        this.onTimeRate = source["onTimeRate"];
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
	export class Task {
	    id: number;
	    parentId: number;
	    title: string;
	    done: boolean;
	    status: string;
	    createdAt: number;
	    doneAt: number;
	    orderNo: number;
	    note: string;
	    dueAt: number;
	    priority: number;
	    droppedAt: number;
	    frozenAt: number;
	    failedAt: number;
	    startedAt: number;
	    focusSec: number;
	    focusTotalSec: number;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parentId = source["parentId"];
	        this.title = source["title"];
	        this.done = source["done"];
	        this.status = source["status"];
	        this.createdAt = source["createdAt"];
	        this.doneAt = source["doneAt"];
	        this.orderNo = source["orderNo"];
	        this.note = source["note"];
	        this.dueAt = source["dueAt"];
	        this.priority = source["priority"];
	        this.droppedAt = source["droppedAt"];
	        this.frozenAt = source["frozenAt"];
	        this.failedAt = source["failedAt"];
	        this.startedAt = source["startedAt"];
	        this.focusSec = source["focusSec"];
	        this.focusTotalSec = source["focusTotalSec"];
	    }
	}

}

export namespace traffic {
	
	export class Adapter {
	    id: string;
	    index: number;
	    alias: string;
	    description: string;
	    kind: string;
	    kindLabel: string;
	    up: boolean;
	    included: boolean;
	    mac: string;
	    ipv4: string[];
	    ipv6: string[];
	    linkSpeedBps: number;
	    mtu: number;
	    rxBytesPerSec: number;
	    txBytesPerSec: number;
	    sessionRxBytes: number;
	    sessionTxBytes: number;
	    totalRxBytes: number;
	    totalTxBytes: number;
	    inErrors: number;
	    outErrors: number;
	    inDiscards: number;
	    outDiscards: number;
	
	    static createFrom(source: any = {}) {
	        return new Adapter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.index = source["index"];
	        this.alias = source["alias"];
	        this.description = source["description"];
	        this.kind = source["kind"];
	        this.kindLabel = source["kindLabel"];
	        this.up = source["up"];
	        this.included = source["included"];
	        this.mac = source["mac"];
	        this.ipv4 = source["ipv4"];
	        this.ipv6 = source["ipv6"];
	        this.linkSpeedBps = source["linkSpeedBps"];
	        this.mtu = source["mtu"];
	        this.rxBytesPerSec = source["rxBytesPerSec"];
	        this.txBytesPerSec = source["txBytesPerSec"];
	        this.sessionRxBytes = source["sessionRxBytes"];
	        this.sessionTxBytes = source["sessionTxBytes"];
	        this.totalRxBytes = source["totalRxBytes"];
	        this.totalTxBytes = source["totalTxBytes"];
	        this.inErrors = source["inErrors"];
	        this.outErrors = source["outErrors"];
	        this.inDiscards = source["inDiscards"];
	        this.outDiscards = source["outDiscards"];
	    }
	}
	export class Connection {
	    protocol: string;
	    family: string;
	    localAddr: string;
	    localPort: number;
	    remoteAddr: string;
	    remotePort: number;
	    state: string;
	    pid: number;
	    process: string;
	
	    static createFrom(source: any = {}) {
	        return new Connection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.protocol = source["protocol"];
	        this.family = source["family"];
	        this.localAddr = source["localAddr"];
	        this.localPort = source["localPort"];
	        this.remoteAddr = source["remoteAddr"];
	        this.remotePort = source["remotePort"];
	        this.state = source["state"];
	        this.pid = source["pid"];
	        this.process = source["process"];
	    }
	}
	export class Point {
	    time: number;
	    rxBytesPerSec: number;
	    txBytesPerSec: number;
	
	    static createFrom(source: any = {}) {
	        return new Point(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.rxBytesPerSec = source["rxBytesPerSec"];
	        this.txBytesPerSec = source["txBytesPerSec"];
	    }
	}
	export class ProcessConnectionSummary {
	    key: string;
	    process: string;
	    pids: number[];
	    total: number;
	    established: number;
	    timeWait: number;
	    closeWait: number;
	    sampleRemotes: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProcessConnectionSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.process = source["process"];
	        this.pids = source["pids"];
	        this.total = source["total"];
	        this.established = source["established"];
	        this.timeWait = source["timeWait"];
	        this.closeWait = source["closeWait"];
	        this.sampleRemotes = source["sampleRemotes"];
	    }
	}
	export class Snapshot {
	    available: boolean;
	    warming: boolean;
	    message: string;
	    scope: string;
	    scopeLabel: string;
	    sampledAt: string;
	    startedAt: string;
	    elapsedMs: number;
	    rxBytesPerSec: number;
	    txBytesPerSec: number;
	    peakRxBytesPerSec: number;
	    peakTxBytesPerSec: number;
	    avgRxBytesPerSec: number;
	    avgTxBytesPerSec: number;
	    sessionRxBytes: number;
	    sessionTxBytes: number;
	    linkSpeedBps: number;
	    utilizationPercent: number;
	    totalErrors: number;
	    activeAdapters: number;
	    history: Point[];
	    adapters: Adapter[];
	    connections: Connection[];
	    processConnections: ProcessConnectionSummary[];
	    establishedCount: number;
	    totalConnCount: number;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.warming = source["warming"];
	        this.message = source["message"];
	        this.scope = source["scope"];
	        this.scopeLabel = source["scopeLabel"];
	        this.sampledAt = source["sampledAt"];
	        this.startedAt = source["startedAt"];
	        this.elapsedMs = source["elapsedMs"];
	        this.rxBytesPerSec = source["rxBytesPerSec"];
	        this.txBytesPerSec = source["txBytesPerSec"];
	        this.peakRxBytesPerSec = source["peakRxBytesPerSec"];
	        this.peakTxBytesPerSec = source["peakTxBytesPerSec"];
	        this.avgRxBytesPerSec = source["avgRxBytesPerSec"];
	        this.avgTxBytesPerSec = source["avgTxBytesPerSec"];
	        this.sessionRxBytes = source["sessionRxBytes"];
	        this.sessionTxBytes = source["sessionTxBytes"];
	        this.linkSpeedBps = source["linkSpeedBps"];
	        this.utilizationPercent = source["utilizationPercent"];
	        this.totalErrors = source["totalErrors"];
	        this.activeAdapters = source["activeAdapters"];
	        this.history = this.convertValues(source["history"], Point);
	        this.adapters = this.convertValues(source["adapters"], Adapter);
	        this.connections = this.convertValues(source["connections"], Connection);
	        this.processConnections = this.convertValues(source["processConnections"], ProcessConnectionSummary);
	        this.establishedCount = source["establishedCount"];
	        this.totalConnCount = source["totalConnCount"];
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
	
	export class AtlasRepo {
	    repo: string;
	    repo_url: string;
	    stars: number;
	    language: string;
	    topic: string;
	    description: string;
	    description_zh: string;
	    tags: string[];
	    sources: string[];
	    best_rank: number;
	    times_listed: number;
	    first_seen_at: string;
	    last_seen_at: string;
	
	    static createFrom(source: any = {}) {
	        return new AtlasRepo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repo = source["repo"];
	        this.repo_url = source["repo_url"];
	        this.stars = source["stars"];
	        this.language = source["language"];
	        this.topic = source["topic"];
	        this.description = source["description"];
	        this.description_zh = source["description_zh"];
	        this.tags = source["tags"];
	        this.sources = source["sources"];
	        this.best_rank = source["best_rank"];
	        this.times_listed = source["times_listed"];
	        this.first_seen_at = source["first_seen_at"];
	        this.last_seen_at = source["last_seen_at"];
	    }
	}
	export class AtlasTopic {
	    key: string;
	    label: string;
	    description: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new AtlasTopic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.description = source["description"];
	        this.count = source["count"];
	    }
	}
	export class Atlas {
	    generated_at: string;
	    latest_date: string;
	    total: number;
	    topics: AtlasTopic[];
	    repos: AtlasRepo[];
	
	    static createFrom(source: any = {}) {
	        return new Atlas(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.generated_at = source["generated_at"];
	        this.latest_date = source["latest_date"];
	        this.total = source["total"];
	        this.topics = this.convertValues(source["topics"], AtlasTopic);
	        this.repos = this.convertValues(source["repos"], AtlasRepo);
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
	    description_zh?: string;
	    problem_solved_zh?: string;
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
