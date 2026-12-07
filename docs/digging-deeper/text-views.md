# Text Views and Mail

- [Plain-text views](#plain-text-views)
- [Sending mail](#sending-mail)

## Plain-text views

A file with the `.txt.blade` extension is a plain-text view. It has the same directives and components as an HTML view, but its output isn't escaped as HTML. `resources/views/emails/welcome.txt.blade` is the text view `emails.welcome`, so an HTML view and a text view may share a name.

A text view includes text views and renders text components. In a text view, `@include("emails.footer")` renders `emails/footer.txt.blade`, and `<x-button>` renders `components/button.txt.blade`.

## Sending mail

Mail messages take a view's full name, so pass it through `blade.Name`. The HTML part and the text part may use one name:

```go
email, err := mail.Render(ctx, mail.Message{
	To:       []mail.Address{{Email: user.Email}},
	Subject:  "Welcome",
	View:     blade.Name("emails.welcome"),
	TextView: blade.Name("emails.welcome"),
	Data:     map[string]any{"Name": user.Name},
})
```

```blade
{{-- resources/views/emails/welcome.txt.blade --}}

Hi {{ Name }},

Thanks for signing up.
@include("emails.footer")
```

Stacks work in an email's HTML view as they do in a page, so a component may `@push` styles to the email's head.
