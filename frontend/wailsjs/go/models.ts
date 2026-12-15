export namespace domain {
	
	export class AppSettings {
	    defaultMode: string;
	    defaultScope: string;
	    defaultStrength: string;
	    defaultQuantity: number;
	    autoAnalyze: boolean;
	    autoWiki: boolean;
	    visionUploadEnabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.defaultMode = source["defaultMode"];
	        this.defaultScope = source["defaultScope"];
	        this.defaultStrength = source["defaultStrength"];
	        this.defaultQuantity = source["defaultQuantity"];
	        this.autoAnalyze = source["autoAnalyze"];
	        this.autoWiki = source["autoWiki"];
	        this.visionUploadEnabled = source["visionUploadEnabled"];
	    }
	}
	export class BatchCommitRequest {
	    batchId: string;
	    productId: string;
	    text: string;
	    mode: string;
	    delimiter: string;
	    sourceUrl: string;
	    note: string;
	    sourceKind: string;
	    allowDuplicates: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BatchCommitRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batchId = source["batchId"];
	        this.productId = source["productId"];
	        this.text = source["text"];
	        this.mode = source["mode"];
	        this.delimiter = source["delimiter"];
	        this.sourceUrl = source["sourceUrl"];
	        this.note = source["note"];
	        this.sourceKind = source["sourceKind"];
	        this.allowDuplicates = source["allowDuplicates"];
	    }
	}
	export class BatchPreviewRequest {
	    productId: string;
	    text: string;
	    mode: string;
	    delimiter: string;
	    sourceUrl: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new BatchPreviewRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productId = source["productId"];
	        this.text = source["text"];
	        this.mode = source["mode"];
	        this.delimiter = source["delimiter"];
	        this.sourceUrl = source["sourceUrl"];
	        this.note = source["note"];
	    }
	}
	export class CaseFilter {
	    query: string;
	    productId: string;
	    productTags: string[];
	    caseTags: string[];
	    status: string;
	    limit: number;
	    offset: number;
	
	    static createFrom(source: any = {}) {
	        return new CaseFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.productId = source["productId"];
	        this.productTags = source["productTags"];
	        this.caseTags = source["caseTags"];
	        this.status = source["status"];
	        this.limit = source["limit"];
	        this.offset = source["offset"];
	    }
	}
	export class CaseSaveInput {
	    id: string;
	    productId: string;
	    title: string;
	    rawText: string;
	    sourceUrl: string;
	    note: string;
	    tags: string[];
	    confirmDuplicate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CaseSaveInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.productId = source["productId"];
	        this.title = source["title"];
	        this.rawText = source["rawText"];
	        this.sourceUrl = source["sourceUrl"];
	        this.note = source["note"];
	        this.tags = source["tags"];
	        this.confirmDuplicate = source["confirmDuplicate"];
	    }
	}
	export class CreativeBrief {
	    durationSec: number;
	    audience: string;
	    restrictions: string[];
	    notes: string;
	
	    static createFrom(source: any = {}) {
	        return new CreativeBrief(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.durationSec = source["durationSec"];
	        this.audience = source["audience"];
	        this.restrictions = source["restrictions"];
	        this.notes = source["notes"];
	    }
	}
	export class ChatRequest {
	    sessionId: string;
	    productId: string;
	    message: string;
	    mode: string;
	    scope: string;
	    strength: string;
	    count: number;
	    brief: CreativeBrief;
	    parentVersionId?: string;
	    direction?: string;
	
	    static createFrom(source: any = {}) {
	        return new ChatRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.productId = source["productId"];
	        this.message = source["message"];
	        this.mode = source["mode"];
	        this.scope = source["scope"];
	        this.strength = source["strength"];
	        this.count = source["count"];
	        this.brief = this.convertValues(source["brief"], CreativeBrief);
	        this.parentVersionId = source["parentVersionId"];
	        this.direction = source["direction"];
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
	
	export class CreativeFeedbackInput {
	    versionId: string;
	    publishedAt?: string;
	    views?: number;
	    transactions?: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreativeFeedbackInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.versionId = source["versionId"];
	        this.publishedAt = source["publishedAt"];
	        this.views = source["views"];
	        this.transactions = source["transactions"];
	        this.note = source["note"];
	    }
	}
	export class CreativeListFilter {
	    productId: string;
	    sessionId: string;
	    savedOnly: boolean;
	    query: string;
	
	    static createFrom(source: any = {}) {
	        return new CreativeListFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productId = source["productId"];
	        this.sessionId = source["sessionId"];
	        this.savedOnly = source["savedOnly"];
	        this.query = source["query"];
	    }
	}
	export class ModelProfileInput {
	    id: string;
	    displayName: string;
	    protocol: string;
	    baseUrl: string;
	    model: string;
	    apiKey: string;
	    allowLoopbackHttp: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ModelProfileInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.displayName = source["displayName"];
	        this.protocol = source["protocol"];
	        this.baseUrl = source["baseUrl"];
	        this.model = source["model"];
	        this.apiKey = source["apiKey"];
	        this.allowLoopbackHttp = source["allowLoopbackHttp"];
	    }
	}
	export class PinInput {
	    sourceKind: string;
	    sourceId: string;
	
	    static createFrom(source: any = {}) {
	        return new PinInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceKind = source["sourceKind"];
	        this.sourceId = source["sourceId"];
	    }
	}
	export class ProductFactInput {
	    id: string;
	    kind: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new ProductFactInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.text = source["text"];
	    }
	}
	export class ProductInput {
	    id: string;
	    name: string;
	    description: string;
	    imageAssetId: string;
	    tags: string[];
	    facts: ProductFactInput[];
	
	    static createFrom(source: any = {}) {
	        return new ProductInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.imageAssetId = source["imageAssetId"];
	        this.tags = source["tags"];
	        this.facts = this.convertValues(source["facts"], ProductFactInput);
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
	export class ReviewScopeRequest {
	    productId?: string;
	    productTags?: string[];
	    caseTags?: string[];
	    title?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReviewScopeRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productId = source["productId"];
	        this.productTags = source["productTags"];
	        this.caseTags = source["caseTags"];
	        this.title = source["title"];
	    }
	}
	export class SearchFilter {
	    scope: string;
	    productId?: string;
	    productTags?: string[];
	    caseTags?: string[];
	    status?: string;
	
	    static createFrom(source: any = {}) {
	        return new SearchFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scope = source["scope"];
	        this.productId = source["productId"];
	        this.productTags = source["productTags"];
	        this.caseTags = source["caseTags"];
	        this.status = source["status"];
	    }
	}
	export class SearchRequest {
	    query: string;
	    filter: SearchFilter;
	    limit: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.filter = this.convertValues(source["filter"], SearchFilter);
	        this.limit = source["limit"];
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
	export class WikiFilter {
	    category: string;
	    state: string;
	    query: string;
	    productId: string;
	    limit: number;
	    offset: number;
	
	    static createFrom(source: any = {}) {
	        return new WikiFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category = source["category"];
	        this.state = source["state"];
	        this.query = source["query"];
	        this.productId = source["productId"];
	        this.limit = source["limit"];
	        this.offset = source["offset"];
	    }
	}

}

export namespace main {
	
	export class APIError {
	    code: string;
	    message: string;
	    retryable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new APIError(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.message = source["message"];
	        this.retryable = source["retryable"];
	    }
	}
	export class APIResult {
	    ok: boolean;
	    data?: any;
	    error?: APIError;
	
	    static createFrom(source: any = {}) {
	        return new APIResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.data = source["data"];
	        this.error = this.convertValues(source["error"], APIError);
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

