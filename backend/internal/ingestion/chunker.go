package ingestion

import (
	"strings"
	"unicode"
)

const DefaultChunkerVersion = "heading-v1"

// ChunkConfig controls heading-aware splitting.
// Changing defaults that alter boundaries requires bumping Version.
type ChunkConfig struct {
	Version       string // e.g. "heading-v1"
	TargetTokens  int    // pack soft target (default 512)
	MaxTokens     int    // hard max per chunk (default 768)
	OverlapTokens int    // overlap when splitting oversized sections (default 50)
}

func DefaultChunkConfig() ChunkConfig {
	return ChunkConfig{
		Version:       DefaultChunkerVersion,
		TargetTokens:  512,
		MaxTokens:     768,
		OverlapTokens: 50,
	}
}

// ChunkSpec is one ordered chunk ready for staging.
type ChunkSpec struct {
	Index       int
	HeadingPath string // "Billing > Refunds"
	Content     string
	TokenCount  int
	ContentHash string
}

type section struct {
	headingPath string
	body        string
}

// Chunk splits canonical Markdown/plain text into heading-aware chunks.
func Chunk(canonical string, cfg ChunkConfig) ([]ChunkSpec, error) {
	cfg = applyChunkDefaults(cfg)
	if strings.TrimSpace(canonical) == "" {
		return nil, ErrEmptyContent
	}

	sections := parseSections(canonical)
	sections = mergeTinySiblings(sections, cfg.TargetTokens)
	if len(sections) == 0 {
		return nil, ErrEmptyContent
	}

	var specs []ChunkSpec
	for _, sec := range sections {
		body := strings.TrimSpace(sec.body)
		if body == "" {
			continue
		}
		parts := splitOversized(body, cfg)
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			idx := len(specs)
			specs = append(specs, ChunkSpec{
				Index:       idx,
				HeadingPath: sec.headingPath,
				Content:     part,
				TokenCount:  CountTokens(part),
				ContentHash: ChunkContentHash(part, sec.headingPath, cfg.Version),
			})
		}
	}
	if len(specs) == 0 {
		return nil, ErrEmptyContent
	}
	return specs, nil
}

// Applies default values to missing fields in the config.
func applyChunkDefaults(cfg ChunkConfig) ChunkConfig {
	d := DefaultChunkConfig()
	if cfg.Version == "" {
		cfg.Version = d.Version
	}
	if cfg.TargetTokens <= 0 {
		cfg.TargetTokens = d.TargetTokens
	}
	if cfg.MaxTokens <= 0 {
		cfg.MaxTokens = d.MaxTokens
	}
	if cfg.OverlapTokens < 0 {
		cfg.OverlapTokens = d.OverlapTokens
	}
	if cfg.MaxTokens < cfg.TargetTokens {
		cfg.MaxTokens = cfg.TargetTokens
	}
	return cfg
}

func parseSections(canonical string) []section {
	lines := strings.Split(canonical, "\n")
	var (
		sections  []section
		stack     []headingFrame
		body      strings.Builder
		inFence   bool
		fenceMark string
	)

	flush := func() {
		text := body.String()
		body.Reset()
		path := joinHeadingPath(stack)
		sections = append(sections, section{headingPath: path, body: text})
	}

	started := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inFence {
			if mark, ok := fenceOpener(trimmed); ok {
				inFence = true
				fenceMark = mark
				body.WriteString(line)
				body.WriteByte('\n')
				started = true
				continue
			}
			if level, title, ok := parseATXHeading(line); ok {
				if started || body.Len() > 0 {
					flush()
				}
				started = true
				for len(stack) > 0 && stack[len(stack)-1].level >= level {
					stack = stack[:len(stack)-1]
				}
				stack = append(stack, headingFrame{level: level, title: title})
				continue
			}
		} else if trimmed == fenceMark || strings.HasPrefix(trimmed, fenceMark) && onlyBackticks(trimmed) {
			inFence = false
			fenceMark = ""
			body.WriteString(line)
			body.WriteByte('\n')
			continue
		}

		body.WriteString(line)
		body.WriteByte('\n')
		started = true
	}
	if started || body.Len() > 0 || len(stack) > 0 {
		flush()
	}
	// Drop empty leading section if we only saw headings with no body yet handled.
	out := sections[:0]
	for _, s := range sections {
		if strings.TrimSpace(s.body) == "" && s.headingPath == "" {
			continue
		}
		if strings.TrimSpace(s.body) == "" {
			continue
		}
		out = append(out, s)
	}
	return out
}

