package xml

import "testing"

func FuzzParse(f *testing.F) {
	for _, s := range []string{"<r/>", "<x a='1'/>", "<a xmlns='urn:x'><b/></a>", "<!DOCTYPE r><r/>", "<r><![CDATA[hi]]></r>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { _, _ = (Service{}).Parse(s) })
}
func FuzzFragment(f *testing.F) {
	f.Add("<x>hi</x>")
	f.Add("<a/>text")
	f.Fuzz(func(t *testing.T, s string) { _, _ = (Service{}).Write("root", XMLFragment(s)) })
}
