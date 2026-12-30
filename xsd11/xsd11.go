// Package xsd11 provides the XPath engine that XML Schema 1.1 needs for assertions (xs:assert, the assertion
// facet xs:assertion) and type alternatives (xs:alternative), built on goxpath3go (XPath 2.0 as XML Schema 1.1
// requires, with the built-in types of XML Schema 1.1).
//
// The core module github.com/polestorm/goxsdgo has no XPath engine, so that programs that validate by XML
// Schema 1.0 do not carry one (ADR 0016). A program that validates by XML Schema 1.1 imports this module and
// passes its engine in the configuration:
//
//	cfg := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}
//	set, err := cfg.Compile(fsys, "schema.xsd")
//
// Like the rest of goxsdgo, the engine never reads files or goes to the network: fn:doc and
// fn:unparsed-text find no documents, and the expression sees only the element it is evaluated on.
package xsd11

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/polestorm/goxpath3go/xpath3"
	"github.com/polestorm/goxsdgo/xsd/xpath"
)

// XPath returns the XPath engine for xsd.Config.XPath. It may be shared by any number of schemas and goroutines.
func XPath() xpath.Engine { return engine{} }

type engine struct{}

var valueName = xpath3.Name{Local: "value"}

// Compile compiles an expression of a schema as XPath 2.0 (XML Schema 1.1, part 1, section 3.13.6.1). The test
// of a type alternative is compiled as full XPath 2.0 too, which the recommendation allows (section 3.12.6).
func (engine) Compile(src string, sc xpath.StaticContext) (xpath.Expr, error) {
	opts := xpath3.CompileOptions{Namespaces: xpath3.Namespaces(sc.Namespaces),
		DefaultElementNamespace: sc.DefaultElementNamespace, BaseURI: sc.BaseURI, Language: xpath3.LanguageXPath20}
	if sc.Value {
		opts.Variables = []xpath3.Name{valueName}
	}
	e, err := xpath3.Compile(src, opts)
	if err != nil {
		return nil, err
	}
	return &expr{e: e, value: sc.Value}, nil
}

// NewTree returns an empty tree whose root is one element (xpath3.BuildOptions.ElementRoot).
func (engine) NewTree(o xpath.TreeOptions) xpath.Tree {
	maxNodes, maxText := o.MaxNodes, o.MaxText
	if maxNodes <= 0 {
		maxNodes = math.MaxInt
	}
	if maxText <= 0 {
		maxText = math.MaxInt
	}
	return &tree{b: xpath3.NewBuilder(xpath3.BuildOptions{ElementRoot: true, MaxNodes: maxNodes, MaxText: maxText,
		URI: o.BaseURI})}
}

type expr struct {
	e     *xpath3.Expr
	value bool
}

func (x *expr) Evaluate(ctx context.Context, t xpath.Tree, value []xpath.Atomic, l xpath.Limits) (bool, error) {
	// The default collection is empty (XSD 1.1, part 1, 3.13.4.1): fn:collection() without a URI gives the empty
	// sequence. The limits go into a budget of this evaluation alone, so that its steps can be charged to the
	// budget of the document (ADR 0017).
	lim := xpath3.EvalOptions{MaxSteps: l.MaxSteps, MaxSequence: l.MaxSequence, MaxStringLength: l.MaxStringLength,
		MaxMemory: l.MaxMemory}
	if l.Budget != nil {
		if l.Budget.Steps <= 0 {
			return false, fmt.Errorf("%w: the evaluations of the document took all their steps", xpath.ErrLimit)
		}
		if lim.MaxSteps <= 0 {
			lim.MaxSteps = xpath3.DefaultMaxSteps
		}
		lim.MaxSteps = min(lim.MaxSteps, l.Budget.Steps)
	}
	budget := xpath3.NewBudget(lim)
	if l.Budget != nil {
		defer func() { l.Budget.Steps -= budget.Steps() }()
	}
	opts := xpath3.EvalOptions{Budget: budget, EmptyDefaultCollection: true}
	if x.value {
		seq := make(xpath3.Sequence, 0, len(value))
		for _, a := range value {
			at, err := atomic(a)
			if err != nil {
				return false, err
			}
			seq = append(seq, at)
		}
		opts.Variables = map[xpath3.Name]xpath3.Sequence{valueName: seq}
	}
	var item xpath3.Item
	if t != nil {
		tr, ok := t.(*tree)
		if !ok {
			return false, errors.New("xsd11: the tree was not made by this engine")
		}
		doc, err := tr.b.Document()
		if err != nil {
			return false, limit(err)
		}
		item = doc.Root()
	}
	ok, err := x.e.EvaluateBool(ctx, item, opts)
	if err != nil {
		return false, limit(err)
	}
	return ok, nil
}

