// Port of sabre/xml 4.1.3 (BSD-3-Clause). See NOTICE.
package xml

import (
	"fmt"
	"slices"
	"strings"
)

// Reader is scoped to one validated element. Child readers share the context.
type Reader struct {
	*scope
	n      *node
	active bool
}

// GetClark returns the expanded element name.
func (r *Reader) GetClark() string { return r.n.name }

// ParseAttributes omits namespace bindings.
func (r *Reader) ParseAttributes() Attributes { return slices.Clone(r.n.attrs) }

// Parse dispatches the root.
func (r *Reader) Parse() (Element, error) { return r.ParseCurrentElement() }

// GetDeserializerForElementName checks Clark names before plain names.
func (r *Reader) GetDeserializerForElementName(name string) Deserializer {
	if f := r.ElementMap[name]; f != nil {
		return f
	}
	if f := r.ElementMap[strings.TrimPrefix(name, "{}")]; f != nil {
		return f
	}
	return Base
}

// Base implements Element Base deserialization.
func Base(r *Reader) (any, error) { return r.ParseInnerTree() }

// ParseCurrentElement applies the active mapping.
func (r *Reader) ParseCurrentElement() (Element, error) {
	if r.active {
		return Element{}, fmt.Errorf("%w: recursive deserializer", ErrParse)
	}
	r.active = true
	defer func() { r.active = false }()
	v, e := r.GetDeserializerForElementName(r.n.name)(r)
	return Element{r.n.name, r.ParseAttributes(), v}, e
}
func (r *Reader) child(n *node) *Reader { return &Reader{scope: r.scope, n: n} }

// ParseInnerTree returns nil, character data, or children. A local map replaces the current map.
func (r *Reader) ParseInnerTree(local ...ElementMap) (any, error) {
	els, e := r.ParseGetElements(local...)
	if e != nil {
		return nil, e
	}
	if len(els) > 0 {
		return els, nil
	}
	var b strings.Builder
	has := false
	for _, p := range r.n.parts {
		if p.cdata || strings.Trim(p.text, " \r\n\t") != "" {
			has = true
			b.WriteString(p.text)
		}
	}
	if !has {
		return nil, nil
	}
	return b.String(), nil
}

// ParseGetElements selects children without adjacent text.
func (r *Reader) ParseGetElements(local ...ElementMap) ([]Element, error) {
	if len(local) > 0 {
		old := r.ElementMap
		defer func() { r.ElementMap = old }()
		r.ElementMap = local[0]
	}
	out := []Element{}
	for _, p := range r.n.parts {
		if p.child != nil {
			el, e := r.child(p.child).Parse()
			if e != nil {
				return nil, e
			}
			out = append(out, el)
		}
	}
	return out, nil
}

// ReadText concatenates descendant character data.
func (r *Reader) ReadText() string {
	var b strings.Builder
	var walk func(*node)
	walk = func(n *node) {
		for _, p := range n.parts {
			if p.child != nil {
				walk(p.child)
			} else if p.cdata || strings.Trim(p.text, " \r\n\t") != "" {
				b.WriteString(p.text)
			}
		}
	}
	walk(r.n)
	return b.String()
}

// MixedContent preserves interleaved text and children.
func MixedContent(r *Reader) (any, error) {
	out := []any{}
	for _, p := range r.n.parts {
		if p.child == nil {
			out = append(out, p.text)
		} else {
			el, e := r.child(p.child).Parse()
			if e != nil {
				return nil, e
			}
			out = append(out, el)
		}
	}
	return out, nil
}
func short(name string, ns []string) string {
	if len(ns) == 0 {
		return name
	}
	return strings.TrimPrefix(name, "{"+ns[0]+"}")
}

// Enum selects child names, optionally stripping one namespace.
func Enum(ns ...string) Deserializer {
	return func(r *Reader) (any, error) {
		out := Elements{}
		for _, p := range r.n.parts {
			if p.child != nil {
				out = append(out, short(p.child.name, ns))
			}
		}
		return out, nil
	}
}

