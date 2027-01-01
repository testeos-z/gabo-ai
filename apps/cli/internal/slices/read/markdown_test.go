package read

import (
	"strings"
	"testing"
)

func TestPageDangerousAutolinkHasNoHref(t *testing.T) {
	body, _, err := markdown("Unsafe <javascript:alert(1)> and safe <https://example.com/doc>.\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, "href=\"javascript") {
		t.Errorf("the autolink keeps a javascript href: %s", body)
	}
	if !strings.Contains(body, "href=\"https://example.com/doc\"") {
		t.Errorf("a safe autolink lost its href: %s", body)
	}
}

func TestPageExternalImageIsNotImg(t *testing.T) {
	body, _, err := markdown("Logo: ![logo](https://evil.example/x.png) and ![local](pic.png)\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"<img", "src="} {
		if strings.Contains(body, bad) {
			t.Errorf("the document image is emitted with %q: %s", bad, body)
		}
	}
	if !strings.Contains(body, "logo") {
		t.Errorf("the alt text of the image is lost: %s", body)
	}
}
