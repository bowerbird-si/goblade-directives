# Security

## Trust boundaries

Treat Blade templates as application code. Public files, Mix manifest entries,
script and stylesheet URLs and SVG registries are application-owned inputs.
Use `@window` to embed ordinary view data in scripts and `@dataAttributes` to
pass data to browser code.

## Package checks

- Inline echo, line-break text and attribute values are HTML-escaped by default.
  `goblade.HTML` represents explicitly trusted markup. Attribute keys have a restricted
  alphabet.
- `@window` encodes values with goblade's JSON encoder, escapes script-sensitive
  characters and writes `__proto__` as a computed key in object literals.
- Public asset reads use an OS-rooted directory or an application-supplied filesystem.
  Relative names exclude traversal and explicit volumes. An inline symlink at the final path
  component requires Linux so the package can check the opened file’s extension. Reads check the opened type
  and stop at 32 MiB for inline assets, 64 KiB for hot files and 4 MiB for manifests.
- The precompiler respects opaque source regions. Route matching has a work bound
  and repeated blocks use goblade's iteration budget.
- SVG rendering selects an exact registry entry. The renderer applies its SVG and
  attribute rules before returning decorative markup.

## Application controls

Keep uploads separate from the public tree used for inline reading. Inlined HTML is
trusted markup, and inlined CSS and JavaScript execute as assets. Validate dynamic
asset URLs against your allowed schemes and origins. Use context-appropriate escaping
inside script and style bodies and apply your content security policy in the
application. If you supply an `fs.FS`, choose an implementation that confines file
access and returns regular files promptly.

Use `WithDebug(true)` only when exposing view data to the reader is appropriate.
Load SVGs from sources you control and pass plain strings for untrusted text.

See the [security policy](../SECURITY.md) for private vulnerability reporting.
