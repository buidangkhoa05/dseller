// Plain JavaScript, because the ESLint rule uses it too.

/**
 * Whether the text has a letter outside a to z. Accents can also be typed as separate characters
 * (Unicode form NFD), so they are joined with their letter first.
 *
 * @param {string} text
 */
export function hasAccentedLetter(text) {
  return /[^\P{L}a-zA-Z]/u.test(text.normalize("NFC"));
}
