package directives

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/bowerbird-si/goblade"
)

const (
	maxInlineBytes   = 32 << 20
	maxHotBytes      = 64 << 10
	maxManifestBytes = 4 << 20
)

var errAssetEncoding = errors.New("expected UTF-8 text")

func (cfg Config) openAssets() (fs.FS, func(), error) {
	if cfg.publicFS != nil {
		return cfg.publicFS, func() {}, nil
	}
	if cfg.publicDir == "" {
		return nil, nil, fmt.Errorf("@mix and @inline need a public directory")
	}
	root, err := os.OpenRoot(cfg.publicDir)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot open the public directory: %w", err)
	}
	return rootedFS{root}, func() { _ = root.Close() }, nil
}

type rootedFS struct{ root *os.Root }

func (r rootedFS) Open(name string) (fs.File, error) {
	local, err := localAssetPath(name)
	if err != nil {
		return nil, err
	}
	return openRegular(r.root, local)
}

func localAssetPath(name string) (string, error) {
	if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\\x00:") {
		return "", fmt.Errorf("asset path must stay inside the public directory only: %q", name)
	}
	return name, nil
}

func readAsset(ctx *goblade.DirectiveContext, files fs.FS, name string, limit int, inline bool) (string, error) {
	if _, err := localAssetPath(name); err != nil {
		return "", err
	}
	var file fs.File
	var err error
	if rooted, ok := files.(rootedFS); inline && ok {
		file, err = openInline(rooted.root, name)
	} else {
		file, err = files.Open(name)
	}
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("reads regular files only")
	}
	if inline {
		actual, err := openedName(file, info)
		if err != nil {
			return "", err
		}
		if path.Ext(actual) != path.Ext(name) {
			return "", fmt.Errorf("opened file extension differs from requested extension")
		}
	}
	if info.Size() > int64(limit) {
		return "", fmt.Errorf("%w: asset file is too large", goblade.ErrLimit)
	}
	var text strings.Builder
	var buf [32 << 10]byte
	reader := io.LimitReader(file, int64(limit)+1)
	for {
		n, readErr := reader.Read(buf[:])
		if n > 0 {
			if n > limit-text.Len() {
				return "", fmt.Errorf("%w: asset file is too large", goblade.ErrLimit)
			}
			if err := ctx.ChargeWork(n); err != nil {
				return "", err
			}
			text.Write(buf[:n])
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return "", readErr
		}
		if n == 0 {
			return "", io.ErrNoProgress
		}
	}
	result := text.String()
	if !utf8.ValidString(result) {
		return "", errAssetEncoding
	}
	return result, nil
}

func inlineExt(ext string) bool { return ext == ".html" || ext == ".css" || ext == ".js" }

func (cfg Config) inline(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
	if err := arity(ctx, "inline", 1, 1); err != nil {
		return goblade.HTML{}, err
	}
	name, ok := ctx.Args[0].Value.(string)
	if !ok {
		return goblade.HTML{}, fmt.Errorf("@inline expects a string path")
	}
	name, err := localAssetPath(strings.TrimPrefix(name, "/"))
	if err != nil {
		return goblade.HTML{}, err
	}
	ext := path.Ext(name)
	if !inlineExt(ext) {
		return goblade.HTML{}, fmt.Errorf("@inline supports .html, .css and .js files only")
	}
	files, closeRoot, err := cfg.openAssets()
	if err != nil {
		return goblade.HTML{}, err
	}
	defer closeRoot()
	content, err := readAsset(ctx, files, name, min(maxInlineBytes, ctx.RemainingOutput()), true)
	if err != nil {
		return goblade.HTML{}, fmt.Errorf("@inline cannot read %q: %w", name, err)
	}
	comment := "/* " + commentPath("/"+name) + " */\n"
	switch ext {
	case ".js":
		content = "<script>\n" + comment + protectRawText(content, "script") + "</script>"
	case ".css":
		content = "<style>\n" + comment + protectRawText(content, "style") + "</style>"
	default:
		content = comment + content
	}
	return goblade.TrustedHTML(content), nil
}

func commentPath(name string) string {
	var out strings.Builder
	const hex = "0123456789ABCDEF"
	for i := range len(name) {
		c := name[i]
		if word(c) || strings.ContainsRune("-./~", rune(c)) {
			out.WriteByte(c)
		} else {
			out.WriteByte('%')
			out.WriteByte(hex[c>>4])
			out.WriteByte(hex[c&15])
		}
	}
	return out.String()
}

