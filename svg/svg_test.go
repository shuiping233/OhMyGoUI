package svg

import "testing"

func TestSharedIconsParse(t *testing.T) {
	if Search == nil || Close == nil || ChevronDown == nil {
		t.Fatal("shared icons did not parse")
	}
}

func TestRawSvgParse(t *testing.T) {
	icon := RawSvgParse(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 4h16"/></svg>`)
	if icon == nil {
		t.Fatal("raw svg did not parse")
	}
}
