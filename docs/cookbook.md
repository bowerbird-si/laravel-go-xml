# Recipes

## Return a namespaced response

Use a namespace map when a consumer expects a stable prefix. This example writes a book title with an attribute. The response helper renders the document before returning HTTP 200.

```go
package laravelxml_test

import (
 "fmt"
 "github.com/bowerbird-si/laravel-go-xml"
 "github.com/bowerbird-si/laravel-go-xml/laravelxml"
)

func ExampleResponse(){
 s:=xml.NewService()
 s.NamespaceMap=xml.Attributes{{Name:"urn:book",Value:"b"}}
 child:=xml.Element{Name:"{urn:book}title",Attributes:xml.Attributes{{Name:"lang",Value:"en"}},Value:"Field notes"}
 res,err:=laravelxml.Response(*s,"{urn:book}book",child)
 if err!=nil{panic(err)}
 fmt.Print(string(res.Body))
 // Output:
 // <?xml version="1.0"?>
 // <b:book xmlns:b="urn:book">
 //  <b:title lang="en">Field notes</b:title>
 // </b:book>
}
```

## Read mixed content

For a paragraph like `<p>Hello <b>world</b>!</p>`, the default mapping returns the child element alone. Register `MixedContent` for `p` in `ElementMap` to retain the two strings around the child. Use `ReadText` for a single string.

## Keep a repeated field

Use `RepeatingElements` with the Clark name of the child. It returns matching values in order. A key-value mapping would keep only the last occurrence. For a typed object, mark the field as repeated when calling `MapValueObject`.
