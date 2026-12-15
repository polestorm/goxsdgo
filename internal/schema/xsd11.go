package schema

import "strings"

// Tryb XSD 1.1 (ADR 0016). Etap 11.1: konstrukcje 1.1 bez implementacji są odrzucane jako errors.ErrUnsupported,
// żeby schemat 1.1 nigdy nie dostał werdyktu z reguł 1.0 (ani „błędny”, ani „poprawny” po pominięciu konstrukcji).

// NamespaceVC to przestrzeń nazw atrybutów warunkowego włączania (XSD 1.1, część 1, 4.2.1).
const NamespaceVC = "http://www.w3.org/2007/XMLSchema-versioning"

// unsupported11Elements to elementy XSD 1.1 bez implementacji w trybie 1.1.
var unsupported11Elements = map[string]bool{
	"assert": true, "assertion": true, "alternative": true, "override": true, "openContent": true,
	"defaultOpenContent": true,
}

// unsupported11Attrs to atrybuty bez przestrzeni nazw na elementach XSD, które wprowadza XSD 1.1, z elementami,
// na których je wprowadza ("" znaczy: na każdym).
var unsupported11Attrs = map[string]string{
	"defaultAttributes": "schema", "xpathDefaultNamespace": "", "defaultAttributesApply": "",
	"notQName": "", "notNamespace": "", "inheritable": "attribute",
}

// unsupported11Types to typy wbudowane XSD 1.1 bez implementacji: xs:error (część 1, 3.16.7.3, etap 11.4).
// Typy z części 2 (anyAtomicType, dateTimeStamp, dayTimeDuration, yearMonthDuration) działają od etapu 11.2;
// precisionDecimal nie należy do rekomendacji, więc jest zwykłym nieznanym typem (src-resolve).
var unsupported11Types = map[string]bool{
	"error": true,
}

// check11 szuka w dokumencie schematu konstrukcji XSD 1.1, których tryb 1.1 jeszcze nie obsługuje.
func (l *loader) check11(n *node) {
	if l.unsupported != nil {
		return
	}
	if n.space == NamespaceXSD {
		if n.is("appinfo") || n.is("documentation") {
			return
		}
		if unsupported11Elements[n.local] {
			l.unsupported11(n, "xs:"+n.local)
			return
		}
		for _, a := range n.attrs {
			switch {
			case a.space == NamespaceVC:
				l.unsupported11(n, "vc:"+a.local)
				return
			case a.space != "":
			case a.local == "targetNamespace" && (n.is("element") || n.is("attribute")):
				l.unsupported11(n, "targetNamespace on a local declaration")
				return
			default:
				if on, ok := unsupported11Attrs[a.local]; ok && (on == "" || n.is(on)) {
					l.unsupported11(n, a.local)
					return
				}
				if t, ok := l.typeRef11(n, a.local, a.value); ok {
					l.unsupported11(n, "built-in type xs:"+t)
					return
				}
			}
		}
	}
	for _, k := range n.kids {
		l.check11(k)
	}
}

// typeRef11 mówi, czy atrybut wskazuje typ wbudowany dodany w XSD 1.1.
func (l *loader) typeRef11(n *node, attr, v string) (string, bool) {
	switch attr {
	case "type", "base", "itemType":
	case "memberTypes":
		for _, f := range strings.Fields(v) {
			if t, ok := l.typeRef11(n, "type", f); ok {
				return t, true
			}
		}
		return "", false
	default:
		return "", false
	}
	q, ok := l.qname(n, v)
	if ok && q.Space == NamespaceXSD && unsupported11Types[q.Local] {
		return q.Local, true
	}
	return "", false
}

func (l *loader) unsupported11(n *node, what string) {
	l.unsupported = &Error{Code: CodeUnsupported11, Pos: n.pos(), Cause: errUnsupported,
		Message: what + " (XSD 1.1) is not supported yet"}
}
