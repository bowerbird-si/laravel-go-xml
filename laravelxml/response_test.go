package laravelxml

import (
	"github.com/bowerbird-si/laravel-go-xml"
	"testing"
)

func TestResponse(t *testing.T) {
	res, e := Response(xml.Service{}, "r", "hi")
	if e != nil || res.Status != 200 || string(res.Body) != "<?xml version=\"1.0\"?>\n<r>hi</r>\n" || res.Header.Get("Content-Type") != "application/xml; charset=utf-8" {
		t.Fatal(res, e)
	}
}
