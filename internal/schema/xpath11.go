package schema

import (
	"strings"

	"github.com/polestorm/goxsdgo/xsd/xpath"
)

// Wyrażenia XPath XSD 1.1 (ADR 0016, etap 11.4): asercje (xs:assert, faseta xs:assertion) i testy alternatyw typów
// (xs:alternative). Rdzeń nie ma silnika XPath; kompiluje je silnik z Config.XPath (moduł xsd11).

// Assertion to asercja (3.13): {test} jako źródło i wyrażenie skompilowane przez silnik.
type Assertion struct {
	Test string
	Expr xpath.Expr
	Pos  Position
}

// staticContext składa kontekst statyczny wyrażenia z elementu n (XML Representation of Assertion Schema
// Components, 3.13.2): przestrzenie nazw w zasięgu n, domyślna przestrzeń z xpathDefaultNamespace elementu n
// albo elementu schema, adres bazowy dokumentu.
func (l *loader) staticContext(n *node) xpath.StaticContext {
	sc := xpath.StaticContext{Namespaces: map[string]string{}, BaseURI: n.doc.path}
	seen := map[string]bool{}
	for x := n; x != nil; x = x.parent {
		for i := len(x.bindings) - 1; i >= 0; i-- {
			b := x.bindings[i]
			if seen[b.Prefix] {
				continue
			}
			seen[b.Prefix] = true
			if b.Prefix != "" && b.URI != "" {
				sc.Namespaces[b.Prefix] = b.URI
			}
		}
	}
	sc.DefaultElementNamespace = l.xpathDefaultNamespace(n)
	return sc
}

// xpathDefaultNamespace rozwiązuje xpathDefaultNamespace elementu n albo, gdy go nie ma, elementu schema
// (3.13.2: ##defaultNamespace to domyślna przestrzeń w zasięgu n, ##targetNamespace docelowa przestrzeń dokumentu,
// ##local brak przestrzeni). Bez atrybutu: brak przestrzeni.
func (l *loader) xpathDefaultNamespace(n *node) string {
	v, ok := n.attr("xpathDefaultNamespace")
	if !ok {
		v, ok = n.doc.root.attr("xpathDefaultNamespace")
	}
	if !ok {
		return ""
	}
	switch v = collapse(v); v {
	case "##defaultNamespace":
		ns, _ := n.lookupPrefix("")
		return ns
	case "##targetNamespace":
		return n.doc.tns
	case "##local":
		return ""
	}
	return v
}

// compileXPath kompiluje wyrażenie z atrybutu attr elementu n. code to kod błędu statycznego wyrażenia
// (as-props-correct.2 dla asercji, ta-props-correct.2 dla alternatyw). Bez silnika zgłasza xsd11-xpath-engine
// i zwraca nil.
func (l *loader) compileXPath(n *node, attr, code string, sc xpath.StaticContext) xpath.Expr {
	src, _ := n.attr(attr)
	if l.cfg.XPath == nil {
		l.errorf(CodeXPathEngine, n.pos(), "xs:%s needs an XPath engine; set xsd.Config.XPath (module github.com/polestorm/goxsdgo/xsd11)", n.local)
		return nil
	}
	e, err := l.cfg.XPath.Compile(src, sc)
	if err != nil {
		l.errorf(code, n.attrPos(attr), "the expression %q of xs:%s is not valid XPath: %v", abbreviateXPath(src), n.local, err)
		return nil
	}
	return e
}

// assertions buduje asercje z dzieci xs:assert (albo xs:assertion dla fasety) elementu der w kolejności dokumentu.
func (l *loader) assertions(der *node, local string) []*Assertion {
	var out []*Assertion
	for _, k := range der.kids {
		if k.space != NamespaceXSD || k.local != local {
			continue
		}
		sc := l.staticContext(k)
		sc.Value = true
		test, _ := k.attr("test")
		out = append(out, &Assertion{Test: test, Expr: l.compileXPath(k, "test", CodeAssertionProps+".2", sc), Pos: k.pos()})
	}
	return out
}

// buildComplexAssertions ustala {assertions} typu złożonego (3.4.2.6): asercje typu bazowego (złożonego), potem
// asercje z dzieci xs:assert elementu complexType, restriction albo extension.
func (l *loader) buildComplexAssertions(n *node, ct *ComplexType) {
	der := n
	for _, k := range []string{"simpleContent", "complexContent"} {
		if c := n.kid(k); c != nil {
			if d := c.kid("restriction"); d != nil {
				der = d
			} else if d := c.kid("extension"); d != nil {
				der = d
			}
		}
	}
	var out []*Assertion
	if b, ok := ct.Base.(*ComplexType); ok && b != ct {
		out = append(out, b.Assertions...)
	}
	own := l.assertions(der, "assert")
	if len(own) == 0 {
		ct.Assertions = out
		return
	}
	ct.Assertions = append(out[:len(out):len(out)], own...)
}

// abbreviateXPath skraca wyrażenie do komunikatu.
func abbreviateXPath(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 80 {
		return s[:77] + "..."
	}
	return s
}
