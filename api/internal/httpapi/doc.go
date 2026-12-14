// Package httpapi is the driving HTTP adapter: the server generated from contract/openapi.yaml
// plus the handlers in server.go that answer it from the domain Catalog.
package httpapi

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../../contract/openapi.yaml
