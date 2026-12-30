// Port of sabre/xml 4.1.3 (BSD-3-Clause). See NOTICE.
package xml

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

const xmlNS = "http://www.w3.org/XML/1998/namespace"

type part struct {
	child *node
	text  string
	cdata bool
}
type node struct {
	name                string
	attrs               Attributes
	parts               []part
	empty               bool
	inner               string
	start, content, end int
	prefix              string
	prefixes            []string
	declarations        Attributes
}
type frame struct {
	n      *node
	raw    xml.Name
	start  int
	before map[string]string
}

var declaration = regexp.MustCompile(`^<\?xml\s+version\s*=\s*(?:"1\.[0-9]+"|'1\.[0-9]+')(?:\s+encoding\s*=\s*(?:"[A-Za-z][A-Za-z0-9._-]*"|'[A-Za-z][A-Za-z0-9._-]*'))?(?:\s+standalone\s*=\s*(?:"(?:yes|no)"|'(?:yes|no)'))?\s*$`)

func decode(data string) (string, error) {
	data = strings.TrimPrefix(data, "\xef\xbb\xbf")
	if strings.HasPrefix(data, "\xff\xfe") || strings.HasPrefix(data, "\xfe\xff") {
		return unicode.UTF16(unicode.BigEndian, unicode.ExpectBOM).NewDecoder().String(data)
	}
	if strings.HasPrefix(data, "<?xml") && len(data) > 5 && strings.IndexByte(" \t\r\n", data[5]) >= 0 {
		decl, _, ok := strings.Cut(data, "?>")
		if !ok || !declaration.MatchString(decl) {
			return "", fmt.Errorf("%w: invalid XML declaration", ErrParse)
		}
		if _, rest, ok := strings.Cut(decl, "encoding"); ok {
			rest = strings.TrimLeft(rest, " \t\r\n=")
			if len(rest) < 2 {
				return "", ErrParse
			}
			enc, _, _ := strings.Cut(rest[1:], rest[:1])
			switch strings.ToLower(enc) {
			case "iso-8859-1":
				return charmap.ISO8859_1.NewDecoder().String(data)
			case "windows-1252":
				return charmap.Windows1252.NewDecoder().String(data)
			case "utf-8", "us-ascii":
			default:
				return "", fmt.Errorf("%w: unsupported encoding", ErrParse)
			}
		}
	}
	if !utf8.ValidString(data) {
		return "", ErrParse
	}
	return data, nil
}
func parse(data string, l Limits) (*node, error) {
	if len(data) > l.MaxBytes {
		return nil, fmt.Errorf("%w: bytes", ErrLimit)
	}
	data, e := decode(data)
	if e != nil {
		return nil, e
	}
	data, e = prepare(data, l.MaxAttributes)
	if e != nil {
		return nil, e
	}
	d := xml.NewDecoder(strings.NewReader(data))
	d.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	ns := map[string]string{"xml": xmlNS, "": ""}
	var stack []frame
	var root *node
	remaining := l.MaxExpandedBytes
	expand := func(n xml.Name, attr bool) (string, error) {
		if n.Local == "" || strings.Contains(n.Local, ":") {
			return "", ErrParse
		}
		if attr && n.Space == "" {
			return n.Local, nil
		}
		u, ok := ns[n.Space]
		if !ok {
			return "", fmt.Errorf("%w: undeclared prefix", ErrParse)
		}
		size := len(u) + len(n.Local) + 2
		if size > remaining {
			return "", fmt.Errorf("%w: expanded names", ErrLimit)
		}
		remaining -= size
		return "{" + u + "}" + n.Local, nil
	}
	for {
		start := int(d.InputOffset())
		tok, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrParse, err)
		}
		raw := data[start:d.InputOffset()]
		if l.MaxNodes == 0 {
			return nil, fmt.Errorf("%w: nodes", ErrLimit)
		}
		l.MaxNodes--
		var parent *node
		if len(stack) > 0 {
			parent = stack[len(stack)-1].n
		}
		switch t := tok.(type) {
		case xml.Directive:
			return nil, fmt.Errorf("%w: declarations disabled", ErrParse)
		case xml.ProcInst:
			if strings.EqualFold(t.Target, "xml") && (start != 0 || t.Target != "xml") {
				return nil, ErrParse
			}
		case xml.StartElement:
			if len(stack) >= l.MaxDepth || len(t.Attr) > l.MaxAttributes {
				return nil, fmt.Errorf("%w: depth or attributes", ErrLimit)
			}
			n := &node{start: start, content: int(d.InputOffset()), prefix: t.Name.Space, empty: strings.HasSuffix(raw, "/>")}
			f := frame{n: n, raw: t.Name, start: int(d.InputOffset()), before: map[string]string{}}
			for _, a := range t.Attr {
				p := a.Name.Local
				if a.Name.Space == "" && p == "xmlns" {
					p = ""
				} else if a.Name.Space != "xmlns" {
					continue
				}
				if _, dup := f.before[p]; dup || p == "xmlns" || (p == "xml") != (a.Value == xmlNS) || a.Value == "http://www.w3.org/2000/xmlns/" || (p != "" && a.Value == "") {
					return nil, ErrParse
				}
				if _, ok := ns[p]; !ok && len(ns)-2 >= l.MaxNamespaces {
					return nil, fmt.Errorf("%w: namespaces", ErrLimit)
				}
				n.declarations = append(n.declarations, Attribute{p, a.Value})
				f.before[p] = ns[p]
				ns[p] = a.Value
			}
			n.name, e = expand(t.Name, false)
			if e != nil {
				return nil, e
			}
			seen := map[string]bool{}
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" || a.Name.Space == "" && a.Name.Local == "xmlns" {
					continue
				}
				k, err := expand(a.Name, true)
				if err != nil {
					return nil, err
				}
				if seen[k] {
					return nil, fmt.Errorf("%w: duplicate attribute", ErrParse)
				}
				seen[k] = true
				n.prefixes = append(n.prefixes, a.Name.Space)
				n.attrs = append(n.attrs, Attribute{k, a.Value})
			}
			if parent != nil {
				parent.parts = append(parent.parts, part{child: n})
			} else if root != nil {
				return nil, ErrParse
			} else {
				root = n
			}
			stack = append(stack, f)
		case xml.EndElement:
			if parent == nil {
				return nil, ErrParse
			}
			f := stack[len(stack)-1]
			if t.Name != f.raw {
				return nil, ErrParse
			}
			parent.end = int(d.InputOffset())
			if !parent.empty {
				parent.inner = data[f.start:start]
			}
			for k, v := range f.before {
				if k != "" && v == "" {
					delete(ns, k)
				} else {
					ns[k] = v
				}
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			cd := strings.HasPrefix(raw, "<![CDATA[")
			if parent == nil {
				if cd || strings.Trim(string(t), " \r\n\t") != "" {
					return nil, ErrParse
				}
				continue
			}
			parent.parts = append(parent.parts, part{text: string(t), cdata: cd})
		}
	}
	if root == nil || len(stack) != 0 {
		return nil, fmt.Errorf("%w: missing or incomplete root", ErrParse)
	}
	return root, nil
}

