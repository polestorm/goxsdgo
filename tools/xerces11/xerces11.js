// Runs Xerces-J 2.12.2 (XSD 1.1 variant) as a black box through its public JAXP API on the W3C cases listed
// by `go run . cases` (tools/xerces11). Nashorn (jjs, Java 8), so no Java compiler is needed.
//
//   jjs -cp <Xerces jars> xerces11.js -- cases.tsv locations.tsv <suite dir> <schemas dir> > xerces.tsv
//
// Output, one line per case: id, schema (ok | error | timeout), instance (valid | invalid | timeout | -),
// first message. Addresses listed in locations.tsv are read from <schemas dir>; any other http(s) address is
// not fetched, as goxsdgo does not fetch it either.
var args = arguments;
var Files = Java.type("java.nio.file.Files"), Paths = Java.type("java.nio.file.Paths");
var File = Java.type("java.io.File");
var StreamSource = Java.type("javax.xml.transform.stream.StreamSource");
var Schema11Factory = Java.type("org.apache.xerces.jaxp.validation.XMLSchema11Factory");
var Executors = Java.type("java.util.concurrent.Executors");
var TimeUnit = Java.type("java.util.concurrent.TimeUnit");
var Callable = Java.type("java.util.concurrent.Callable");
var ThreadFactory = Java.type("java.util.concurrent.ThreadFactory");
var Thread = Java.type("java.lang.Thread");
var ErrorHandler = Java.type("org.xml.sax.ErrorHandler");
var LSResourceResolver = Java.type("org.w3c.dom.ls.LSResourceResolver");
var Registry = Java.type("org.w3c.dom.bootstrap.DOMImplementationRegistry");
var FileInputStream = Java.type("java.io.FileInputStream");
var ByteArrayInputStream = Java.type("java.io.ByteArrayInputStream");
var Source = Java.type("javax.xml.transform.Source");

var TIMEOUT = 60; // seconds per schema or document
var suite = new File(args[2]).getAbsoluteFile(), schemas = new File(args[3]).getAbsoluteFile();

function lines(path) {
	return Files.readAllLines(Paths.get(path), Java.type("java.nio.charset.StandardCharsets").UTF_8);
}
var locations = {};
lines(args[1]).forEach(function (l) {
	var f = l.split("\t");
	locations[f[0]] = new File(schemas, f[1]);
});
var ls = Registry.newInstance().getDOMImplementation("LS");
var resolver = new LSResourceResolver({
	resolveResource: function (type, ns, publicId, systemId, baseURI) {
		if (systemId == null) return null;
		var local = locations[String(systemId)];
		if (local) {
			var in1 = ls.createLSInput();
			in1.setByteStream(new FileInputStream(local));
			in1.setSystemId(local.toURI().toString());
			return in1;
		}
		if (/^https?:/i.test(String(systemId))) {
			// No network: an empty input, so the reference fails as an unreadable document.
			var in2 = ls.createLSInput();
			in2.setByteStream(new ByteArrayInputStream(new (Java.type("byte[]"))(0)));
			in2.setSystemId(String(systemId));
			return in2;
		}
		return null;
	}
});
function handler(state) {
	var note = function (e) {
		state.errors++;
		if (state.first == null) state.first = String(e.getMessage());
	};
	return new ErrorHandler({ warning: function (e) {}, error: note, fatalError: note });
}
function factory(state) {
	var f = new Schema11Factory();
	f.setFeature("http://apache.org/xml/features/validation/schema-full-checking", true);
	f.setFeature("http://apache.org/xml/features/validation/cta-full-xpath-checking", true);
	f.setErrorHandler(handler(state));
	f.setResourceResolver(resolver);
	return f;
}

var daemons = new ThreadFactory({ newThread: function (r) { var t = new Thread(r); t.setDaemon(true); return t; } });
var exec = Executors.newSingleThreadExecutor(daemons);
// run calls fn in a worker thread; returns its result or "timeout".
function run(fn) {
	var fut = exec.submit(new Callable({ call: fn }));
	try {
		return fut.get(TIMEOUT, TimeUnit.SECONDS);
	} catch (e) {
		if (e instanceof Java.type("java.util.concurrent.TimeoutException")) {
			fut.cancel(true);
			exec.shutdownNow();
			exec = Executors.newSingleThreadExecutor(daemons);
			return "timeout";
		}
		throw e;
	}
}
function clean(s) { return s == null ? "" : String(s).replace(/[\t\r\n]+/g, " ").substring(0, 300); }

var compiled = {}; // docs key -> {schema, status, first}
var out = new (Java.type("java.io.PrintStream"))(java.lang.System.out, false, "UTF-8");
lines(args[0]).forEach(function (l) {
	var f = l.split("\t"), id = f[0], kind = f[1], docs = f[2], instance = f[3];
	var c = compiled[docs];
	if (!c) {
		var st = { errors: 0, first: null };
		var r = run(function () {
			try {
				var fac = factory(st);
				if (docs == "") return { schema: fac.newSchema(), status: "ok" };
				var srcs = docs.split("|").map(function (d) {
					return new StreamSource(new File(suite, d));
				});
				var s = fac.newSchema(Java.to(srcs, "javax.xml.transform.Source[]"));
				return { schema: s, status: st.errors > 0 ? "error" : "ok" };
			} catch (e) {
				if (st.first == null) st.first = String(e.getMessage ? e.getMessage() : e);
				return { schema: null, status: "error" };
			}
		});
		c = r == "timeout" ? { schema: null, status: "timeout", first: "timeout" } :
			{ schema: r.schema, status: r.status, first: st.first };
		compiled[docs] = c;
	}
	var result = "-", first = c.first;
	if (kind == "instance" && c.status == "ok") {
		var vs = { errors: 0, first: null };
		result = run(function () {
			try {
				var v = c.schema.newValidator();
				v.setErrorHandler(handler(vs));
				v.setResourceResolver(resolver);
				v.validate(new StreamSource(new File(suite, instance)));
				return vs.errors > 0 ? "invalid" : "valid";
			} catch (e) {
				if (vs.first == null) vs.first = String(e.getMessage ? e.getMessage() : e);
				return "invalid";
			}
		});
		first = result == "timeout" ? "timeout" : vs.first;
	}
	out.println(id + "\t" + c.status + "\t" + result + "\t" + clean(first));
});
out.flush();
