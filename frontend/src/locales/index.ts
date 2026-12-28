import i18n from "i18next";
import { initReactI18next } from "react-i18next";

import ptBR from "./pt-BR/translation.json";
import enUS from "./en-US/translation.json";
import es from "./es/translation.json";

export const SUPPORTED_LANGUAGES = ["pt-BR", "en-US", "es"] as const;

export type SupportedLanguage = (typeof SUPPORTED_LANGUAGES)[number];

export const DEFAULT_LANGUAGE: SupportedLanguage = "pt-BR";

i18n.on("languageChanged", (language) => {
  document.documentElement.lang = language;
});

void i18n.use(initReactI18next).init({
  resources: {
    "pt-BR": {
      translation: ptBR,
    },
    "en-US": {
      translation: enUS,
    },
    es: {
      translation: es,
    },
  },
  lng: DEFAULT_LANGUAGE,
  fallbackLng: "en-US",
  supportedLngs: [...SUPPORTED_LANGUAGES],
  load: "currentOnly",
  interpolation: {
    escapeValue: false,
  },
});

export default i18n;