// mergeTinySiblings merges consecutive sections that share the same parent heading
// when both are small and the merge stays ≤ target. Never merges across different
// H2 parents (parent path must match and be non-empty).
func mergeTinySiblings(sections []section, target int) []section {
	if len(sections) < 2 || target <= 0 {
		return sections
	}
	tiny := target / 4
	if tiny < 1 {
		tiny = 1
	}
	out := []section{sections[0]}
	for i := 1; i < len(sections); i++ {
		prev := &out[len(out)-1]
		cur := sections[i]
		pa, pb := parentHeadingPath(prev.headingPath), parentHeadingPath(cur.headingPath)
		// Only merge under an H2+ parent so distinct H2 siblings stay separate.
		if pa != "" && pa == pb && strings.Contains(pa, " > ") {
			pt, ct := CountTokens(prev.body), CountTokens(cur.body)
			if pt <= tiny && ct <= tiny && pt+ct <= target {
				prev.body = strings.TrimSpace(prev.body) + "\n\n" + strings.TrimSpace(cur.body)
				prev.headingPath = pa
				continue
			}
		}
		out = append(out, cur)
	}
	return out
}

func parentHeadingPath(path string) string {
	if i := strings.LastIndex(path, " > "); i >= 0 {
		return path[:i]
	}
	return ""
}

type headingFrame struct {
	level int
	title string
}

func joinHeadingPath(stack []headingFrame) string {
	if len(stack) == 0 {
		return ""
	}
	parts := make([]string, len(stack))
	for i, h := range stack {
		parts[i] = h.title
	}
	return strings.Join(parts, " > ")
}

func parseATXHeading(line string) (level int, title string, ok bool) {
	if line == "" || line[0] != '#' {
		return 0, "", false
	}
	i := 0
	for i < len(line) && line[i] == '#' {
		i++
	}
	if i == 0 || i > 6 {
		return 0, "", false
	}
	if i < len(line) && line[i] != ' ' && line[i] != '\t' {
		return 0, "", false
	}
	title = strings.TrimSpace(line[i:])
	title = strings.TrimRight(title, "# \t")
	title = strings.TrimSpace(title)
	if title == "" {
		return 0, "", false
	}
	return i, title, true
}

func fenceOpener(trimmed string) (string, bool) {
	if !strings.HasPrefix(trimmed, "```") && !strings.HasPrefix(trimmed, "~~~") {
		return "", false
	}
	mark := string(trimmed[0])
	n := 0
	for n < len(trimmed) && trimmed[n] == trimmed[0] {
		n++
	}
	if n < 3 {
		return "", false
	}
	return strings.Repeat(mark, n), true
}

func onlyBackticks(s string) bool {
	if s == "" {
		return false
	}
	ch := s[0]
	if ch != '`' && ch != '~' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != ch {
			return false
		}
	}
	return len(s) >= 3
}

func splitOversized(body string, cfg ChunkConfig) []string {
	if CountTokens(body) <= cfg.MaxTokens {
		return []string{body}
	}

	paras := splitParagraphsPreserveFences(body)
	var (
		chunks []string
		cur    strings.Builder
		curTok int
	)
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		chunks = append(chunks, strings.TrimSpace(cur.String()))
		cur.Reset()
		curTok = 0
	}

	for _, p := range paras {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		pt := CountTokens(p)
		if pt > cfg.MaxTokens {
			flush()
			chunks = append(chunks, splitLargeUnit(p, cfg)...)
			continue
		}
		sep := 0
		if cur.Len() > 0 {
			sep = 1 // newline join costs negligible; use blank line
		}
		if cur.Len() > 0 && curTok+sep+pt > cfg.TargetTokens && curTok > 0 {
			prev := cur.String()
			flush()
			overlap := overlapTail(prev, cfg.OverlapTokens)
			if overlap != "" {
				cur.WriteString(overlap)
				cur.WriteString("\n\n")
				curTok = CountTokens(cur.String())
			}
		}
		if cur.Len() > 0 {
			cur.WriteString("\n\n")
		}
		cur.WriteString(p)
		curTok = CountTokens(cur.String())
		if curTok > cfg.MaxTokens {
			// Should be rare given pt <= Max; flush without the last para and retry.
			content := cur.String()
			cur.Reset()
			// remove last paragraph
			idx := strings.LastIndex(content, "\n\n"+p)
			if idx >= 0 {
				chunks = append(chunks, strings.TrimSpace(content[:idx]))
				cur.WriteString(p)
				curTok = pt
			} else {
				chunks = append(chunks, splitLargeUnit(content, cfg)...)
				curTok = 0
			}
		}
	}
	flush()
	if len(chunks) == 0 {
		return []string{body}
	}
	return chunks
}

