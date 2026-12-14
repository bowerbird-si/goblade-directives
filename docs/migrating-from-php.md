# Migrating from PHP

Replace PHP expressions with goblade expressions and pass their inputs in the
view data. Condition names and companion end markers stay familiar.

```blade
@istrue($customer->active, $greeting)
@window('checkout', ['total' => $total, 'locale' => $locale])
```

```blade
@istrue(customer.Active, greeting)
@window('checkout', {total: total, locale: locale})
```

| PHP usage | Go usage |
| --- | --- |
| `@isnull($company)` or `@isnotnull($company)` | Use `company`. Use `nil` for null |
| `@typeof($count, 'integer')` | `@typeof(count, 'integer')` |
| `@instanceof($user, App\Models\User)` | `@instanceof(user, 'User')` or use a `reflect.Type` binding |
| `@routeis('checkout.*')` and `@routeisnot('checkout.*')` | Same patterns. Render with a bound route name |
| `@haserror('email')` or `@haserror(null)` | Check `email` or use `@haserror(nil)` for any error |
| `@dataAttributes(['id' => 3])` | `@dataAttributes({id: 3})` |
| `@inline($asset)`, `@count($items)`, `@snake($name)`, `@fa($icon)` | Omit `$`. These directives evaluate their arguments |
| `@repeat($n)` | `@repeat(n)`. The local index is `iteration` |
| `@pushonce('scripts:checkout')` | Same spelling. The bare stack form uses goblade's site key |
| Provider and Laravel's `public_path()` | Register the Laravel adapter's `Package`, or supply `WithPublicDir` for standalone goblade |
| `app.debug`, `app.mix_url`, `app.mix_hot_proxy_url` | `WithDebug`, `WithMixURL`, `WithMixHotProxyURL` |

## Output differences

- Plain inline echoes and line-break text are HTML-escaped. Use trusted HTML
  only for application-owned values. Icon classes and data attributes are escaped.
  Data attribute names are validated and Go map keys have lexical order.
- Use `WithPublicDir` or a confined `fs.FS` to read assets. Mix manifest paths and inline
  files stay inside the public root. Inline files are regular UTF-8 HTML, CSS or
  JavaScript, and their path comments have percent-encoded names. Browser script and
  style markers are escaped within inline JavaScript and CSS.
- Use quote-style Mix tag syntax when you want a tag. Once tag syntax is selected, the
  entry extension determines the tag type. The arguments to `@style` and `@script`
  are evaluated. Within ordinary tags, `@style` keeps goblade's style-attribute behavior.
- `@window` accepts structured and scalar data and emits JSON with script-safe escapes.
  A `__proto__` key inside the data becomes an ordinary own property.
- `@routeis` and `@routeisnot` support inline echo. Pattern matching uses byte
  semantics and enforces a work limit.
- `@repeat` keeps its index scoped to the loop. Reuse an explicit model field
  if code after the loop needs the count.
- `@count` accepts both maps and lists. Case converters evaluate their argument
  before conversion. `@nl2br` escapes ordinary text before adding markup.
- `@dump` prints escaped JSON in the view. `@dd` returns a debug-abort render
  error. Enable debug in a development environment to use either.
- Go's default missing binding policy supplies nil. Strict missing keys can report absent
  values. A directive spelling in an echo, quoted argument or component attribute stays
  data. Word-adjacent spellings remain where written. Goblade parses the expressions, so
  the PHP package's parser helpers are implementation details available only in PHP.
