// Port of sabre/xml 4.1.3 (BSD-3-Clause). See NOTICE.
package xml

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// Version identifies the Go package.
const Version = "0.1.0"

// Error classes for errors.Is.
var (
	ErrParse    = errors.New("XML parse error")
	ErrLimit    = errors.New("XML limit exceeded")
	ErrArgument = errors.New("invalid XML argument")
	ErrRoot     = errors.New("unexpected root element")
)

// Limits caps document processing. Missing fields take their defaults.
type Limits struct{ MaxBytes, MaxDepth, MaxNodes, MaxAttributes, MaxNamespaces, MaxExpandedBytes int }

func (l Limits) defaults() Limits {
	if l.MaxBytes <= 0 {
		l.MaxBytes = 8 << 20
	}
	if l.MaxDepth <= 0 || l.MaxDepth > 128 {
		l.MaxDepth = 128
	}
	if l.MaxNodes <= 0 {
		l.MaxNodes = 100000
	}
	if l.MaxAttributes <= 0 {
		l.MaxAttributes = 1024
	}
	if l.MaxNamespaces <= 0 {
		l.MaxNamespaces = 256
	}
	if l.MaxExpandedBytes <= 0 {
		l.MaxExpandedBytes = 32 << 20
	}
	return l
}

// Attribute pairs a name and a value. Namespace maps use Name for URI and Value for prefix.
type Attribute struct{ Name, Value string }

// Attributes preserves the caller's order.
type Attributes []Attribute

// Element is the name, attributes and deserialized value from Reader.
type Element struct {
	Name       string
	Attributes Attributes
	Value      any
}

// Deserializer interprets one element. Use Reader.ParseInnerTree for the default.
type Deserializer func(*Reader) (any, error)

// ElementMap selects deserializers by Clark name.
type ElementMap map[string]Deserializer

// Serializable implements Sabre's XmlSerializable.
type Serializable interface{ XMLSerialize(*Writer) error }

// Serializer writes custom content.
type Serializer func(*Writer) error

// ClassMap selects a serializer by an explicit application type key.
type ClassMap map[string]func(*Writer, any) error

// Object supplies the class key for ClassMap.
type Object interface{ XMLClass() string }

// Context configures a reader or writer.
type Context struct {
	ElementMap   ElementMap
	NamespaceMap Attributes
	ClassMap     ClassMap
	ContextURI   string
	Limits       Limits
}
type scope struct {
	Context
	stack []Context
}

// PushContext saves the maps and URI before a local override.
func (s *scope) PushContext() {
	s.stack = append(s.stack, s.clone())
}
func (c Context) clone() Context {
	c.ClassMap = maps.Clone(c.ClassMap)
	c.ElementMap = maps.Clone(c.ElementMap)
	c.NamespaceMap = slices.Clone(c.NamespaceMap)
	return c
}

// PopContext restores a saved context.
func (s *scope) PopContext() error {
	n := len(s.stack)
	if n == 0 {
		return fmt.Errorf("%w: empty context stack", ErrArgument)
	}
	s.Context = s.stack[n-1]
	s.stack = s.stack[:n-1]
	return nil
}

// Service is the entry point. Its zero value uses default limits.
type Service struct {
	Context
	roots map[string]string
}

// NewService initializes mutable registries.
func NewService() *Service {
	return &Service{Context: Context{ElementMap: ElementMap{}, ClassMap: ClassMap{}}}
}

// ParseClarkNotation splits "{uri}local".
func ParseClarkNotation(s string) (string, string, error) {
	ns, local, ok := strings.Cut(s, "}")
	if !ok || !strings.HasPrefix(ns, "{") || strings.Contains(local, "\n") {
		return "", "", fmt.Errorf("%w: expected {namespace}local", ErrArgument)
	}
	return ns[1:], local, nil
}
func clark(n string) string {
	if strings.HasPrefix(n, "{") {
		return n
	}
	return "{}" + n
}

// GetReader validates a complete document before dispatching callbacks. The reader has its own copy of the maps.
func (s Service) GetReader(data string) (*Reader, error) {
	n, e := parse(data, s.Limits.defaults())
	if e != nil {
		return nil, e
	}
	return &Reader{scope: &scope{Context: s.clone()}, n: n}, nil
}

// Parse returns the root value. GetReader followed by Parse also gives its name and attributes.
func (s Service) Parse(data string) (any, error) {
	r, e := s.GetReader(data)
	if e != nil {
		return nil, e
	}
	el, e := r.Parse()
	return el.Value, e
}

// ParseStream reads at most the configured size plus one byte.
func (s Service) ParseStream(in io.Reader) (any, error) {
	m := int64(s.Limits.defaults().MaxBytes)
	b, e := io.ReadAll(io.LimitReader(in, min(m, 1<<63-2)+1))
	if e != nil {
		return nil, fmt.Errorf("read XML: %w", e)
	}
	return s.Parse(string(b))
}

// Expect accepts plain or Clark root names.
func (s Service) Expect(data string, names ...string) (any, error) {
	r, e := s.GetReader(data)
	if e != nil {
		return nil, e
	}
	el, e := r.Parse()
	if e != nil {
		return nil, e
	}
	for _, n := range names {
		if clark(n) == el.Name {
			return el.Value, nil
		}
	}
	return nil, fmt.Errorf("%w: received %s", ErrRoot, el.Name)
}

// URI resolves a relative reference against ContextURI.
type URI string

func resolve(base, ref string) (URI, error) {
	u, e := url.Parse(ref)
	if e != nil {
		return "", e
	}
	if base == "" && u.IsAbs() {
		return URI(ref), nil
	}
	b, e := url.Parse(base)
	if e != nil {
		return "", e
	}
	return URI(b.ResolveReference(u).String()), nil
}

// Decode adapts a typed XML constructor to an ElementMap entry.
func Decode[T any](read func(*Reader) (T, error)) Deserializer {
	return func(r *Reader) (any, error) { return read(r) }
}

// RegisterClass installs a typed classMap serializer for application objects.
func RegisterClass[T Object](s *Service, key string, write func(*Writer, T) error) {
	if s.ClassMap == nil {
		s.ClassMap = ClassMap{}
	}
	s.ClassMap[key] = func(w *Writer, v any) error {
		x, ok := v.(T)
		if !ok {
			return fmt.Errorf("%w: class key %q does not match %T", ErrArgument, key, v)
		}
		return write(w, x)
	}
}
