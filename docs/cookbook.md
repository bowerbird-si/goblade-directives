# Cookbook

## A profile summary

Render this template with `blade.Render("profile", data)` using an environment
configured with `directives.Extensions()`. Pass a view model such as
`map[string]any{"name": "Example Customer", "member": true, "company": nil, "posts": 3}`.

```blade
<h1>{{ name }}</h1>
@istrue(member)
<p class="badge">@fas('check') Member</p>
@endistrue
@isnull(company)
<p>No company yet.</p>
@endisnull
<article @dataAttributes({controller: 'posts', count: posts})>
    {{ posts }} posts
</article>
```

The body contains a membership badge, the fallback paragraph and an article with
`data-controller="posts" data-count="3"`. Load the corresponding icon-font
stylesheet or supply a registry.

## Versioned and inline assets

Configure `directives.WithPublicDir("public")`. Put
`{"/css/app.css":"/css/app.css?id=def456"}` in `public/mix-manifest.json` and the
script `console.log("analytics");` in `public/js/analytics.js`.

```blade
@mix('/css/app.css')
@inline('/js/analytics.js')
@window('settings', {locale: locale})
```

With `locale` set to `"en"`, the page gets a versioned stylesheet link, the
inlined script, and a script with `window.settings = {"locale":"en"};`.

## Checkout errors and one script per page

Install the [Laravel adapter](laravel.md) and render this view in the handler for
`checkout.show`. Supply the default validation bag through the session. Forms can
use the validation redirect to flash a field's messages.

```blade
<label for="email">Email</label>
<input id="email" name="email" @haserror('email')aria-invalid="true"@endhaserror>
@haserror('email')
<p>{{ errors.first('email') }}</p>
@endhaserror
@routeis('checkout.*')
    @pushonce('scripts:checkout')<script src="/js/checkout.js"></script>@endpushonce
@endrouteis
@stack('scripts')
```

An invalid email adds the attribute and its escaped message. If another view has
already pushed the checkout script to the same group, the stack still prints it once.

## Use decorative SVG for status icons

Install `goblade-icons`, build a registry with the prefixes used by your templates
and pass `directives.WithIcons(registry)` at installation. For example, the following
registry handles `@fa('check', 'status')` through the `fas` set.

```go
registry, err := icons.NewBuilder().
    Set(icons.FromStatic("solid", "fas", []icons.Entry{
        {Name: "check", SVG: `<svg viewBox="0 0 16 16"><path d="M2 8l4 4 8-8"/></svg>`},
    })).Build()
if err != nil {
    return err
}
engine := goblade.NewEnvironment(directives.Extensions(directives.WithIcons(registry))...)
_, err = engine.RenderString(`@fa('check', 'status')`, nil)
return err
```
