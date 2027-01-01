import { hasAccentedLetter } from "./accented-letters.mjs";

/** Hold only ordinary text, so the colour check and the accent check make an exception for them. */
export const messageFiles = ["i18n/vi.json", "i18n/en.json"];

/** Names with accents that may stand in an English text, such as "Việt Nam". */
const allowedNames: string[] = [];

/**
 * Lists what is wrong in the message files, as "language: key problem". Takes the JSON text of each
 * language.
 */
export function findMessageProblems(files: Record<string, string>): string[] {
  const messages = Object.entries(files).map(([language, file]) => {
    const content: unknown = JSON.parse(file);

    return { language, file, content, entries: listEntries(content) };
  });
  const allKeys = new Set(messages.flatMap(({ entries }) => entries.map(({ key }) => key)));

  return messages.flatMap(({ language, file, content, entries }) => {
    const texts = entries.flatMap(({ key, value }) =>
      isText(value) ? [{ key, text: value }] : [],
    );
    const keysWithText = new Set(texts.map(({ key }) => key));
    const missingKeys = [...allKeys].filter((key) => !keysWithText.has(key));

    return [
      ...missingKeys.map((key) => `${key} is missing or empty`),
      ...texts.flatMap(({ key, text }) =>
        findTextProblems(language, text).map((problem) => `${key} ${problem}`),
      ),
      ...(countWrittenKeys(file) === countKeys(content) ? [] : ["a key is there twice"]),
    ].map((problem) => `${language}: ${problem}`);
  });
}

function findTextProblems(language: string, text: string): string[] {
  const problems: string[] = [];

  // Our font does not draw accents that are separate characters.
  if (text !== text.normalize("NFC")) problems.push("is not in Unicode form NFC");

  if (language === "en" && hasAccentedLetter(withoutAllowedNames(text))) {
    problems.push("has a letter outside a to z");
  }

  return problems;
}

function withoutAllowedNames(text: string): string {
  return allowedNames.reduce((rest, name) => rest.replaceAll(name, ""), text);
}

type Entry = { key: string; value: unknown };

/** Everything that is not a filled group, with its full key, such as "notFound.title". */
function listEntries(value: unknown, key = ""): Entry[] {
  if (!isFilledGroup(value)) return [{ key, value }];

  return Object.entries(value).flatMap(([name, child]) =>
    listEntries(child, key ? `${key}.${name}` : name),
  );
}

function isText(value: unknown): value is string {
  return typeof value === "string" && value.trim() !== "";
}

function isFilledGroup(value: unknown): value is Record<string, unknown> {
  return isObject(value) && !Array.isArray(value) && Object.keys(value).length > 0;
}

function isObject(value: unknown): value is object {
  return typeof value === "object" && value !== null;
}

/** JSON.parse keeps only the last of two equal keys, so the keys are also counted in the file. */
function countWrittenKeys(file: string): number {
  const textsAndKeys = file.matchAll(/"(?:[^"\\]|\\.)*"(\s*:)?/g);

  return [...textsAndKeys].filter(([, colon]) => colon).length;
}

function countKeys(value: unknown): number {
  if (!isObject(value)) return 0;

  const children: unknown[] = Object.values(value);
  const ownKeys = Array.isArray(value) ? 0 : children.length;

  return children.reduce<number>((sum, child) => sum + countKeys(child), ownKeys);
}
