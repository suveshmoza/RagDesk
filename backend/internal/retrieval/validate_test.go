package retrieval_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

func TestValidateQuestionStripsBOMAndCRLF(t *testing.T) {
	got, err := retrieval.ValidateQuestion("\ufeffhello\r\nworld\r!", 4000)
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello\nworld\n!" {
		t.Fatalf("got %q", got)
	}
}

func TestValidateQuestionTrimsButKeepsInternalBlankLines(t *testing.T) {
	in := "  line one\n\n\nline two  "
	got, err := retrieval.ValidateQuestion(in, 4000)
	if err != nil {
		t.Fatal(err)
	}
	if got != "line one\n\n\nline two" {
		t.Fatalf("got %q", got)
	}
}

func TestValidateQuestionEmpty(t *testing.T) {
	cases := []string{"", "   ", "\n\t\n", "\ufeff  \r\n"}
	for _, q := range cases {
		_, err := retrieval.ValidateQuestion(q, 4000)
		if providers.KindOf(err) != providers.KindInvalidRequest {
			t.Fatalf("q=%q kind=%v err=%v", q, providers.KindOf(err), err)
		}
	}
}

func TestValidateQuestionInvalidUTF8(t *testing.T) {
	_, err := retrieval.ValidateQuestion(string([]byte{0xff, 0xfe, 0xfd}), 4000)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

func TestValidateQuestionOversizeRunes(t *testing.T) {
	// Multi-byte runes must count as one character each.
	q := strings.Repeat("日", 10)
	if utf8.RuneCountInString(q) != 10 {
		t.Fatalf("setup rune count=%d", utf8.RuneCountInString(q))
	}
	if _, err := retrieval.ValidateQuestion(q, 10); err != nil {
		t.Fatal(err)
	}
	_, err := retrieval.ValidateQuestion(q+"!", 10)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

func TestValidateQuestionMaxCharsMustBePositive(t *testing.T) {
	_, err := retrieval.ValidateQuestion("hi", 0)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}