// limit wraps xpath.ErrLimit around an error of goxpath3go that reports an exceeded limit.
func limit(err error) error {
	if xpath3.IsLimit(err) {
		return fmt.Errorf("%w: %v", xpath.ErrLimit, err)
	}
	return err
}

type tree struct{ b *xpath3.Builder }

func (t *tree) StartElement(space, local, prefix string, namespaces []xpath.Namespace) error {
	var decls []xpath3.Binding
	if len(namespaces) > 0 {
		decls = make([]xpath3.Binding, len(namespaces))
		for i, n := range namespaces {
			decls[i] = xpath3.Binding{Prefix: n.Prefix, URI: n.URI}
		}
	}
	return limit(t.b.StartElement(space, local, prefix, decls))
}

func (t *tree) Attribute(space, local, prefix, value string, nt xpath.NodeType) error {
	if err := t.b.Attribute(space, local, prefix, value); err != nil {
		return limit(err)
	}
	if nt.Type == "" {
		return nil
	}
	x, err := nodeType(nt)
	if err != nil {
		return err
	}
	return t.b.SetAttributeType(space, local, x)
}

func (t *tree) Text(s string) error { return limit(t.b.Text(s)) }

func (t *tree) EndElement(nt xpath.NodeType) error {
	if nt.Type != "" {
		x, err := nodeType(nt)
		if err != nil {
			return err
		}
		if err := t.b.SetElementType(x); err != nil {
			return err
		}
	}
	return limit(t.b.EndElement())
}

// nodeType converts what validation says about a node to goxpath3go's NodeType.
func nodeType(nt xpath.NodeType) (xpath3.NodeType, error) {
	var x xpath3.NodeType
	switch nt.Type {
	case "anyType":
		x.Type = xpath3.TypeAnyType
	case "anySimpleType":
		x.Type = xpath3.TypeAnySimpleType
	case "untyped":
		x.Type = xpath3.TypeUntyped
	default:
		t, ok := xpath3.TypeByName(nt.Type)
		if !ok {
			return x, fmt.Errorf("xsd11: unknown type annotation xs:%s", nt.Type)
		}
		x.Type = t
	}
	switch nt.Kind {
	case xpath.Typed:
		x.Kind = xpath3.ValueTyped
	case xpath.Absent:
		x.Kind = xpath3.ValueAbsent
	default:
		x.Kind = xpath3.ValueUntyped
	}
	x.Nilled = nt.Nilled
	if nt.Kind == xpath.Typed {
		x.Value = make([]xpath3.Atomic, 0, len(nt.Value))
		for _, a := range nt.Value {
			at, err := atomic(a)
			if err != nil {
				return x, err
			}
			x.Value = append(x.Value, at)
		}
	}
	return x, nil
}

// atomic converts an atomic value from its type name and canonical lexical form. A value of xs:anySimpleType
// (a type that is not atomic) becomes xs:untypedAtomic, as in XDM (section 3.3.1.2).
func atomic(a xpath.Atomic) (xpath3.Atomic, error) {
	switch a.Type {
	case "", "anySimpleType", "untypedAtomic":
		return xpath3.UntypedAtomic(a.Lexical), nil
	case "QName", "NOTATION":
		prefix, local, ok := strings.Cut(a.Lexical, ":")
		if !ok {
			prefix, local = "", a.Lexical
		}
		q := xpath3.QName(a.Namespace, local, prefix)
		if a.Type == "NOTATION" {
			return q.Cast(xpath3.TypeNOTATION)
		}
		return q, nil
	}
	t, ok := xpath3.TypeByName(a.Type)
	if !ok {
		return xpath3.Atomic{}, fmt.Errorf("xsd11: unknown atomic type xs:%s", a.Type)
	}
	return xpath3.UntypedAtomic(a.Lexical).Cast(t)
}
