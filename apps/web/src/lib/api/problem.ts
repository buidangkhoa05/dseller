import type { Messages } from "@/i18n/messages";

/** Why a call gave no data. The two kinds keep a code from the API apart from our own. */
export type ApiProblem =
  /** No answer in time, or an answer that does not match the contract. */
  | { kind: "unreachable" }
  /** An error in the shape that every endpoint shares. */
  | { kind: "refused"; code: string };

/** The key of the text for a problem, in the group "apiProblem" of the message files. */
export function messageKeyFor(problem: ApiProblem): keyof Messages["apiProblem"] {
  if (problem.kind === "unreachable") return "unreachable";

  // Not a lookup in an object: that finds something for a code such as `toString`.
  switch (problem.code) {
    case "unavailable":
      return "unavailable";
    default:
      return "general";
  }
}
