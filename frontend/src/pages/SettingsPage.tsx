import { useTranslation } from "react-i18next";
import { Button } from "../components/ui/Button";
import { SUPPORTED_LANGUAGES, type SupportedLanguage } from "../locales";
import { THEME_PREFERENCES, type ThemePreference } from "../hooks/useTheme";

interface SettingsPageProps {
  theme: ThemePreference;
  onThemeChange: (theme: ThemePreference) => void;
}

const languageLabels: Record<SupportedLanguage, string> = {
  "pt-BR": "Português (Brasil)",
  "en-US": "English (US)",
  es: "Español",
};

export function SettingsPage({ theme, onThemeChange }: SettingsPageProps) {
  const { t, i18n } = useTranslation();

  return (
    <section className="flex w-full flex-col gap-6">
      <h1 className="text-2xl font-semibold tracking-tight">
        {t("settings.title")}
      </h1>
      <div className="flex flex-col gap-6 rounded-xl border border-border bg-surface p-5">
        <h2 className="text-lg font-semibold">{t("settings.general")}</h2>
        <fieldset className="flex flex-col gap-3">
          <legend className="mb-3 font-medium">{t("settings.language")}</legend>
          <div className="flex flex-wrap gap-2">
            {SUPPORTED_LANGUAGES.map((language) => (
              <Button
                key={language}
                variant={
                  i18n.resolvedLanguage === language ? "primary" : "secondary"
                }
                aria-pressed={i18n.resolvedLanguage === language}
                onClick={() => void i18n.changeLanguage(language)}
              >
                {languageLabels[language]}
              </Button>
            ))}
          </div>
        </fieldset>
        <div className="border-t border-border" />
        <fieldset className="flex flex-col gap-3">
          <legend className="mb-3 font-medium">{t("settings.theme")}</legend>
          <div className="flex flex-wrap gap-2">
            {THEME_PREFERENCES.map((preference) => (
              <Button
                key={preference}
                variant={theme === preference ? "primary" : "secondary"}
                aria-pressed={theme === preference}
                onClick={() => onThemeChange(preference)}
              >
                {t(`settings.themes.${preference}`)}
              </Button>
            ))}
          </div>
        </fieldset>
      </div>
    </section>
  );
}
