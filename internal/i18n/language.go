package i18n

type Language string

const (
	LanguageChinese Language = "zh"
	LanguageEnglish Language = "en"
)

func NormalizeLanguage(language Language) Language {
	switch language {
	case LanguageEnglish:
		return LanguageEnglish
	default:
		return LanguageChinese
	}
}

func (l Language) Toggle() Language {
	if NormalizeLanguage(l) == LanguageEnglish {
		return LanguageChinese
	}
	return LanguageEnglish
}

func (l Language) DisplayName() string {
	if NormalizeLanguage(l) == LanguageEnglish {
		return "English"
	}
	return "中文"
}

func (l Language) IsEnglish() bool {
	return NormalizeLanguage(l) == LanguageEnglish
}
