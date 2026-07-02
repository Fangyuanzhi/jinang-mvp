// Package sensitive provides content filtering capabilities.
package sensitive

import (
	"bufio"
	"bytes"
	"embed"
	"strings"
	"sync"
	"unicode/utf8"
)

//go:embed words.txt
var wordsFS embed.FS

// Filter manages sensitive word detection.
type Filter struct {
	words []string
	once  sync.Once
}

// GlobalFilter is the package-level filter instance.
var GlobalFilter = &Filter{}

// Load reads the sensitive word list from embedded file.
func (f *Filter) Load() error {
	var err error
	f.once.Do(func() {
		err = f.load()
	})
	return err
}

func (f *Filter) load() error {
	data, err := wordsFS.ReadFile("words.txt")
	if err != nil {
		return err
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f.words = append(f.words, line)
	}

	return scanner.Err()
}

// Scan checks if content contains any sensitive word.
// Returns the first matched word or empty string if clean.
func (f *Filter) Scan(content string) string {
	if len(f.words) == 0 {
		_ = f.Load()
	}

	for _, word := range f.words {
		if strings.Contains(content, word) {
			return word
		}
	}
	return ""
}

// ScanAll finds all sensitive words in content.
func (f *Filter) ScanAll(content string) []string {
	if len(f.words) == 0 {
		_ = f.Load()
	}

	var matches []string
	for _, word := range f.words {
		if strings.Contains(content, word) {
			matches = append(matches, word)
		}
	}
	return matches
}

// ValidateLength checks content length constraints.
func ValidateLength(content string, minLen, maxLen int) bool {
	length := utf8.RuneCountInString(content)
	return length >= minLen && length <= maxLen
}

// CheckFinanceCompliance checks finance-specific compliance rules.
// Returns true if content violates finance compliance.
func CheckFinanceCompliance(title, content string) (violation string) {
	financeKeywords := []string{
		"买入必赚", "抄底必涨", "稳赚不赔",
		"代买股票", "内部消息", "推荐股票",
	}
	for _, kw := range financeKeywords {
		if strings.Contains(title, kw) || strings.Contains(content, kw) {
			return "财经内容违规: " + kw
		}
	}
	return ""
}

// CheckTicketCompliance checks ticket-specific compliance rules.
func CheckTicketCompliance(title, content string) (violation string) {
	ticketKeywords := []string{
		"代抢", "抢票脚本", "黄牛票",
		"最优价格", "最便宜", "必买", "代买",
	}
	for _, kw := range ticketKeywords {
		if strings.Contains(title, kw) || strings.Contains(content, kw) {
			return "票务内容违规: " + kw
		}
	}
	return ""
}
