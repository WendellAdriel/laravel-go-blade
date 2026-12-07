package runtime

import "html/template"

// asHTML returns the output of render: HTML from an HTML view, or text from
// a text view, which text/template writes as it is.
func asHTML(rendered any) template.HTML {
	switch v := rendered.(type) {
	case template.HTML:
		return v
	case string:
		return template.HTML(v) // #nosec G203 -- a text view renders text that the text page writes as it is.
	}

	return template.HTML(display(rendered)) // #nosec G203 -- render returns what its view wrote, already escaped for the page.
}
