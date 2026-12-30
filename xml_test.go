package xml

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func TestLimits(t *testing.T) {
	for _, c := range []struct {
		l    Limits
		data string
	}{
		{Limits{MaxBytes: 3}, "<a/>"}, {Limits{MaxDepth: 1}, "<a><b/></a>"}, {Limits{MaxNodes: 1}, "<a/>"}, {Limits{MaxAttributes: 1}, "<r a='1' b='2'/>"}, {Limits{MaxNamespaces: 1}, "<a xmlns:x='urn:x' xmlns:y='urn:y'/>"}, {Limits{MaxExpandedBytes: 2}, "<r/>"},
	} {
		s := Service{Context: Context{Limits: c.l}}
		if _, e := s.Parse(c.data); !errors.Is(e, ErrLimit) {
			t.Fatal(c, e)
		}
	}
	for _, n := range []int{-1, 0, math.MaxInt} {
		s := Service{Context: Context{Limits: Limits{n, n, n, n, n, n}}}
		if _, e := s.ParseStream(strings.NewReader("<r/>")); e != nil {
			t.Fatal(e)
		}
	}
	for _, x := range []string{"", "<!DOCTYPE r SYSTEM 'file:///nonexistent'><r/>", "<!DOCTYPE r [<!ENTITY x 'test'>]><r>&x;</r>", "<a>&x;</a>", "<r/><r/>", "<a xmlns:x='urn:y' xmlns:y='urn:y' x:a='1' y:a='2'/>", "<r>\x00</r>"} {
		if _, e := (Service{}).Parse(x); e == nil {
			t.Fatal(x)
		}
	}
}
func TestSizes(t *testing.T) {
	for _, n := range []int{50, 100, 200} {
		var b strings.Builder
		b.WriteString("<r")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, " xmlns:n%d='urn:%d' n%d:a='v'", i, i, i)
		}
		b.WriteString("/>")
		start := time.Now()
		for range 100 {
			if _, e := (Service{}).Parse(b.String()); e != nil {
				t.Fatal(e)
			}
		}
		t.Log(n, time.Since(start))
		if time.Since(start) > 10*time.Second {
			t.Fatal(n)
		}
	}
}

type record struct{ items []any }

func (record) XMLClass() string { return "record" }
func TestObjects(t *testing.T) {
	s := NewService()
	s.NamespaceMap = Attributes{{"urn:x", "p"}}
	e := MapValueObject(s, "{urn:x}r", "record", []Field{{"v", true}}, func(m map[string]any) (record, error) { return record{m["v"].([]any)}, nil }, func(x record) map[string]any { return map[string]any{"v": x.items} })
	if e != nil {
		t.Fatal(e)
	}
	x, e := s.Expect("<r xmlns='urn:x'><v>a</v><v>b</v><skip/></r>", "a", "{urn:x}r")
	if e != nil {
		t.Fatal(e)
	}
	out, e := s.WriteValueObject(x.(record))
	if e != nil || out != "<?xml version=\"1.0\"?>\n<p:r xmlns:p=\"urn:x\">\n <p:v>a</p:v>\n <p:v>b</p:v>\n</p:r>\n" {
		t.Fatal(out, e)
	}
}
func TestContext(t *testing.T) {
	s := NewService()
	s.ContextURI = "https://example.org/a/"
	r, e := s.GetReader("<r><a>../b</a></r>")
	if e != nil {
		t.Fatal(e)
	}
	r.PushContext()
	r.ContextURI = ""
	if r.PopContext() != nil || r.GetClark() != "{}r" {
		t.Fatal()
	}
	children, e := r.ParseGetElements(ElementMap{"a": ReadURI})
	if e != nil || children[0].Value != URI("https://example.org/b") {
		t.Fatal(children, e)
	}
	s.ElementMap["r"] = FunctionCaller("", []string{"a"}, func(a []any) (any, error) { return a[0], nil })
	v, e := s.Parse("<r><a>value</a></r>")
	if e != nil || v != "value" {
		t.Fatal(v, e)
	}
	if _, e = s.Expect("<r/>", "other"); !errors.Is(e, ErrRoot) {
		t.Fatal(e)
	}
}
func TestWriter(t *testing.T) {
	w := (Service{}).GetWriter()
	if e := w.Write(Serializer(func(w *Writer) error { return w.Write(Element{"a", Attributes{{"z", "é"}, {"a", "1"}}, "é"}) })); e != nil || w.String() != `<a z="&#xE9;" a="1">é</a>` {
		t.Fatal(w.String(), e)
	}
}
func TestFragment(t *testing.T) {
	s := NewService()
	s.ElementMap["{urn:x}r"] = ReadFragment
	v, e := s.Parse(`<r xmlns="urn:x" xmlns:p="urn:y">a<p:b><c/></p:b><d id='v'/></r>`)
	if e != nil || v != XMLFragment(`a<p:b xmlns:p="urn:y" xmlns="urn:x"><c/></p:b><d xmlns="urn:x" id="v"/>`) {
		t.Fatal(v, e)
	}
}
func TestScalars(t *testing.T) {
	out, e := (Service{}).Write("r", []any{1e-5, "/", 1e14, "/", 1.234567890123456})
	if e != nil || !strings.Contains(out, "1.0E-5/1.0E+14/1.2345678901235") {
		t.Fatal(out, e)
	}
}
func TestWhitespace(t *testing.T) {
	r, e := (Service{}).GetReader("<r x='a\nb\t&#9;c'/>")
	if e != nil || r.ParseAttributes()[0].Value != "a b \tc" {
		t.Fatal(e)
	}
}
func TestTypedCallbacks(t *testing.T) {
	s := NewService()
	s.ElementMap["r"] = Decode(func(r *Reader) (record, error) { return record{[]any{r.ReadText()}}, nil })
	RegisterClass(s, "record", func(w *Writer, v record) error { return w.WriteRepeatingElements("a", v.items) })
	v, e := s.Parse("<r>text</r>")
	if e != nil {
		t.Fatal(e)
	}
	out, e := s.Write("r", v)
	if e != nil || out != "<?xml version=\"1.0\"?>\n<r>\n <a>text</a>\n</r>\n" {
		t.Fatal(out, e)
	}
}

