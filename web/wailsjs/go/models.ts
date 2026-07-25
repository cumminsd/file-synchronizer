export namespace main {
	
	export class FilterRuleDTO {
	    mode: string;
	    kind: string;
	    pattern: string;
	
	    static createFrom(source: any = {}) {
	        return new FilterRuleDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.kind = source["kind"];
	        this.pattern = source["pattern"];
	    }
	}
	export class CatalogDTO {
	    id: number;
	    name: string;
	    description: string;
	    sync_mode: string;
	    case_sensitivity: string;
	    filters: FilterRuleDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.sync_mode = source["sync_mode"];
	        this.case_sensitivity = source["case_sensitivity"];
	        this.filters = this.convertValues(source["filters"], FilterRuleDTO);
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
	
	export class MappingDTO {
	    id: number;
	    catalog_id: number;
	    name: string;
	    source_type: string;
	    source_path: string;
	    source_credentials?: Record<string, string>;
	    destination_type: string;
	    destination_path: string;
	    destination_credentials?: Record<string, string>;
	    comparison_strategy: string;
	    is_active: boolean;
	    sort_order: number;
	    filters: FilterRuleDTO[];
	
	    static createFrom(source: any = {}) {
	        return new MappingDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.catalog_id = source["catalog_id"];
	        this.name = source["name"];
	        this.source_type = source["source_type"];
	        this.source_path = source["source_path"];
	        this.source_credentials = source["source_credentials"];
	        this.destination_type = source["destination_type"];
	        this.destination_path = source["destination_path"];
	        this.destination_credentials = source["destination_credentials"];
	        this.comparison_strategy = source["comparison_strategy"];
	        this.is_active = source["is_active"];
	        this.sort_order = source["sort_order"];
	        this.filters = this.convertValues(source["filters"], FilterRuleDTO);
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
	export class OverlapWarningDTO {
	    mapping1_name: string;
	    mapping2_name: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new OverlapWarningDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mapping1_name = source["mapping1_name"];
	        this.mapping2_name = source["mapping2_name"];
	        this.description = source["description"];
	    }
	}
	export class PreviewItemDTO {
	    id: number;
	    mapping_name: string;
	    relative_path: string;
	    status: string;
	    proposed_action: string;
	    chosen_action: string;
	    size_bytes: number;
	    source_size_bytes: number;
	    destination_size_bytes: number;
	    // Go type: time
	    source_modified?: any;
	    // Go type: time
	    destination_modified?: any;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new PreviewItemDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.mapping_name = source["mapping_name"];
	        this.relative_path = source["relative_path"];
	        this.status = source["status"];
	        this.proposed_action = source["proposed_action"];
	        this.chosen_action = source["chosen_action"];
	        this.size_bytes = source["size_bytes"];
	        this.source_size_bytes = source["source_size_bytes"];
	        this.destination_size_bytes = source["destination_size_bytes"];
	        this.source_modified = this.convertValues(source["source_modified"], null);
	        this.destination_modified = this.convertValues(source["destination_modified"], null);
	        this.detail = source["detail"];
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
	export class SyncLogDTO {
	    id: number;
	    catalog_id: number;
	    // Go type: time
	    started_at: any;
	    // Go type: time
	    finished_at?: any;
	    status: string;
	    files_copied: number;
	    files_deleted: number;
	    files_ignored: number;
	    files_conflicted: number;
	    files_errored: number;
	    error_message: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncLogDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.catalog_id = source["catalog_id"];
	        this.started_at = this.convertValues(source["started_at"], null);
	        this.finished_at = this.convertValues(source["finished_at"], null);
	        this.status = source["status"];
	        this.files_copied = source["files_copied"];
	        this.files_deleted = source["files_deleted"];
	        this.files_ignored = source["files_ignored"];
	        this.files_conflicted = source["files_conflicted"];
	        this.files_errored = source["files_errored"];
	        this.error_message = source["error_message"];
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
	export class SyncLogEntryDTO {
	    id: number;
	    sync_log_id: number;
	    mapping_id: number;
	    // Go type: time
	    timestamp: any;
	    action: string;
	    was_conflict: boolean;
	    file_path: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncLogEntryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sync_log_id = source["sync_log_id"];
	        this.mapping_id = source["mapping_id"];
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.action = source["action"];
	        this.was_conflict = source["was_conflict"];
	        this.file_path = source["file_path"];
	        this.detail = source["detail"];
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
	export class SyncSummary {
	    files_copied: number;
	    files_deleted: number;
	    bytes_copied: number;
	    bytes_deleted: number;
	    total_items: number;
	    total_bytes: number;
	    files_unprocessed: number;
	    bytes_unprocessed: number;
	    files_scanned: number;
	    status: string;
	    error_message?: string;
	    is_dry_run: boolean;
	    sync_log_id: number;
	    files_errored: number;
	    duration_seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new SyncSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files_copied = source["files_copied"];
	        this.files_deleted = source["files_deleted"];
	        this.bytes_copied = source["bytes_copied"];
	        this.bytes_deleted = source["bytes_deleted"];
	        this.total_items = source["total_items"];
	        this.total_bytes = source["total_bytes"];
	        this.files_unprocessed = source["files_unprocessed"];
	        this.bytes_unprocessed = source["bytes_unprocessed"];
	        this.files_scanned = source["files_scanned"];
	        this.status = source["status"];
	        this.error_message = source["error_message"];
	        this.is_dry_run = source["is_dry_run"];
	        this.sync_log_id = source["sync_log_id"];
	        this.files_errored = source["files_errored"];
	        this.duration_seconds = source["duration_seconds"];
	    }
	}

}

