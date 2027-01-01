/**
 * ESLint rule: interface text belongs in the message files. It reports only what is certainly
 * text for a reader, so ordinary code raises no false alarm. The browser test of shown texts
 * finds the rest. The story S-003 lists what the rule reports and what it cannot find.
 */
import { hasAccentedLetter } from "./accented-letters.mjs";

/** The files that ESLint reads. The accent check reads the others. */
export const scriptExtensions = ["js", "jsx", "mjs", "cjs", "ts", "tsx", "mts", "cts"];

const allowedTexts = ["VI", "EN"];
const allowedParts = /&#?\w+;|%s|\bDSeller\b/g;

/** Names of attributes, properties and variables whose value a reader sees. */
const shownNames = new Set([
  "alt",
  "label",
  "title",
  "subtitle",
  "text",
  "message",
  "heading",
  "description",
  "placeholder",
  "caption",
  "hint",
  "tooltip",
  "summary",
  "children",
  "textContent",
  "innerHTML",
  "__html",
  "aria-label",
  "aria-description",
  "aria-placeholder",
  "aria-roledescription",
  "aria-valuetext",
]);
const shownNameEnding = /(?:Label|Title|Text|Message|Heading|Description|Placeholder)$/;

/** @type {import("eslint").Rule.RuleModule} */
export const noInterfaceText = {
  meta: {
    type: "problem",
    schema: [],
    messages: { found: 'Interface text "{{text}}" belongs in the message files' },
  },

  create(context) {
    const reported = new Set();
    const textsForDevelopers = new Set();

    /** Reports the text once, when it is of the given kind. */
    function check(node, isKind) {
      const text = textOf(node).replace(allowedParts, "").trim();
      if (reported.has(node) || allowedTexts.includes(text) || !isKind(text)) return;

      reported.add(node);
      context.report({ loc: startOfText(node), messageId: "found", data: { text } });
    }

    function checkShown(expression, isKind) {
      for (const node of possibleTexts(expression)) check(node, isKind);
    }

    function checkNamed(nameNode, value) {
      if (isShownName(nameOf(nameNode))) checkShown(value, startsWithCapital);
    }

    /** Skips the spaces and line breaks before a text between tags. */
    function startOfText(node) {
      const spaces = node.type === "JSXText" ? node.value.search(/\S/) : 0;

      return {
        start: context.sourceCode.getLocFromIndex(node.range[0] + spaces),
        end: node.loc.end,
      };
    }

    return {
      // ESLint visits a call before its arguments.
      ":matches(NewExpression, CallExpression)"(node) {
        if (!isForDevelopers(node)) return;

        for (const text of node.arguments.flatMap(possibleTexts)) textsForDevelopers.add(text);
      },

      JSXText: (node) => check(node, hasLetter),
      ":matches(JSXElement, JSXFragment) > :matches(JSXExpressionContainer, JSXSpreadChild)": (
        node,
      ) => checkShown(node, hasLetter),
      JSXAttribute(node) {
        if (isShownName(nameOf(node.name))) checkShown(node.value, hasLetter);
      },

      Property: (node) => checkNamed(node.key, node.value),
      PropertyDefinition: (node) => checkNamed(node.key, node.value),
      VariableDeclarator: (node) => checkNamed(node.id, node.init),
      AssignmentPattern: (node) => checkNamed(node.left, node.right),
      AssignmentExpression: (node) => checkNamed(node.left.property ?? node.left, node.right),

      ":matches(Literal, TemplateLiteral, TSTemplateLiteralType)"(node) {
        check(node, hasAccentedLetter);
        if (!textsForDevelopers.has(node)) check(node, isPhrase);
      },
      ":matches(Identifier, JSXIdentifier, PrivateIdentifier)": (node) =>
        check(node, hasAccentedLetter),
    };
  },
};

function hasLetter(text) {
  return /\p{L}/u.test(text);
}

function startsWithCapital(text) {
  return /^\P{L}*\p{Lu}/u.test(text);
}

/** "Save product" and "A new product", but not "M4 6h16", "Content-Type" or "flex p-2". */
function isPhrase(text) {
  const otherWords = text.split(/\s+/).filter(hasLetter).slice(1);

  return (
    /^\P{L}*(?:\p{Lu}\p{L}|[AI]\s+\p{Ll}{2})/u.test(text) && otherWords.some(startsWithLetter)
  );
}

function startsWithLetter(word) {
  return /^\P{L}?\p{L}/u.test(word);
}

function isShownName(name) {
  return shownNames.has(name) || shownNameEnding.test(name);
}

function nameOf(node) {
  return String(node.name ?? node.value ?? "");
}

function textOf(node) {
  switch (node.type) {
    case "Identifier":
    case "JSXIdentifier":
    case "PrivateIdentifier":
      return node.name;
    case "TemplateLiteral":
    case "TSTemplateLiteralType":
      // A digit stands for each inserted value, so that it is no letter and no space.
      return node.quasis.map((part) => part.value.cooked).join("0");
    default:
      if (node.regex) return node.regex.pattern;

      return typeof node.value === "string" ? node.value : "";
  }
}

/**
 * The texts that an expression can give as its value, however deep. Not a condition or a key, which
 * are no value, and not what is inside a call or a function: `formatDate(d, "short")`.
 */
function possibleTexts(node) {
  if (node?.type === "Literal") return [node];
  if (node?.type === "TemplateLiteral") return [node, ...node.expressions.flatMap(possibleTexts)];

  return possibleValues(node).flatMap(possibleTexts);
}

/** The inner expressions of which one can become the value, or a part of it. */
function possibleValues(node) {
  switch (node?.type) {
    case "JSXExpressionContainer":
    case "JSXSpreadChild":
    case "ChainExpression":
    case "TSAsExpression":
    case "TSNonNullExpression":
    case "TSSatisfiesExpression":
    case "TSTypeAssertion":
      return [node.expression];
    case "AwaitExpression":
    case "SpreadElement":
      return [node.argument];
    case "ConditionalExpression":
      return [node.consequent, node.alternate];
    case "LogicalExpression":
      // `a && b` shows a only when it is empty.
      return node.operator === "&&" ? [node.right] : [node.left, node.right];
    case "BinaryExpression":
      return node.operator === "+" ? [node.left, node.right] : [];
    case "AssignmentExpression":
      return [node.right];
    case "SequenceExpression":
      return [node.expressions.at(-1)];
    case "MemberExpression":
      return [node.object]; // { draft: "Draft" }[status]
    case "ArrayExpression":
      return node.elements;
    case "ObjectExpression":
      return node.properties.map((property) => property.value ?? property);
    default:
      return [];
  }
}

/** A call whose texts only a developer reads: `new Error("...")`, `super("...")`, `console`. */
function isForDevelopers({ type, callee }) {
  if (type === "NewExpression") return /(?:Error|Exception)$/.test(nameOf(callee));

  return callee.type === "Super" || callee.object?.name === "console";
}