func TestCallbackKeepsServiceMaps(t *testing.T) {
	s := NewService()
	s.ElementMap["r"] = func(r *Reader) (any, error) {
		r.ElementMap["a"] = func(*Reader) (any, error) { return "mapped", nil }
		return r.ParseInnerTree()
	}
	v, err := s.Parse("<r><a/></r>")
	if err != nil || v.([]Element)[0].Value != "mapped" {
		t.Fatal(v, err)
	}
	if len(s.ElementMap) != 1 {
		t.Fatal("the callback changed the service")
	}
	w := s.GetWriter()
	w.ClassMap["record"] = func(*Writer, any) error { return nil }
	if len(s.ClassMap) != 0 {
		t.Fatal("the writer changed the service")
	}
}

func TestDeepRoundTrip(t *testing.T) {
	data := `<a xmlns="">` + strings.Repeat("<a>", 127) + "x" + strings.Repeat("</a>", 128)
	r, err := (Service{}).GetReader(data)
	if err != nil {
		t.Fatal(err)
	}
	root, err := r.Parse()
	if err != nil {
		t.Fatal(err)
	}
	w := (Service{Context: Context{NamespaceMap: Attributes{{"", ""}}}}).GetWriter()
	if err = w.Write(root); err != nil || w.String() != data {
		t.Fatal(w.String(), err)
	}
}

func TestMalformedTags(t *testing.T) {
	for _, x := range []string{"<a b=''c=''/>", "<:a/>", "<a :b=''/>", "<a></:a>", "<?xml vers='1.0'?><a/>", "<?xml version='1.0?><a/>", "<?xml version='1.0' encoding=''?><a/>", "<?xml version='1.0'encoding='utf-8'?><a/>"} {
		if _, err := (Service{}).Parse(x); !errors.Is(err, ErrParse) {
			t.Fatal(x, err)
		}
	}
	for _, x := range []string{"<?xml version='1.0'?><a/>", "<?xml version = \"1.1\" encoding='UTF-8' standalone='yes' ?><a/>", "<?xml\n version='1.0'\tencoding='iso-8859-1'?><a>\xe9</a>", "<a b='>'\nc=''/>"} {
		if _, err := (Service{}).Parse(x); err != nil {
			t.Fatal(x, err)
		}
	}
}
