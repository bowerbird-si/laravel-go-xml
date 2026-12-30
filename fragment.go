// Port of sabre/xml 4.1.3 (BSD-3-Clause). See NOTICE.
package xml

import "strings"

// A detached subtree needs the inherited bindings used by its descendants.
func inherited(root *node) Attributes {
	declared := map[string]int{"xml": 1}
	var extra Attributes
	use := func(prefix, name string) {
		if declared[prefix] > 0 {
			return
		}
		u, _, e := ParseClarkNotation(name)
		if e == nil && u != "" {
			extra = append(extra, Attribute{prefix, u})
			declared[prefix]++
		}
	}
	var walk func(*node)
	walk = func(n *node) {
		for _, a := range n.declarations {
			declared[a.Name]++
		}
		use(n.prefix, n.name)
		for i, a := range n.attrs {
			if n.prefixes[i] != "" {
				use(n.prefixes[i], a.Name)
			}
		}
		for _, p := range n.parts {
			if p.child != nil {
				walk(p.child)
			}
		}
		for _, a := range n.declarations {
			declared[a.Name]--
		}
	}
	walk(root)
	return extra
}
func fragmentMarkup(n *node) string {
	var b strings.Builder
	last := n.content
	for _, p := range n.parts {
		c := p.child
		if c == nil {
			continue
		}
		b.WriteString(n.inner[last-n.content : c.start-n.content])
		name := strings.SplitN(c.name, "}", 2)[1]
		if c.prefix != "" {
			name = c.prefix + ":" + name
		}
		b.WriteString("<" + name)
		write := func(k, v string) { b.WriteString(" " + k + "=\"" + attrEscape.Replace(v) + "\"") }
		for _, list := range []Attributes{c.declarations, inherited(c)} {
			for _, d := range list {
				k := "xmlns"
				if d.Name != "" {
					k += ":" + d.Name
				}
				write(k, d.Value)
			}
		}
		for i, a := range c.attrs {
			k := a.Name
			if prefix := c.prefixes[i]; prefix != "" {
				_, local, _ := ParseClarkNotation(k)
				k = prefix + ":" + local
			}
			write(k, a.Value)
		}
		if c.inner == "" {
			b.WriteString("/>")
		} else {
			b.WriteString(">" + c.inner + "</" + name + ">")
		}
		last = c.end
	}
	b.WriteString(n.inner[last-n.content:])
	return b.String()
}
