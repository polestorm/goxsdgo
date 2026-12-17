package schema

// ·locally declared type· (XSD 1.1, część 1, 3.4.4.1): dla typu złożonego CTD i nazwy elementu typ deklaracji
// o tej nazwie zawartej w modelu CTD (wprost, pośrednio albo przez grupę podstawienia), a gdy takiej nie ma, typ
// z bazy CTD; dla anyType brak. Dla atrybutu tak samo z {attribute uses}. Walidacja sprawdza z tym punkt 5
// Element Locally Valid (Complex Type): typ dziecka albo atrybutu da się podstawić za ten typ.

// computeLocalTypes liczy mapy typów lokalnych wszystkich typów złożonych (po skompilowaniu modeli).
func (l *loader) computeLocalTypes() {
	done := map[*ComplexType]bool{}
	var walk func(ct *ComplexType)
	walk = func(ct *ComplexType) {
		if done[ct] || ct == anyType {
			return
		}
		done[ct] = true
		elems := map[QName]Type{}
		attrs := map[QName]*SimpleType{}
		if m := ct.Model; m != nil {
			leaves := m.leaves
			if m.all != nil {
				leaves = m.all.leaves
			}
			for _, lf := range leaves {
				for _, e := range lf.members {
					if _, ok := elems[e.Name]; !ok && e.Type != nil {
						elems[e.Name] = e.Type
					}
				}
			}
		}
		for _, u := range ct.Attributes {
			if _, ok := attrs[u.Decl.Name]; !ok && u.Decl.Type != nil {
				attrs[u.Decl.Name] = u.Decl.Type
			}
		}
		if base, ok := ct.Base.(*ComplexType); ok && base != ct {
			walk(base)
			for q, t := range base.LocalElementTypes {
				if _, ok := elems[q]; !ok {
					elems[q] = t
				}
			}
			for q, t := range base.LocalAttributeTypes {
				if _, ok := attrs[q]; !ok {
					attrs[q] = t
				}
			}
		}
		ct.LocalElementTypes, ct.LocalAttributeTypes = elems, attrs
	}
	for _, ct := range l.sch.ComplexTypes {
		walk(ct)
	}
}
