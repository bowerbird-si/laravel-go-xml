# Getting started

Use Go 1.27 and Laravel for Go 0.7 for the route helper.

```sh
go get github.com/bowerbird-si/laravel-go-xml
```

The document uses a default namespace. The expected root uses its URI in braces.

```go
package xml_test

import (
	"fmt"
	"github.com/bowerbird-si/laravel-go-xml"
)

func Example() {
	service := xml.NewService()
	value, err := service.Expect(`<title xmlns="urn:book">Field notes</title>`, "{urn:book}title")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output: Field notes
}
```

Call `laravelxml.Response` in a route with the service, root name and value. No provider registration is needed.

## Next

[Write a response](cookbook.md) or [compare the PHP API](migrating-from-php.md).

The XML core supports 32-bit Go. Laravel 0.7.0 pagination requires a 64-bit target for the response helper.
