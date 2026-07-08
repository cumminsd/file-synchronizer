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
	    destination_type: string;
	    destination_path: string;
	    comparison_strategy: string;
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
	        this.destination_type = source["destination_type"];
	        this.destination_path = source["destination_path"];
	        this.comparison_strategy = source["comparison_strategy"];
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
	export class PreviewItemDTO {
	    id: number;
	    mapping_name: string;
	    relative_path: string;
	    status: string;
	    proposed_action: string;
	    chosen_action: string;
	    size_bytes: number;
	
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
	    }
	}

}

