# Threat model

## Entry points

The application controls templates, public assets, the Mix manifest and SVG registries.
Render data can contain user-controlled strings and structured values. An application
may pass asset paths, error fields and route patterns as render data.

## Output encoding

HTML output produced by the package uses context-specific escaping for text and
attribute values. Inline condition echoes keep explicitly trusted `goblade.HTML`.
Attribute names are checked independently of their values. The checks cover
markup delimiters. URL schemes, script and stylesheet bodies and inline HTML stay
under application policy.

The window directive uses goblade's bounded JSON encoding with hexadecimal angle
bracket escapes. It validates the identifier and rewrites only JSON object key
tokens named `__proto__`. This preserves ordinary object properties without setting
an object literal's prototype. The emitted script remains outside HTML script
comment states because JSON contains no literal opening angle bracket.

## File access

The directory option opens files through `os.Root`. Kernel-backed containment
prevents an escaping symlink from resolving through the public tree. Names must be
relative, with plain path components. The opened object must be regular. Unix uses
nonblocking opens so a FIFO cannot wait for a writer. On Linux the extension of
an inline file is checked against the open descriptor via `/proc/self/fd`. On other
platforms the final path component must be a regular file with the same identity
as the opened file.
The supplied filesystem option delegates confinement and timely opens to the caller.
File sizes are checked before and during reads. UTF-8 validation precedes rendering.
Inline JS and CSS break raw-text markers and comments percent-encode path bytes.

## Render costs and template scanning

Repeat blocks use the engine's iteration and render budgets. Route patterns use
an iterative wildcard matcher with a bounded parse and retry count. Asset reads
and error fields consume render work. Runtime JSON serialization charges work
and checks output size through the engine.

The precompiler copies skips for raw regions, comments, expression strings and
component tags. It generates only fixed syntax and quoted stack literals, keeps
source line counts and limits rescans of malformed text. The template source is
trusted code. Supply data through render bindings instead of concatenating it into
a template.

## Validation

Tests cover escaping, prototype keys, asset symlinks, malformed source, SVG attributes,
render limits and request-local route and validation data. The fuzz targets cover
the precompiler and directive rendering on invalid and unusual inputs.
