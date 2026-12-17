package schema

import (
	"strings"

	"github.com/polestorm/goxsdgo/internal/datatypes"
)

// Warunkowe włączanie (XSD 1.1, część 1, 4.2.2): zanim dokument schematu stanie się źródłem składników, tryb 1.1
// usuwa z niego elementy, których atrybuty vc: nie pasują do procesora, razem z ich atrybutami i potomkami.
// Dalsze reguły (schemat dla schematów, składniki) widzą już tylko wynik ci(S1).

// facets11 to aspekty z przestrzeni XSD znane procesorowi 1.1 (nazwy elementów aspektów, 4.2.2, uwaga o nazwach).
// assertion jest znana zawsze: bez silnika XPath (Config.XPath) schemat z nią kończy się błędem
// CodeXPathEngine, a nie innym werdyktem po cichym usunięciu fragmentu.
var facets11 = map[string]bool{
	"enumeration": true, "explicitTimezone": true, "fractionDigits": true, "length": true, "maxExclusive": true,
	"maxInclusive": true, "maxLength": true, "minExclusive": true, "minInclusive": true, "minLength": true,
	"pattern": true, "totalDigits": true, "whiteSpace": true, "assertion": true,
}

// conditionalInclusion wykonuje ci(S1) na drzewie dokumentu path. Gdy pominięty jest sam element xs:schema,
// zostaje z niego pusty element z atrybutami targetNamespace, vc:minVersion i vc:maxVersion.
func (l *loader) conditionalInclusion(root *node, path string) {
	if l.ignored(root, path) {
		var keep []nodeAttr
		for _, a := range root.attrs {
			if a.space == "" && a.local == "targetNamespace" ||
				a.space == NamespaceVC && (a.local == "minVersion" || a.local == "maxVersion") {
				keep = append(keep, a)
			}
		}
		root.attrs, root.kids, root.text = keep, nil, false
		return
	}
	l.includeKids(root, path)
}

func (l *loader) includeKids(n *node, path string) {
	kept := n.kids[:0]
	for _, k := range n.kids {
		if l.ignored(k, path) {
			continue
		}
		l.includeKids(k, path)
		kept = append(kept, k)
	}
	clear(n.kids[len(kept):])
	n.kids = kept
}

// ignored mówi, czy element ma zostać pominięty według swoich atrybutów vc:, i zgłasza ich złe wartości
// (Conditional Inclusion Constraints, src-cip). Element ze złą wartością zostaje, a atrybut się nie liczy.
func (l *loader) ignored(n *node, path string) bool {
	skip := false
	for _, a := range n.attrs {
		if a.space != NamespaceVC {
			continue
		}
		pos := Position{Document: path, Line: a.line, Column: a.col}
		switch a.local {
		case "minVersion", "maxVersion":
			c, ok := cmpVersion11(a.value)
			if !ok {
				l.errorf(CodeConditionalInclusion+".1", pos, "vc:%s=%q is not a valid xs:decimal", a.local, a.value)
				continue
			}
			// c porównuje wartość z V = 1.1: pomijamy, gdy V < minVersion albo V ≥ maxVersion.
			if a.local == "minVersion" && c > 0 || a.local == "maxVersion" && c <= 0 {
				skip = true
			}
		case "typeAvailable", "typeUnavailable", "facetAvailable", "facetUnavailable":
			names, ok := l.vcQNames(n, a.value)
			if !ok {
				l.errorf(CodeConditionalInclusion+".2", pos, "vc:%s=%q is not a valid list of xs:QName", a.local, a.value)
				continue
			}
			known := l.typeKnown
			if strings.HasPrefix(a.local, "facet") {
				known = l.facetKnown
			}
			all := true
			for _, q := range names {
				all = all && known(q)
			}
			switch a.local {
			case "typeAvailable", "facetAvailable":
				// pominięty, gdy któregoś z wymienionych nie ma
				skip = skip || !all
			default:
				// pominięty, gdy są wszystkie wymienione (także przy pustej liście)
				skip = skip || all
			}
		}
	}
	return skip
}

// cmpVersion11 czyta wartość vc:minVersion albo vc:maxVersion jako xs:decimal i porównuje ją z wersją procesora
// V = 1.1 (4.2.2): -1, 0 albo 1, gdy wartość jest mniejsza, równa albo większa.
func cmpVersion11(v string) (int, bool) {
	v = collapse(v)
	if _, err := datatypes.Builtin("decimal").Validate(v, &datatypes.Context{}); err != nil {
		return 0, false
	}
	neg := strings.HasPrefix(v, "-")
	v = strings.TrimLeft(v, "+-")
	ip, fp, _ := strings.Cut(v, ".")
	ip = strings.TrimLeft(ip, "0")
	fp = strings.TrimRight(fp, "0")
	// Porównanie z 1.1 bez math/big: liczba ujemna (także -0) jest mniejsza; potem część całkowita bez zer
	// wiodących (dłuższa jest większa), a przy równej części całkowitej cyfry ułamka bez zer końcowych od lewej.
	switch {
	case neg || ip == "":
		return -1, true
	case len(ip) > 1:
		return 1, true
	case ip != "1":
		return strings.Compare(ip, "1"), true
	}
	return strings.Compare(fp, "1"), true
}

// vcQNames czyta listę xs:QName z atrybutu vc: na elemencie n; prefiks musi być związany.
func (l *loader) vcQNames(n *node, v string) ([]QName, bool) {
	var out []QName
	for _, f := range strings.Fields(v) {
		if !validQNameLexical(f, l.cfg.NameRules) {
			return nil, false
		}
		prefix, local, has := strings.Cut(f, ":")
		if !has {
			prefix, local = "", f
		}
		ns, ok := n.lookupPrefix(prefix)
		if !ok {
			return nil, false
		}
		out = append(out, QName{Space: ns, Local: local})
	}
	return out, true
}

// typeKnown mówi, czy q to typ znany procesorowi z góry (·automatically known·): typy wbudowane trybu 1.1.
func (l *loader) typeKnown(q QName) bool {
	if q.Space != NamespaceXSD {
		return false
	}
	initBuiltins()
	return q.Local == "anyType" || builtinTypes[q.Local] != nil || builtinTypes11[q.Local] != nil
}

// facetKnown mówi, czy q to aspekt obsługiwany przez procesor.
func (l *loader) facetKnown(q QName) bool {
	if q.Space != NamespaceXSD {
		return false
	}
	return facets11[q.Local]
}
