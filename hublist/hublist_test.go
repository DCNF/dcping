package hublist

import (
	"bytes"
	"testing"
)

func TestXMLListWriterLineGolden(t *testing.T) {
	var buf bytes.Buffer
	w := NewXMLWriter(&buf)
	w.Headers(false)
	err := w.WriteHub(Hub{
		Name:        "Example Hub",
		Address:     "adcs://example.org:411",
		Description: "Hub description",
		Encoding:    "CP1251",
		Failover:    "adc://example.org:411",
		Users:       123,
		Shared:      Size(115350897664),
		Software:    "test-hub",
		Status:      "Online",
		ErrCode:     226,
		KeyPrints:   []string{"kp1", "kp2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	want := "<Hub Name=\"Example Hub\" Address=\"adcs://example.org:411\" Description=\"Hub description\" Encoding=\"CP1251\" Failover=\"adc://example.org:411\" Shared=\"115350897664\" Software=\"test-hub\" Status=\"Online\" Users=\"123\" ErrCode=\"226\" KP=\"kp1\" KP=\"kp2\"></Hub>\n"
	if got := buf.String(); got != want {
		t.Fatalf("xml-line output mismatch:\ngot:  %q\nwant: %q", got, want)
	}
}
