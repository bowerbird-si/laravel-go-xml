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
