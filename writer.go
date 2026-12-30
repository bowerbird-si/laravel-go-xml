// Port of sabre/xml 4.1.3 (BSD-3-Clause). See NOTICE.
package xml

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Cdata writes a CDATA section, splitting embedded terminators.
type Cdata string

// Elements serializes an enumeration of empty elements.
type Elements []string

// XMLFragment is markup interpreted inside Sabre's fragment namespace.
type XMLFragment string

// GetXML returns the supplied markup.
func (f XMLFragment) GetXML() string { return string(f) }

// Pair is one entry in a PHP associative array. Use []Pair for stable ordering.
type Pair struct {
	Name  string
	Value any
}
type tag struct {
	name        string
	pending     Attributes
	seen        map[string]bool
	open, child bool
}

// Writer accumulates XML in memory. Set Indent before the first element.
type Writer struct {
	*scope
	Indent           bool
	b                strings.Builder
	tags             []tag
	generated, known map[string]string
	used             map[string]bool
	next, level      int
	started, reset   bool
}

var namePattern = regexp.MustCompile(`^[\pL_][\pL\pN_.\pM-]*(:[\pL_][\pL\pN_.\pM-]*)?$`)
var textEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "\r", "&#13;")
var attrEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "\r", "&#13;", "\n", "&#10;", "\t", "&#9;")

func valid(s string) bool {
	return utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return r < 32 && r != '\t' && r != '\r' && r != '\n' || r == 0xfffe || r == 0xffff }) < 0
}

// GetWriter returns a compact writer without a declaration.
func (s Service) GetWriter() *Writer {
	w := &Writer{scope: &scope{Context: s.Context}, known: map[string]string{}, generated: map[string]string{}, used: map[string]bool{}}
	w.index()
	return w
}
func (w *Writer) index() {
	clear(w.known)
	for _, a := range w.NamespaceMap {
		w.known[a.Name] = a.Value
		w.used[a.Value] = true
	}
}

// PopContext restores namespace lookups too.
func (w *Writer) PopContext() error {
	if e := w.scope.PopContext(); e != nil {
		return e
	}
	w.index()
	return nil
}

// SetNamespaces replaces namespace declarations in order.
func (w *Writer) SetNamespaces(a Attributes) { w.NamespaceMap = a; w.index() }

// Write creates an indented XML 1.0 document.
func (s Service) Write(name string, v any) (string, error) {
	w := s.GetWriter()
	w.Indent = true
	w.b.WriteString("<?xml version=\"1.0\"?>\n")
	if e := w.WriteElement(name, v); e != nil {
		return "", e
	}
	if len(w.tags) != 0 {
		return "", ErrArgument
	}
	return w.String(), nil
}

// String returns accumulated output.
func (w *Writer) String() string { return w.b.String() }
func (w *Writer) prefix(ns string) string {
	if p, ok := w.generated[ns]; ok {
		return p
	}
	for {
		w.next++
		p := "x" + strconv.Itoa(w.next)
		if !w.used[p] {
			w.generated[ns] = p
			return p
		}
	}
}
func (w *Writer) attr(n, v string) {
	w.b.WriteString(" " + n + "=\"")
	for _, r := range attrEscape.Replace(v) {
		if r > 127 {
			fmt.Fprintf(&w.b, "&#x%X;", r)
		} else {
			w.b.WriteRune(r)
		}
	}
	w.b.WriteByte(34)
}
func (w *Writer) seal(t *tag, empty bool) {
	if !t.open {
		return
	}
	for i := len(t.pending) - 1; i >= 0; i-- {
		a := t.pending[i]
		w.attr(a.Name, a.Value)
	}
	if empty {
		w.b.WriteByte('/')
	}
	w.b.WriteByte('>')
	t.open = false
}
func (w *Writer) top() *tag { return &w.tags[len(w.tags)-1] }

