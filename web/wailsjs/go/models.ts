export namespace main {
	
	export class CatalogDTO {
	    id: number;
	    name: string;
	    description: string;
	    sync_mode: string;
	    case_sensitivity: string;
	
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
	    }
	}
	export class MappingDTO {
	    id: number;
	    catalog_id: number;
	    source_type: string;
	    source_path: string;
	    destination_type: string;
	    destination_path: string;
	    comparison_strategy: string;
	
	    static createFrom(source: any = {}) {
	        return new MappingDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.catalog_id = source["catalog_id"];
	        this.source_type = source["source_type"];
	        this.source_path = source["source_path"];
	        this.destination_type = source["destination_type"];
	        this.destination_path = source["destination_path"];
	        this.comparison_strategy = source["comparison_strategy"];
	    }
	}
	export class PreviewItemDTO {
	    id: number;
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
	        this.relative_path = source["relative_path"];
	        this.status = source["status"];
	        this.proposed_action = source["proposed_action"];
	        this.chosen_action = source["chosen_action"];
	        this.size_bytes = source["size_bytes"];
	    }
	}

}

