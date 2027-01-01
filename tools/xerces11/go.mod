module github.com/polestorm/goxsdgo/tools/xerces11

go 1.26

require (
	github.com/polestorm/goxsdgo v0.10.0
	github.com/polestorm/goxsdgo/xsd11 v0.0.0
)

require (
	github.com/polestorm/goregexgo v0.3.0 // indirect
	github.com/polestorm/goxmlgo v0.6.0 // indirect
	github.com/polestorm/goxpath3go v0.4.0 // indirect
)

replace (
	github.com/polestorm/goxsdgo => ../..
	github.com/polestorm/goxsdgo/xsd11 => ../../xsd11
)
