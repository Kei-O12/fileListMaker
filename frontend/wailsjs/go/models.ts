export namespace main {
	
	export class CreateListRequest {
	    inputDir: string;
	    outputDir: string;
	    format: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateListRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inputDir = source["inputDir"];
	        this.outputDir = source["outputDir"];
	        this.format = source["format"];
	    }
	}
	export class CreateListResponse {
	    cancelled: boolean;
	    message: string;
	    outputPath: string;
	    itemCount: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateListResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cancelled = source["cancelled"];
	        this.message = source["message"];
	        this.outputPath = source["outputPath"];
	        this.itemCount = source["itemCount"];
	    }
	}
	export class FolderDialogRequest {
	    title: string;
	    defaultPath: string;
	
	    static createFrom(source: any = {}) {
	        return new FolderDialogRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.defaultPath = source["defaultPath"];
	    }
	}

}

