# Directives

The template expressions use goblade syntax. Put Go values in the render data and refer to
them by name. Blocks take `@else` where the directive describes a condition.

## Conditions

| Directive | When the block renders |
| --- | --- |
| `@istrue(value) … @endistrue` | PHP-style truthy, including nonempty maps and lists |
| `@isfalse(value) … @endisfalse` | Set and falsy. Zero, `""`, `"0"`, false and empty collections are falsy |
| `@isnull(value) … @endisnull` | Nil |
| `@isnotnull(value) … @endisnotnull` | A value other than nil |
| `@typeof(value, 'integer') … @endtypeof` | The PHP type name matches. Other names include `boolean`, `double`, `string`, `array`, `object` and `NULL` |
| `@instanceof(value, 'Order') … @endinstanceof` | The value has the given Go type name, including through pointers |
| `@routeis('orders.*') … @endrouteis` | The current route name matches the pattern |
| `@routeisnot('orders.*') … @endrouteisnot` | The current route name fails the pattern |
| `@haserror('email') … @endhaserror` | The default validation bag's first message for the field is nonempty |

`@istrue`, `@isfalse`, the null checks and both route checks accept an inline echo
as the second argument. For example, `@istrue(signedIn, greeting)` reads and writes
`greeting` only for a truthy `signedIn`. It escapes ordinary text and preserves
`goblade.HTML`.

The truthiness, null and type conditions also work in expressions, for example
`@if(istrue(active) && typeof(count, "integer"))`. Route checks run as `@routeis`
and `@routeisnot` directives so pattern matching charges the engine's work budget.

For type checks, pass a short name, a qualified name, or a render binding containing a
`reflect.Type`. The latter uses assignability and can check interface implementation.
Set `WithTypeName(func(reflect.Type) string)` to accept application-defined names.

Route matching supports `*`, `?`, byte ranges, POSIX classes and backslash escaping using
PHP's C-locale rules. Wildcards can match across a slash. An unnamed route is the empty
string. A bound route from `WithRoute(ctx, name)` takes precedence over `WithRouteName`.

For validation, pass several field names or a first argument that is a list of names.
`@haserror(nil)` checks whether any messages exist. A `*` pattern uses the first matching
field, after checking for an exact name. Supply `errors` as `[]directives.ErrorField` to
choose field order or a map for lexical order. A `form_errors.default` map takes precedence.
The block leaves any existing `message` binding alone.

## Assets

| Directive | Output |
| --- | --- |
| `@style('/css/app.css')` | Stylesheet link |
| `@style … @endstyle` | Style element containing the body |
| `@script('/js/app.js')` | Script element with a source URL |
| `@script … @endscript` | Script element containing the body |
| `@mix('/js/app.js')` | Versioned script tag |
| `@mix('/css/app.css')` | Versioned stylesheet link |
| `@mix(entry, 'admin')` | Versioned URL from `public/admin` |
| `@inline('/js/analytics.js')` | Contents of a public asset |
| `@window('settings', {locale: locale})` | Script assigning a JSON value to `window.settings` |

Tag-producing Mix syntax follows the PHP extension suffix on a single-quoted argument.
For tags, the extension of the evaluated entry determines whether to use a stylesheet
or a script. A dynamic entry such as `@mix(entry)` yields the URL. The hot file takes
precedence over the manifest. `WithMixURL` prefixes versioned paths, and
`WithMixHotProxyURL` supplies the hot server origin. A missing entry falls back to its
unversioned path unless debug is enabled. A missing manifest is a render error.

`@inline` reads UTF-8 `.html`, `.css` and `.js` files. It wraps JavaScript and
stylesheets in their respective tags. Both asset directives restrict file access to
the configured public root. When used in an ordinary HTML tag, goblade's native
`@style` continues to write a style attribute.

## Layout

Use `@pushonce('scripts:checkout') … @endpushonce` to contribute to `@stack('scripts')`.
The first push of the group wins for that render. Dashes and underscores in a
group key count as equivalent. Use `@pushonce('scripts')` for goblade's call-site identity
or pass goblade's explicit second key.

Use `@repeat(3) … @endrepeat` to render three times. The local `iteration`
binding starts at zero. Nested loops restore the enclosing binding when they end.
A numeric argument is truncated toward zero. A count of zero or less skips the block.

## Text, attributes and icons

| Directive | Example output |
| --- | --- |
| `@dataAttributes({count: 3, ready: true})` | `data-count="3" data-ready="1"` |
| `@count([1, 2, 3])` | `3` |
| `@nl2br("a\nb")` | `a<br />` followed by a newline and `b` |
| `@snake('fooBar')` | `foo_bar` |
| `@kebab('fooBar')` | `foo-bar` |
| `@camel('foo bar')` | `fooBar` |
| `@fa('check', 'status')` | `<i class="fa fa-check status"></i>` |

The icon directives take an optional extra CSS class. With a registry set through
`WithIcons`, the same arguments select an exact SVG set and name. An unknown
icon returns an error even if the registry has a fallback. SVG output is decorative
with `aria-hidden="true"` and `focusable="false"`.

| Directive | Registry prefix |
| --- | --- |
| `@fa`, `@fas` | `fas` |
| `@far`, `@fal`, `@fab`, `@fad` | Respectively `far`, `fal`, `fab`, `fad` |
| `@mdi` | `mdi` |
| `@bi` | `bi` |
| `@glyph`, `@glyphicon` | `glyphicons` |

## Debug and options

`@dump(x, y)` writes escaped JSON in a `pre` element when debug is enabled.
`@dd(x)` returns `goblade.ErrDebugAbort` through the render error chain. Both skip
evaluation when debug is disabled.

| Option | Default and effect |
| --- | --- |
| `WithPublicDir(dir)`, `WithPublicFS(files)` | Asset reads disabled. The last of the two options selects the source |
| `WithIcons(registry)` | Icon-font tags. A registry selects SVG |
| `WithRouteName(resolve)` | Empty route name for a render with no bound name |
| `WithTypeName(resolve)` | Match Go's built-in type spellings |
| `WithErrorFields(resolve)` | No additional ordered request errors |
| `WithDebug(enabled)` | False. Enables debug directives and strict Mix entry lookup |
| `WithMixURL(url)`, `WithMixHotProxyURL(url)` | No production URL prefix or hot proxy override |

`@mix` URL output, `@count`, `@dataAttributes`, case conversions, inline conditions
and other PHP-style statements consume one immediately adjacent line break. HTML tag
directives preserve it.