// KeyValue indexes child values. The last occurrence wins.
func KeyValue(ns ...string) Deserializer {
	return func(r *Reader) (any, error) {
		els, e := r.ParseGetElements()
		if e != nil {
			return nil, e
		}
		out := map[string]any{}
		for _, el := range els {
			out[short(el.Name, ns)] = el.Value
		}
		return out, nil
	}
}

// RepeatingElements collects the values of matching children.
func RepeatingElements(name string) Deserializer {
	return func(r *Reader) (any, error) {
		els, e := r.ParseGetElements()
		if e != nil {
			return nil, e
		}
		out := []any{}
		for _, el := range els {
			if el.Name == clark(name) {
				out = append(out, el.Value)
			}
		}
		return out, nil
	}
}

// ReadURI resolves element text using the reader context.
func ReadURI(r *Reader) (any, error) { return resolve(r.ContextURI, r.ReadText()) }

// ReadFragment retains inner markup for later replay.
func ReadFragment(r *Reader) (any, error) { return XMLFragment(fragmentMarkup(r.n)), nil }

// FunctionCaller invokes a function with arguments in the given order.
func FunctionCaller(ns string, params []string, fn func([]any) (any, error)) Deserializer {
	return func(r *Reader) (any, error) {
		if r.n.empty {
			return nil, nil
		}
		idx := map[string]int{}
		for i, k := range params {
			idx["{"+ns+"}"+k] = i
		}
		args := make([]any, len(params))
		for _, p := range r.n.parts {
			if p.child != nil {
				if i, ok := idx[p.child.name]; ok {
					el, e := r.child(p.child).Parse()
					if e != nil {
						return nil, e
					}
					args[i] = el.Value
				}
			}
		}
		return fn(args)
	}
}

// Field describes an application property and whether it accepts repeated values.
type Field struct {
	Name     string
	Repeated bool
}

// MapValueObject registers a typed constructor and its inverse, in field order.
func MapValueObject[T Object](s *Service, name, key string, fields []Field, build func(map[string]any) (T, error), values func(T) map[string]any) error {
	ns, _, e := ParseClarkNotation(name)
	if e != nil {
		return e
	}
	if s.roots == nil {
		s.roots = map[string]string{}
	}
	if s.ClassMap == nil {
		s.ClassMap = ClassMap{}
	}
	if s.ElementMap == nil {
		s.ElementMap = ElementMap{}
	}
	s.roots[key] = name
	byName := map[string]Field{}
	for _, f := range fields {
		byName["{"+ns+"}"+f.Name] = f
	}
	s.ElementMap[name] = func(r *Reader) (any, error) {
		m := map[string]any{}
		for _, p := range r.n.parts {
			if p.child == nil {
				continue
			}
			f, ok := byName[p.child.name]
			if !ok {
				continue
			}
			el, err := r.child(p.child).Parse()
			if err != nil {
				return nil, err
			}
			if f.Repeated {
				a, _ := m[f.Name].([]any)
				m[f.Name] = append(a, el.Value)
			} else {
				m[f.Name] = el.Value
			}
		}
		return build(m)
	}
	s.ClassMap[key] = func(w *Writer, x any) error {
		v, ok := x.(T)
		if !ok {
			return ErrArgument
		}
		m := values(v)
		for _, f := range fields {
			val := m[f.Name]
			if val == nil {
				continue
			}
			n := "{" + ns + "}" + f.Name
			if a, ok := val.([]any); ok {
				if err := w.WriteRepeatingElements(n, a); err != nil {
					return err
				}
			} else if err := w.WriteElement(n, val); err != nil {
				return err
			}
		}
		return nil
	}
	return nil
}

// WriteValueObject finds the registered root for an application object.
func (s Service) WriteValueObject(o Object) (string, error) {
	name, ok := s.roots[o.XMLClass()]
	if !ok {
		return "", fmt.Errorf("%w: register the object first", ErrArgument)
	}
	return s.Write(name, o)
}
