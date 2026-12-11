import { Code, ConnectError } from "@connectrpc/connect";
import { ViolationsSchema } from "./gen/buf/validate/validate_pb";

export type FieldErrors = Record<string, string>;

export type ParsedApiError = {
  code: Code;
  /** Safe, server-authored message. Never includes internal causes. */
  message: string;
  /** Keyed by Protobuf field path, e.g. "total_cents". */
  fieldErrors: FieldErrors;
  retryable: boolean;
};

const RETRYABLE_CODES: ReadonlySet<Code> = new Set([
  Code.Unavailable,
  Code.DeadlineExceeded,
  Code.Aborted,
]);

/**
 * Convert anything thrown by a Connect call into a stable UI shape.
 *
 * Protovalidate failures arrive as `buf.validate.Violations` details. Flatten
 * them so forms can show an error next to the offending field.
 */
export function parseApiError(error: unknown): ParsedApiError {
  if (!(error instanceof ConnectError)) {
    return {
      code: Code.Unknown,
      message: error instanceof Error ? error.message : "Unexpected error",
      fieldErrors: {},
      retryable: false,
    };
  }

  const fieldErrors: FieldErrors = {};
  for (const violations of error.findDetails(ViolationsSchema)) {
    for (const violation of violations.violations) {
      const fieldPath = violation.field?.elements
        .map((element) => element.fieldName)
        .filter(Boolean)
        .join(".");
      if (fieldPath && !fieldErrors[fieldPath]) {
        fieldErrors[fieldPath] = violation.message;
      }
    }
  }

  return {
    code: error.code,
    message: error.rawMessage || "Request failed",
    fieldErrors,
    retryable: RETRYABLE_CODES.has(error.code),
  };
}
