// Package xpath defines the interface between goxsdgo and an XPath engine, which XML Schema 1.1 needs for
// assertions (xs:assert), the assertion facet (xs:assertion) and type alternatives (xs:alternative).
//
// The core module of goxsdgo contains no XPath engine, so that programs that validate by XML Schema 1.0 do not
// carry one (ADR 0016). The module github.com/polestorm/goxsdgo/xsd11 implements Engine on goxpath3go; a caller
// that validates by XML Schema 1.1 passes it in xsd.Config.XPath. Without an engine, a schema that uses one of
// these constructs fails Compile with the code xsd11-xpath-engine.
//
// Like database/sql/driver, the package is for those who implement an engine; programs that only validate do
// not need it.
package xpath

import "context"

// Engine compiles the XPath expressions of a schema and makes the trees they are evaluated on.
//
// An Engine and the expressions it returns may be used from several goroutines at once: one compiled schema
// validates documents concurrently. A Tree is used by one goroutine.
type Engine interface {
	// Compile compiles the expression src with the static context sc. An error is a static error of the
	// expression; the schema is then invalid. Compile is called while a schema is compiled, once per
	// expression.
	Compile(src string, sc StaticContext) (Expr, error)
	// NewTree returns an empty tree. The validator adds one element to it, with its attributes and
	// descendants, in document order, and evaluates expressions with that element as the context item.
	NewTree(o TreeOptions) Tree
}

// TreeOptions describe a tree made by Engine.NewTree.
type TreeOptions struct {
	// MaxNodes and MaxText limit the tree (elements, attributes and text nodes; bytes of text and attribute
	// values); zero or a negative value means no limit. Exceeding one is an error for which
	// errors.Is(err, ErrLimit) holds.
	MaxNodes, MaxText int
	// BaseURI is the base URI in effect outside the tree's root element: the validated document's name
	// adjusted by the xml:base attributes of the root's ancestors. The root's own xml:base and those inside
	// the tree are in the tree as attributes; fn:base-uri combines them with BaseURI. Empty if the document
	// has no name.
	BaseURI string
}

// StaticContext is the static context of an expression (XML Schema 1.1, part 1, section 3.13.2).
type StaticContext struct {
	// Namespaces are the namespace bindings in scope on the schema element that holds the expression, as
	// prefix → namespace; the empty prefix is not included (it is DefaultElementNamespace's business).
	Namespaces map[string]string
	// DefaultElementNamespace is the namespace of unprefixed element and type names, from
	// xpathDefaultNamespace with ##defaultNamespace, ##targetNamespace and ##local already resolved; empty
	// for no namespace.
	DefaultElementNamespace string
	// BaseURI is the base URI of the schema element that holds the expression.
	BaseURI string
	// Value declares the variable $value of type xs:anyAtomicType*, which assertions (xs:assert and the
	// assertion facet) have (part 1, section 3.13.6.1); the tests of type alternatives have no variables.
	Value bool
	// TypeAlternative marks the test of a type alternative. XML Schema 1.1 requires only a subset of XPath 2.0
	// there (part 1, section 3.12.6); goxsdgo accepts full XPath 2.0, as the recommendation allows, so an engine
	// may ignore the field.
	TypeAlternative bool
}

// Expr is a compiled expression.
type Expr interface {
	// Evaluate evaluates the expression and returns its effective boolean value. The context item is the root
	// element of tree, which the validator has finished (its root element is closed), or absent when tree is
	// nil (the assertion facet). value is the value of $value when the static context declared it.
	//
	// A dynamic error is returned as an error; the validator treats it as false (an assertion not satisfied, a
	// type alternative not chosen), as XML Schema 1.1 requires. An error for which errors.Is(err, ErrLimit)
	// holds means that the evaluation exceeded a limit; it ends validation with xsd.ErrLimit and is not a
	// verdict on the document.
	Evaluate(ctx context.Context, tree Tree, value []Atomic, limits Limits) (bool, error)
}

