import polyglotI18nProvider from "ra-i18n-polyglot";
import englishMessages from "ra-language-english";
import type { TranslationMessages } from "react-admin";
import { raGerman } from "./raGerman";
import { en } from "./en";
import { de } from "./de";

export type UILanguage = "en" | "de";

export const locales = [
  { locale: "en", name: "English" },
  { locale: "de", name: "Deutsch" },
];

type Tree = { [key: string]: string | Tree };

// Deep merge: values of `over` win; nested objects are merged, so a missing translation falls back to `base`.
export const mergeMessages = (base: Tree, over: Tree): Tree => {
  const result: Tree = { ...base };
  for (const [key, value] of Object.entries(over)) {
    const current = result[key];
    result[key] =
      typeof value === "object" && typeof current === "object"
        ? mergeMessages(current, value)
        : value;
  }
  return result;
};

const english = mergeMessages(
  englishMessages as unknown as Tree,
  en as unknown as Tree,
);

// German on top of English: a key that is not translated yet shows the English text, not the key.
const german = mergeMessages(
  english,
  mergeMessages(raGerman as unknown as Tree, de as unknown as Tree),
);

const messages: Record<UILanguage, TranslationMessages> = {
  en: english as unknown as TranslationMessages,
  de: german as unknown as TranslationMessages,
};

// react-admin's i18n: Polyglot with English and German; the instance's locale.ui_language is the default, a
// user's choice in the app bar is kept by react-admin's store.
export const createI18nProvider = (defaultLanguage: UILanguage) =>
  polyglotI18nProvider(
    (locale) => messages[locale as UILanguage] ?? messages.en,
    defaultLanguage,
    locales,
    { allowMissing: true },
  );
