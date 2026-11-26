/** Minimal subset of the OpenAPI 3.0 object model this API documents itself with. */

export interface SchemaObject {
  type?: string;
  properties?: Record<string, SchemaObject>;
  required?: string[];
  minimum?: number;
  maximum?: number;
  minLength?: number;
  $ref?: string;
}

export interface ParameterObject {
  name: string;
  required: boolean;
  in: 'path' | 'query' | 'header';
  schema: SchemaObject;
}

export interface RequestBodyObject {
  required: boolean;
  content: Record<string, { schema: SchemaObject }>;
}

export interface OperationObject {
  operationId: string;
  parameters: ParameterObject[];
  requestBody?: RequestBodyObject;
  responses: Record<string, { description: string }>;
  security?: Array<Record<string, string[]>>;
  tags: string[];
}

export type PathItemObject = Partial<Record<string, OperationObject>>;

export interface OpenApiDocument {
  openapi: string;
  paths: Record<string, PathItemObject>;
  info: {
    title: string;
    description: string;
    version: string;
    contact: Record<string, unknown>;
  };
  tags: unknown[];
  servers: Array<{ url: string }>;
  components: {
    securitySchemes: Record<string, Record<string, string>>;
    schemas: Record<string, SchemaObject>;
  };
}
