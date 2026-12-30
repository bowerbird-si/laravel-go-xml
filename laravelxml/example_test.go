package laravelxml_test

import (
	"fmt"
	"github.com/bowerbird-si/laravel-go-xml"
	"github.com/bowerbird-si/laravel-go-xml/laravelxml"
)

func ExampleResponse() {
	s := xml.NewService()
	s.NamespaceMap = xml.Attributes{{Name: "urn:book", Value: "b"}}
	child := xml.Element{Name: "{urn:book}title", Attributes: xml.Attributes{{Name: "lang", Value: "en"}}, Value: "Field notes"}
	res, err := laravelxml.Response(*s, "{urn:book}book", child)
	if err != nil {
		panic(err)
	}
	fmt.Print(string(res.Body))
	// Output:
	// <?xml version="1.0"?>
	// <b:book xmlns:b="urn:book">
	//  <b:title lang="en">Field notes</b:title>
	// </b:book>
}
