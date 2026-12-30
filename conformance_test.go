package xml

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type scenario struct {
	Input struct {
		XML, Bytes, Root, Kind, Context string
		Map                             map[string]string
		Value                           any
	}
	Out any
}

func normalized(v any) any {
	switch x := v.(type) {
	case Element:
		var attrs any = []any{}
		if len(x.Attributes) > 0 {
			m := map[string]any{}
			for _, a := range x.Attributes {
				m[a.Name] = a.Value
			}
			attrs = m
		}
		return map[string]any{"name": x.Name, "attributes": attrs, "value": normalized(x.Value)}
	case []Element:
		o := []any{}
		for _, el := range x {
			o = append(o, normalized(el))
		}
		return o
	case []any:
		for i, a := range x {
			x[i] = normalized(a)
		}
		return x
	case Elements:
		o := []any{}
		for _, s := range x {
			o = append(o, s)
		}
		return o
	case map[string]any:
		for k, a := range x {
			x[k] = normalized(a)
		}
		return x
	}
	return v
}
func (c scenario) run() (any, error) {
	s := NewService()
	i := c.Input
	s.ContextURI = i.Context
	for n, p := range i.Map {
		s.NamespaceMap = append(s.NamespaceMap, Attribute{n, p})
	}
	if i.Root != "" {
		v := i.Value
		switch i.Kind {
		case "cdata":
			v = Cdata(v.(string))
		case "fragment":
			v = XMLFragment(v.(string))
		case "uri":
			v = URI(v.(string))
		case "enum":
			a := Elements{}
			for _, n := range v.([]any) {
				a = append(a, n.(string))
			}
			v = a
		}
		return s.Write(i.Root, v)
	}
	s.ElementMap["r"] = map[string]Deserializer{"mixed": MixedContent, "enum": Enum(), "keys": KeyValue(), "repeat": RepeatingElements("a"), "text": func(r *Reader) (any, error) { return r.ReadText(), nil }}[i.Kind]
	if i.Bytes != "" {
		b, e := base64.StdEncoding.DecodeString(i.Bytes)
		if e != nil {
			return nil, e
		}
		i.XML = string(b)
	}
	r, e := s.GetReader(i.XML)
	if e != nil {
		return nil, e
	}
	el, e := r.Parse()
	return normalized(el), e
}
func verify(t *testing.T, c scenario) {
	t.Helper()
	got, e := c.run()
	if e != nil {
		got = map[string]any{"error": true}
	}
	if !reflect.DeepEqual(got, c.Out) {
		t.Fatalf("%+v\ngot %#v (%v)\nwant %#v", c.Input, got, e, c.Out)
	}
}
func TestPHP(t *testing.T) {
	b, e := os.ReadFile("testdata/conformance/xml.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct{ Cases []scenario }
	if e = json.Unmarshal(b, &fixture); e != nil || len(fixture.Cases) != 22 {
		t.Fatal(e)
	}
	for _, c := range fixture.Cases {
		verify(t, c)
	}
}
func TestCorpus(t *testing.T) {
	path := os.Getenv("XML_CORPUS")
	if path == "" {
		t.Skip("optional generated corpus")
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		var c scenario
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		verify(t, c)
		n++
	}
	if sc.Err() != nil || n != 24000 {
		t.Fatal(n, sc.Err())
	}
}
