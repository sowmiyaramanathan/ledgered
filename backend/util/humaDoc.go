package util

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
)

func DocumentRoute[Req any, Res any, Err any](
	r chi.Router,
	api huma.API,
	method, path, summary string,
	handler http.HandlerFunc,
	headers ...string,
) {
	r.MethodFunc(method, path, handler)

	registry := api.OpenAPI().Components.Schemas
	var req Req
	var res Res
	var errType Err

	errSchema := huma.SchemaFromType(registry, reflect.TypeOf(errType))

	op := &huma.Operation{
		OperationID: strings.ToLower(method) + "-" + strings.ReplaceAll(strings.Trim(path, "/"), "/", "-"),
		Method:      method,
		Path:        path,
		Summary:     summary,
		Responses: map[string]*huma.Response{
			"200": {
				Description: "OK",
				Content: map[string]*huma.MediaType{
					"application/json": {Schema: huma.SchemaFromType(registry, reflect.TypeOf(res))},
				},
			},
			"400": {
				Description: "Bad Request",
				Content: map[string]*huma.MediaType{
					"application/json": {Schema: errSchema},
				},
			},
		},
	}

	if reflect.TypeOf(req) != nil {
		op.RequestBody = &huma.RequestBody{
			Required: true,
			Content: map[string]*huma.MediaType{
				"application/json": {Schema: huma.SchemaFromType(registry, reflect.TypeOf(req))},
			},
		}
	}

	for _, h := range headers {
		op.Parameters = append(op.Parameters, &huma.Param{
			Name:     h,
			In:       "header",
			Required: true,
			Schema:   &huma.Schema{Type: huma.TypeString},
		})
	}

	api.OpenAPI().AddOperation(op)
}