// StartElement opens a plain or Clark name.
func (w *Writer) StartElement(name string) error {
	if len(w.tags) >= w.Limits.defaults().MaxDepth {
		return ErrLimit
	}
	if !w.started {
		w.index()
	}
	t := tag{open: true, seen: map[string]bool{}}
	reset := false
	if strings.HasPrefix(name, "{") {
		ns, local, e := ParseClarkNotation(name)
		if e != nil || !valid(ns) {
			return ErrArgument
		}
		name = local
		if p, ok := w.known[ns]; ok {
			if p != "" {
				name = p + ":" + local
			} else if w.reset {
				t.pending = append(t.pending, Attribute{"xmlns", ns})
			}
		} else if ns == "" {
			w.reset = true
			reset = true
		} else {
			p := w.prefix(ns)
			name = p + ":" + local
			t.pending = append(t.pending, Attribute{"xmlns:" + p, ns})
		}
	}
	if !namePattern.MatchString(name) {
		return fmt.Errorf("%w: invalid element name", ErrArgument)
	}
	if len(w.tags) > 0 {
		parent := w.top()
		if parent.open {
			w.seal(parent, false)
			if w.Indent {
				w.b.WriteByte('\n')
			}
		}
		parent.child = true
	}
	if w.Indent {
		w.b.WriteString(strings.Repeat(" ", len(w.tags)))
	}
	w.b.WriteString("<" + name)
	t.name = name
	w.tags = append(w.tags, t)
	if !w.started {
		w.started = true
		for _, a := range w.NamespaceMap {
			n := "xmlns"
			if a.Value != "" {
				n += ":" + a.Value
			} else if w.reset {
				continue
			}
			if e := w.WriteAttribute(n, a.Name); e != nil {
				return e
			}
		}
	}
	if reset {
		return w.WriteAttribute("xmlns", "")
	}
	return nil
}

// WriteAttribute emits one attribute on an open start tag.
func (w *Writer) WriteAttribute(name, v string) error {
	if len(w.tags) == 0 || !w.top().open || !valid(v) {
		return ErrArgument
	}
	t := w.top()
	if strings.HasPrefix(name, "{") {
		ns, local, e := ParseClarkNotation(name)
		if e != nil || !valid(ns) {
			return ErrArgument
		}
		name = local
		if ns == xmlNS {
			name = "xml:" + local
		} else if ns != "" {
			p := w.known[ns]
			if p == "" {
				p = w.prefix(ns)
				k := "xmlns:" + p
				if !t.seen[k] && !strings.HasPrefix(t.name, p+":") {
					t.pending = append(t.pending, Attribute{k, ns})
					t.seen[k] = true
				}
			}
			name = p + ":" + local
		}
	}
	if !namePattern.MatchString(name) || t.seen[name] {
		return ErrArgument
	}
	t.seen[name] = true
	w.attr(name, v)
	return nil
}

// WriteAttributes preserves the supplied order.
func (w *Writer) WriteAttributes(attrs Attributes) error {
	for _, a := range attrs {
		if e := w.WriteAttribute(a.Name, a.Value); e != nil {
			return e
		}
	}
	return nil
}

// EndElement closes the current tag.
func (w *Writer) EndElement() error {
	if len(w.tags) == 0 {
		return ErrArgument
	}
	t := w.top()
	if t.open {
		w.seal(t, true)
	} else {
		if t.child && w.Indent {
			w.b.WriteString(strings.Repeat(" ", len(w.tags)-1))
		}
		w.b.WriteString("</" + t.name + ">")
	}
	w.tags = w.tags[:len(w.tags)-1]
	if w.Indent {
		w.b.WriteByte('\n')
	}
	return nil
}

// WriteElement writes one complete element.
func (w *Writer) WriteElement(n string, v any) error { return w.Write(Element{Name: n, Value: v}) }

// WriteRepeatingElements emits a sibling per item.
func (w *Writer) WriteRepeatingElements(n string, vs []any) error {
	for _, v := range vs {
		if e := w.WriteElement(n, v); e != nil {
			return e
		}
	}
	return nil
}
func (w *Writer) text(s string, cd bool) error {
	if !valid(s) {
		return ErrArgument
	}
	if len(w.tags) > 0 {
		t := w.top()
		w.seal(t, false)
		t.child = false
	}
	if cd {
		w.b.WriteString("<![CDATA[" + strings.ReplaceAll(s, "]]>", "]]]]><![CDATA[>") + "]]>")
	} else {
		w.b.WriteString(textEscape.Replace(s))
	}
	return nil
}

