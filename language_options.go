package fortniteapicom

type languageOptions struct {
	language string
}

type LanguageOption func(*languageOptions)

func WithLanguage(lang string) LanguageOption {
	return func(o *languageOptions) {
		o.language = lang
	}
}
