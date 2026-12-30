// Package laravelxml adapts XML documents to Laravel for Go responses.
package laravelxml

import (
	"github.com/bowerbird-si/laravel-go-xml"
	"go.laravel.com/web"
	"net/http"
)

// Response renders a complete XML document before setting the response headers.
func Response(service xml.Service, root string, value any) (*web.Response, error) {
	body, err := service.Write(root, value)
	if err != nil {
		return nil, err
	}
	return &web.Response{Status: http.StatusOK, Header: http.Header{"Content-Type": {"application/xml; charset=utf-8"}, "X-Content-Type-Options": {"nosniff"}}, Body: []byte(body)}, nil
}