func splitParagraphsPreserveFences(body string) []string {
	lines := strings.Split(body, "\n")
	var (
		paras   []string
		cur     strings.Builder
		inFence bool
		mark    string
	)
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		paras = append(paras, cur.String())
		cur.Reset()
	}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inFence {
			if m, ok := fenceOpener(trimmed); ok {
				inFence = true
				mark = m
			} else if trimmed == "" {
				flush()
				continue
			}
		} else if onlyBackticks(trimmed) && strings.HasPrefix(trimmed, mark[:1]) && len(trimmed) >= len(mark) {
			inFence = false
			mark = ""
			cur.WriteString(line)
			if i < len(lines)-1 {
				cur.WriteByte('\n')
			}
			flush()
			continue
		}
		if cur.Len() > 0 {
			cur.WriteByte('\n')
		}
		cur.WriteString(line)
	}
	flush()
	return paras
}

func splitLargeUnit(unit string, cfg ChunkConfig) []string {
	if CountTokens(unit) <= cfg.MaxTokens {
		return []string{unit}
	}
	// Prefer sentence boundaries.
	sents := splitSentences(unit)
	if len(sents) > 1 {
		return packUnits(sents, " ", cfg)
	}
	// Hard split on tokens with overlap.
	toks := tokenize(unit)
	if len(toks) == 0 {
		return []string{unit}
	}
	var out []string
	step := cfg.MaxTokens - cfg.OverlapTokens
	if step < 1 {
		step = cfg.MaxTokens
	}
	for i := 0; i < len(toks); i += step {
		end := i + cfg.MaxTokens
		if end > len(toks) {
			end = len(toks)
		}
		out = append(out, strings.TrimSpace(strings.Join(toks[i:end], "")))
		if end == len(toks) {
			break
		}
	}
	return out
}

func packUnits(units []string, sep string, cfg ChunkConfig) []string {
	var (
		out []string
		cur strings.Builder
		tok int
	)
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		out = append(out, strings.TrimSpace(cur.String()))
		cur.Reset()
		tok = 0
	}
	for _, u := range units {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		ut := CountTokens(u)
		if ut > cfg.MaxTokens {
			flush()
			out = append(out, splitLargeUnit(u, cfg)...)
			continue
		}
		needSep := cur.Len() > 0
		extra := ut
		if needSep {
			extra += CountTokens(sep)
		}
		if tok+extra > cfg.TargetTokens && tok > 0 {
			prev := cur.String()
			flush()
			overlap := overlapTail(prev, cfg.OverlapTokens)
			if overlap != "" {
				cur.WriteString(overlap)
				if sep != "" {
					cur.WriteString(sep)
				}
				tok = CountTokens(cur.String())
			}
		}
		if cur.Len() > 0 {
			cur.WriteString(sep)
		}
		cur.WriteString(u)
		tok = CountTokens(cur.String())
	}
	flush()
	return out
}

func splitSentences(s string) []string {
	var (
		out []string
		cur strings.Builder
	)
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		cur.WriteRune(runes[i])
		if runes[i] == '.' || runes[i] == '!' || runes[i] == '?' {
			if i+1 == len(runes) || unicode.IsSpace(runes[i+1]) {
				out = append(out, strings.TrimSpace(cur.String()))
				cur.Reset()
			}
		}
	}
	if cur.Len() > 0 {
		out = append(out, strings.TrimSpace(cur.String()))
	}
	if len(out) == 0 {
		return []string{s}
	}
	return out
}

func tokenize(s string) []string {
	// Keep separators attached so Join reconstitutes approximately.
	var toks []string
	var b strings.Builder
	flushWord := func() {
		if b.Len() > 0 {
			toks = append(toks, b.String())
			b.Reset()
		}
	}
	for _, r := range s {
		switch {
		case unicode.IsSpace(r) || isPunct(r):
			flushWord()
			toks = append(toks, string(r))
		default:
			b.WriteRune(r)
		}
	}
	flushWord()
	return toks
}

func isPunct(r rune) bool {
	switch r {
	case ',', ';', ':', '.', '!', '?', '(', ')', '[', ']', '{', '}', '"', '\'':
		return true
	default:
		return false
	}
}

func overlapTail(text string, overlapTokens int) string {
	if overlapTokens <= 0 {
		return ""
	}
	toks := tokenize(text)
	if len(toks) == 0 {
		return ""
	}
	// Count non-whitespace tokens for overlap budget.
	var kept []string
	n := 0
	for i := len(toks) - 1; i >= 0 && n < overlapTokens; i-- {
		kept = append([]string{toks[i]}, kept...)
		if strings.TrimSpace(toks[i]) != "" && !isPunctRuneString(toks[i]) {
			n++
		} else if isPunctRuneString(toks[i]) {
			n++
		}
	}
	return strings.TrimSpace(strings.Join(kept, ""))
}

func isPunctRuneString(s string) bool {
	if len(s) != 1 {
		return false
	}
	return isPunct([]rune(s)[0])
}
