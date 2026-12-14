# Troubleshooting

Use this guide to diagnose directive syntax, public asset lookup, route names and output whitespace.

| Symptom | Cause and fix |
| --- | --- |
| A null check unexpectedly renders | Goblade's default missing-binding behavior uses nil. Enable `goblade.WithStrictMissingKeys(true)` to diagnose data omissions |
| The engine reports a missing block closer | Use the corresponding end marker and keep it at a directive boundary, for example `@istrue(flag)Yes @endistrue` |
| A directive stays literal | Add whitespace before the marker when it follows a word. Check for an escaped `@@` or a position inside a quoted value |
| Assets need a public directory | Set `WithPublicDir` or `WithPublicFS`. The Laravel package uses the app's public directory |
| Mix manifest missing | Build the frontend assets into the configured public directory. For a secondary build, supply its relative manifest directory |
| unable to locate Mix file | The manifest lacks the entry. Check the leading slash and entry spelling. Missing entries fail in debug mode |
| Mix URL appears alone | Use a single-quoted argument ending in `.css` or `.js` to request tag syntax |
| Inline file rejected | Use a regular UTF-8 `.html`, `.css` or `.js` under public. Check symlinks, extensions and file size |
| A style block renders a link | Use bare `@style` for an opening tag or move goblade's style-attribute directive inside an HTML start tag |
| Route block shows the wrong branch | Verify the matched name. Pass the request context or use `directives.WithRoute(ctx, name)` |
| `@haserror` misses a wildcard | Supply ordered error fields. With an ordered bag, the first matching field controls the result |
| Window assignment rejected | Use a JavaScript identifier such as `checkoutSettings`. Put punctuation-containing names inside the JSON value |
| Invalid data attribute | Use printable attribute-key characters and remove whitespace, quotes and markup from the key |
| Missing SVG | Register the directive's exact icon set prefix. For example, `@fa` uses `fas` |
| A newline disappears | PHP-style directives consume one adjacent newline. Insert a blank line or wrap content in a tag when the line break matters |
| Debug output is missing | Set `WithDebug(true)` while testing. A debug `@dd` ends the render with `goblade.ErrDebugAbort` |
| The Laravel adapter fails to build on 386 | Build that package on a 64-bit target. Laravel for Go 0.3.0's pagination constant exceeds the 386 `int` range |
