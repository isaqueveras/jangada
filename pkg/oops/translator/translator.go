package translator

import "sync"

var (
	mu           sync.RWMutex
	translations = map[string]map[string]string{
		"pt": {
			"sql.not_found":         "Registro não encontrado no banco de dados",
			"internal.server_error": "Erro interno no servidor",
		},
		"en": {
			"sql.not_found":         "Record not found in the database",
			"internal.server_error": "Internal server error",
		},
	}
)

// SetTranslation sets a translation for a given language and key.
func SetTranslation(lang, key, message string) {
	mu.Lock()
	defer mu.Unlock()
	if translations[lang] == nil {
		translations[lang] = make(map[string]string)
	}
	translations[lang][key] = message
}

// T returns a translated message for the given key.
func T(key string, defaultMsg ...string) string {
	lang := "en"

	mu.RLock()
	defer mu.RUnlock()

	if langMap, ok := translations[lang]; ok {
		if msg, found := langMap[key]; found {
			return msg
		}
	}

	if len(defaultMsg) != 0 {
		return defaultMsg[0]
	}

	return "<null>"
}