// Break the HTML parser's raw-text markers without altering valid JS
// comparisons such as i<scriptCount.
func protectRawText(content, tag string) string {
	var out strings.Builder
	start := 0
	closePrefix := "</" + tag
	for i := 0; i < len(content); i++ {
		if content[i] != '<' {
			continue
		}
		tail := content[i:]
		if asciiPrefix(tail, closePrefix) && isHTMLTagDelim(tail, len(closePrefix)) {
			out.WriteString(content[start : i+1])
			out.WriteByte('\\')
			start = i + 1
		} else if tag == "script" && (strings.HasPrefix(tail, "<!--") || (asciiPrefix(tail, "<script") && isHTMLTagDelim(tail, 7))) {
			out.WriteString(content[start:i])
			out.WriteString(`\x3C`)
			start = i + 1
		}
	}
	if start == 0 {
		return content
	}
	out.WriteString(content[start:])
	return out.String()
}

func isHTMLTagDelim(s string, pos int) bool {
	if pos >= len(s) {
		return true
	}
	switch s[pos] {
	case ' ', '\t', '\n', '\r', '\f', '/', '>':
		return true
	default:
		return false
	}
}

func asciiPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

func (cfg Config) mix(asTag bool) goblade.DirectiveFunc {
	return func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
		if err := arity(ctx, "mix", 1, 2); err != nil {
			return goblade.HTML{}, err
		}
		entry, ok := ctx.Args[0].Value.(string)
		if !ok {
			return goblade.HTML{}, fmt.Errorf("@mix expects a string entry")
		}
		if !strings.HasPrefix(entry, "/") {
			entry = "/" + entry
		}
		directory := ""
		if len(ctx.Args) == 2 && !isNil(ctx.Args[1].Value) {
			directory, ok = ctx.Args[1].Value.(string)
			if !ok {
				return goblade.HTML{}, fmt.Errorf("@mix expects a string manifest directory")
			}
		}
		url, err := cfg.mixURLFor(ctx, entry, directory)
		if err != nil {
			return goblade.HTML{}, err
		}
		if asTag {
			tag := "script"
			if strings.HasSuffix(entry, ".css") {
				tag = "style"
			}
			return assetLink(ctx, tag, url)
		}
		return escapeText(ctx, url)
	}
}

func (cfg Config) mixURLFor(ctx *goblade.DirectiveContext, entry, directory string) (string, error) {
	var folder, prefix string
	if directory != "" && directory != "/" {
		rel, err := localAssetPath(strings.TrimPrefix(directory, "/"))
		if err != nil {
			return "", err
		}
		folder, prefix = rel+"/", "/"+rel
	}
	files, closeRoot, err := cfg.openAssets()
	if err != nil {
		return "", err
	}
	defer closeRoot()
	hot, err := readAsset(ctx, files, folder+"hot", maxHotBytes, false)
	switch {
	case err == nil:
		if cfg.hotProxy != "" {
			return cfg.hotProxy + entry, nil
		}
		hot = strings.TrimRight(hot, " \t\r\n\x00\v")
		for _, scheme := range []string{"http:", "https:"} {
			if strings.HasPrefix(hot, scheme+"//") {
				return strings.TrimPrefix(hot, scheme) + entry, nil
			}
		}
		return "//localhost:8080" + entry, nil
	case !errors.Is(err, fs.ErrNotExist):
		return "", fmt.Errorf("mix hot file: %w", err)
	}
	manifest, err := readAsset(ctx, files, folder+"mix-manifest.json", maxManifestBytes, false)
	if err != nil && !errors.Is(err, errAssetEncoding) {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("mix manifest not found: %w", err)
		}
		return "", fmt.Errorf("mix manifest: %w", err)
	}
	var entries map[string]any
	if json.Unmarshal([]byte(manifest), &entries) != nil {
		entries = nil
	}
	if value := entries[entry]; value != nil {
		text, err := phpString(value)
		if err != nil {
			return "", fmt.Errorf("mix file is not a string: %s", entry)
		}
		return cfg.mixURL + prefix + text, nil
	}
	if cfg.debug {
		return "", fmt.Errorf("unable to locate Mix file: %s", entry)
	}
	return entry, nil
}