// Tree is the data model instance of one element (XML Schema 1.1, part 1, sections 3.12.4 and 3.13.4.1): a tree
// without a document node, whose root is the element. The validator calls the methods in document order:
// StartElement, then the element's Attribute calls, then its children, then EndElement. A tree may be evaluated
// by several expressions, and is not changed by them.
type Tree interface {
	// StartElement opens an element. namespaces are the bindings to put on it: for the root element every
	// binding in scope (including the default namespace, as an empty prefix), for the others those the
	// element declares.
	StartElement(space, local, prefix string, namespaces []Namespace) error
	// Attribute adds an attribute to the element opened last, before its children.
	Attribute(space, local, prefix, value string, t NodeType) error
	// Text adds character data; adjacent calls form one text node. Comments and processing instructions are
	// not part of the tree (part 1, section 3.13.4.1, clause 1.2: excluded by default).
	Text(s string) error
	// EndElement closes the element opened last and gives it its type, which validation knows only at the end
	// of the element. The root element of an assertion's tree is closed untyped (part 1, section 3.13.4.1).
	EndElement(t NodeType) error
}

// Namespace is a namespace binding.
type Namespace struct{ Prefix, URI string }

// NodeType is what validation says about an element or an attribute: its type annotation and its typed value
// (XDM, sections 3.3.1.1 and 3.3.2). The zero NodeType is an untyped node: xs:untyped for an element,
// xs:untypedAtomic for an attribute, with the string value as the typed value.
type NodeType struct {
	// Type is the local name of the type annotation, a built-in type in the XML Schema namespace: the type
	// itself for a built-in type, the nearest built-in ancestor for a type the schema defines (xs:anyType for a
	// complex type). Empty means untyped.
	Type string
	// Kind says where the typed value comes from.
	Kind ValueKind
	// Value is the typed value when Kind is Typed: one atomic value, several for a list type, none for empty
	// content or a nilled element.
	Value []Atomic
	// Nilled marks an element with xsi:nil="true".
	Nilled bool
}

// ValueKind says where the typed value of a node comes from.
type ValueKind uint8

const (
	// Untyped: the string value, as xs:untypedAtomic (also an element with mixed content).
	Untyped ValueKind = iota
	// Typed: NodeType.Value.
	Typed
	// Absent: an element with element-only content, which has no typed value (atomizing it is an error).
	Absent
)

// Atomic is an atomic value: the local name of its built-in type in the XML Schema namespace (the primitive or
// built-in derived type nearest to the value's type, for a union the member type that validated it) and its
// canonical lexical form in that type.
type Atomic struct {
	Type    string
	Lexical string
	// Namespace is the namespace of a value of type xs:QName or xs:NOTATION, whose Lexical is then the local
	// name, optionally with the prefix it was written with ("p:local").
	Namespace string
}

// Limits limit one evaluation. Zero means the engine's default.
type Limits struct {
	MaxSteps        int // work of the evaluation, roughly one step per operation on one item
	MaxSequence     int // length of a sequence
	MaxStringLength int // length of a string built by the expression, in bytes
	// MaxMemory limits the memory of the values the evaluation creates, in bytes, as the engine estimates it;
	// zero means the engine's default.
	MaxMemory int64
	// Budget, when not nil, is shared by every evaluation of one document (ADR 0017). The engine limits the
	// evaluation to the steps left in it (and to MaxSteps) and subtracts the steps the evaluation took; when no
	// steps are left, the evaluation exceeds a limit.
	Budget *Budget
}

// Budget is the work left for the evaluations of one document. It is used by one goroutine, like the document.
type Budget struct {
	Steps int // steps left
}

// ErrLimit is the sentinel an engine wraps when an evaluation exceeds a limit.
var ErrLimit = errLimit{}

type errLimit struct{}

func (errLimit) Error() string { return "xpath: limit exceeded" }