// Write implements standardSerializer. Maps are sorted. Use []Pair for insertion order.
func (w *Writer) Write(v any) error {
	if w.level >= 512 {
		return ErrLimit
	}
	w.level++
	defer func() { w.level-- }()
	switch x := v.(type) {
	case nil:
		return nil
	case string:
		return w.text(x, false)
	case bool:
		if x {
			return w.text("1", false)
		}
		return w.text("", false)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return w.text(fmt.Sprint(x), false)
	case float32:
		return w.text(number(float64(x)), false)
	case float64:
		return w.text(number(x), false)
	case Cdata:
		return w.text(string(x), true)
	case URI:
		u, e := resolve(w.ContextURI, string(x))
		if e != nil {
			return e
		}
		return w.text(string(u), false)
	case XMLFragment:
		return w.fragment(string(x))
	case Serializable:
		return x.XMLSerialize(w)
	case Object:
		if f := w.ClassMap[x.XMLClass()]; f != nil {
			return f(w, x)
		}
		return ErrArgument
	case Serializer:
		return x(w)
	case func(*Writer) error:
		return x(w)
	case Element:
		if e := w.StartElement(x.Name); e != nil {
			return e
		}
		if e := w.WriteAttributes(x.Attributes); e != nil {
			return e
		}
		if e := w.Write(x.Value); e != nil {
			return e
		}
		return w.EndElement()
	case Elements:
		for _, n := range x {
			if e := w.WriteElement(n, nil); e != nil {
				return e
			}
		}
	case []Element:
		for _, el := range x {
			if e := w.Write(el); e != nil {
				return e
			}
		}
	case []any:
		for _, item := range x {
			if e := w.Write(item); e != nil {
				return e
			}
		}
	case []Pair:
		for _, a := range x {
			if e := w.WriteElement(a.Name, a.Value); e != nil {
				return e
			}
		}
	case map[string]any:
		if n, ok := x["name"].(string); ok {
			return w.named(n, x)
		}
		for _, k := range slices.Sorted(maps.Keys(x)) {
			if m, ok := x[k].(map[string]any); ok && m["attributes"] != nil {
				if e := w.named(k, m); e != nil {
					return e
				}
			} else if e := w.WriteElement(k, x[k]); e != nil {
				return e
			}
		}
	default:
		return fmt.Errorf("%w: cannot serialize %T", ErrArgument, v)
	}
	return nil
}
func (w *Writer) named(n string, m map[string]any) error {
	a := Attributes{}
	switch attrs := m["attributes"].(type) {
	case nil:
	case Attributes:
		a = attrs
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(attrs)) {
			a = append(a, Attribute{k, fmt.Sprint(attrs[k])})
		}
	default:
		return ErrArgument
	}
	return w.Write(Element{n, a, m["value"]})
}
func (w *Writer) fragment(s string) error {
	root, e := parse(`<xml-fragment xmlns="http://sabre.io/ns">`+s+"</xml-fragment>", w.Limits.defaults())
	if e != nil {
		return e
	}
	var replay func(*node) error
	replay = func(n *node) error {
		for _, p := range n.parts {
			if p.child == nil {
				if err := w.text(p.text, false); err != nil {
					return err
				}
				continue
			}
			c := p.child
			if err := w.StartElement(c.name); err != nil {
				return err
			}
			if err := w.WriteAttributes(c.attrs); err != nil {
				return err
			}
			if err := replay(c); err != nil {
				return err
			}
			if err := w.EndElement(); err != nil {
				return err
			}
		}
		return nil
	}
	return replay(root)
}

func number(x float64) string {
	s := strconv.FormatFloat(x, 'G', 14, 64)
	switch s {
	case "+Inf":
		return "INF"
	case "-Inf":
		return "-INF"
	case "NaN":
		return "NAN"
	}
	m, e, ok := strings.Cut(s, "E")
	if !ok {
		return s
	}
	if !strings.Contains(m, ".") {
		m += ".0"
	}
	return m + "E" + e[:1] + strings.TrimLeft(e[1:], "0")
}
