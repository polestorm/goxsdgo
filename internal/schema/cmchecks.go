package schema

// Kontrole modeli zawartości (etap 4, ADR 0007).

// checkContentModel kompiluje model zawartości typu złożonego i sprawdza Unique Particle Attribution oraz Element
// Declarations Consistent (3.8.6).
func (l *loader) checkContentModel(ct *ComplexType) {
	switch ct.Content {
	case ContentEmpty:
		ct.Model = compileModel(nil, l.subst)
		return
	case ContentElementOnly, ContentMixed:
	default:
		return
	}
	m := compileModel(ct.Particle, l.subst)
	m.elementWins = l.cfg.XSD11
	if l.cfg.XSD11 {
		m.open = ct.OpenContent
		m.setWildcardContext(l.sch.Elements)
	}
	ct.Model = m
	if c := m.checkUPA(); c != nil {
		l.errorf(CodeNonambig, ct.Pos, "the content model of %s is ambiguous: %s", typeLabel(ct), c.describe())
	}
	l.checkEDC(ct)
}

// checkEDC sprawdza Element Declarations Consistent: deklaracje o tej samej nazwie w jednym modelu zawartości
// (wprost, pośrednio albo przez grupy podstawienia) mają ten sam nazwany typ.
func (l *loader) checkEDC(ct *ComplexType) {
	seen := map[QName]*ElementDecl{}
	reported := map[QName]bool{}
	var order []QName
	var wilds []*Wildcard
	visit := func(e *ElementDecl) {
		prev, ok := seen[e.Name]
		if !ok {
			seen[e.Name] = e
			order = append(order, e.Name)
			return
		}
		if prev == e || reported[e.Name] {
			return
		}
		if prev.Type == nil || e.Type == nil || prev.Type != e.Type || prev.Type.TypeName().Local == "" {
			reported[e.Name] = true
			l.errorf(CodeElementConsistent, ct.Pos, "the content model of %s declares %s more than once with different or anonymous types",
				typeLabel(ct), e.Name)
		} else if !equivalentTables(prev.TypeTable, e.TypeTable) {
			// XSD 1.1 (3.8.6.3, punkt 4): tabele typów obie nieobecne albo równoważne.
			reported[e.Name] = true
			l.errorf(CodeElementConsistent, ct.Pos, "the content model of %s declares %s more than once with type tables that are not equivalent",
				typeLabel(ct), e.Name)
		}
	}
	var walk func(p *Particle, depth int)
	walk = func(p *Particle, depth int) {
		if p == nil || depth > 1<<12 {
			return
		}
		switch t := p.Term.(type) {
		case *ElementDecl:
			visit(t)
			if t.Scope.Global {
				for _, m := range l.subst[t] {
					visit(m)
				}
			}
		case *ModelGroup:
			for _, k := range t.Particles {
				walk(k, depth+1)
			}
		case *Wildcard:
			if t.Process != ProcessSkip {
				wilds = append(wilds, t)
			}
		}
	}
	walk(ct.Particle, 0)
	if !l.cfg.XSD11 {
		return
	}
	// XSD 1.1 (3.8.6.3, drugi akapit): gdy symbol strict albo lax (także z otwartej treści) pasuje do nazwy Q
	// deklaracji z modelu i istnieje globalna deklaracja G o tej nazwie, tabele typów deklaracji Q i G są
	// równoważne (wild078, wild079, wild081). Kolejność nazw z modelu, więc komunikat jest powtarzalny.
	if oc := ct.OpenContent; oc != nil && oc.Wildcard != nil && oc.Wildcard.Process != ProcessSkip {
		wilds = append(wilds, oc.Wildcard)
	}
	if len(wilds) == 0 {
		return
	}
	for _, q := range order {
		e := seen[q]
		g := l.sch.Elements[q]
		if reported[q] || g == nil || g == e {
			continue
		}
		matched := false
		for _, w := range wilds {
			// ##defined wyklucza Q, bo G istnieje; ##definedSibling traktujemy tak samo (Q jest w modelu).
			if w.Namespaces.Allows(q.Space) && w.Namespaces.AllowsName(q) && !w.Namespaces.NotDefined && !w.Namespaces.NotSibling {
				matched = true
				break
			}
		}
		if matched && !equivalentTables(e.TypeTable, g.TypeTable) {
			reported[q] = true
			l.errorf(CodeElementConsistent, ct.Pos, "in the content model of %s a wildcard matches the global declaration %s, whose type table is not equivalent to that of the local declaration",
				typeLabel(ct), q)
		}
	}
}

// checkGroupRedefine sprawdza src-redefine.6.2.2: redefinicja grupy bez odwołania do siebie musi być poprawną
// restrykcją grupy oryginalnej.
func (l *loader) checkGroupRedefine(df *def) {
	if len(selfRefs(df.node, "group", df.name, l)) > 0 {
		return
	}
	gd, ok := df.comp.(*ModelGroupDef)
	if !ok || df.orig == nil {
		return
	}
	orig, ok := df.orig.comp.(*ModelGroupDef)
	if !ok || orig.Group == nil || gd.Group == nil {
		return
	}
	r := &Particle{MinOccurs: 1, MaxOccurs: 1, Term: gd.Group, Pos: gd.Pos}
	b := &Particle{MinOccurs: 1, MaxOccurs: 1, Term: orig.Group, Pos: orig.Pos}
	if l.cfg.XSD11 {
		// XSD 1.1, 4.2.4, punkt 6.2.2: grupa po redefinicji przyjmuje podzbiór ciągów elementów oryginału
		// (relacja na językach, jak 3.4.6.4 punkt 1); po limicie stanów reguły cząstek z XSD 1.0 (ADR 0016).
		model := func(p *Particle) *ContentModel {
			m := compileModel(p, l.subst)
			m.elementWins = true
			m.setWildcardContext(l.sch.Elements)
			return m
		}
		res := l.semanticRestricts(model(r), model(b), false)
		switch {
		case res.ok:
			return
		case !res.undecided:
			l.errorf(CodeRedefine+".6.2.2", df.node.pos(), "the redefined group %s does not accept a subset of the element sequences of the original: %s", df.name, res.why)
			return
		}
	}
	l.rs.why = ""
	if !l.rs.validRestriction(r, b) {
		l.errorf(CodeRedefine+".6.2.2", df.node.pos(), "the redefined group %s is not a valid restriction of the original: %s", df.name, l.rs.why)
	}
}
