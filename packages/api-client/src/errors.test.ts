import { Code, ConnectError } from "@connectrpc/connect";
import { describe, expect, it } from "vitest";
import { parseApiError } from "./errors";

describe("parseApiError", () => {
  it("keeps the safe server message and code", () => {
    const parsed = parseApiError(new ConnectError("order not found", Code.NotFound));

    expect(parsed.code).toBe(Code.NotFound);
    expect(parsed.message).toBe("order not found");
    expect(parsed.fieldErrors).toEqual({});
    expect(parsed.retryable).toBe(false);
  });

  it("marks transient transport failures as retryable", () => {
    const parsed = parseApiError(new ConnectError("upstream unavailable", Code.Unavailable));

    expect(parsed.retryable).toBe(true);
  });

  it("falls back to Error messages for non-Connect failures", () => {
    const parsed = parseApiError(new Error("network down"));

    expect(parsed.code).toBe(Code.Unknown);
    expect(parsed.message).toBe("network down");
    expect(parsed.retryable).toBe(false);
  });
});