// Normalize literal attribute whitespace before decoding references. Count
// attributes before RawToken allocates its attribute slice.
func prepare(data string, maxAttrs int) (string, error) {
	data = strings.ReplaceAll(strings.ReplaceAll(data, "\r\n", "\n"), "\r", "\n")
	var changed []byte
	for i := 0; i < len(data); {
		next := strings.IndexByte(data[i:], '<')
		if next < 0 {
			break
		}
		i += next
		var end string
		var skip int
		switch {
		case strings.HasPrefix(data[i:], "<!--"):
			end = "-->"
			skip = 4
		case strings.HasPrefix(data[i:], "<![CDATA["):
			end = "]]>"
			skip = 9
		case strings.HasPrefix(data[i:], "<?"):
			end = "?>"
			skip = 2
		case strings.HasPrefix(data[i:], "<!"):
			return "", fmt.Errorf("%w: declarations disabled", ErrParse)
		}
		if end != "" {
			i += skip
			offset := strings.Index(data[i:], end)
			if offset < 0 {
				return "", ErrParse
			}
			i += offset + len(end)
			continue
		}
		var quote byte
		count := 0
		i++
		for i < len(data) {
			c := data[i]
			i++
			if quote != 0 {
				if c == quote {
					quote = 0
					if i < len(data) && strings.IndexByte(" \n\t/>?", data[i]) < 0 {
						return "", fmt.Errorf("%w: missing space between attributes", ErrParse)
					}
				} else if c == '\n' || c == '\t' {
					if changed == nil {
						changed = []byte(data)
					}
					changed[i-1] = ' '
				}
				continue
			}
			if c == '>' {
				break
			}
			if c == '=' {
				count++
				if count > maxAttrs {
					return "", fmt.Errorf("%w: attributes", ErrLimit)
				}
			}
			if c == 34 || c == 39 {
				quote = c
			}
		}
	}
	if changed != nil {
		return string(changed), nil
	}
	return data, nil
}
