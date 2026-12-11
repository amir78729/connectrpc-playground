import type { Interceptor, Transport } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";

export type ApiTransportOptions = {
  /** Origin that serves the Connect handler, e.g. "http://localhost:8080". */
  baseUrl: string;
  /** Demo bearer token. Replace with a real access token flow in production. */
  token: string;
};

/**
 * Build the single transport used by web and admin clients.
 *
 * JSON is used instead of binary Protobuf so requests stay readable in
 * DevTools. `useHttpGet` lets side-effect-free RPCs use HTTP GET and therefore
 * ETag revalidation.
 */
export function createApiTransport({ baseUrl, token }: ApiTransportOptions): Transport {
  return createConnectTransport({
    baseUrl,
    useBinaryFormat: false,
    useHttpGet: true,
    interceptors: [authHeader(token)],
  });
}

/**
 * Attach the bearer token to every call.
 *
 * A production app would add a single-flight refresh here: on
 * `Code.Unauthenticated`, refresh once and replay the request, while other
 * concurrent requests wait for the same refresh promise.
 */
function authHeader(token: string): Interceptor {
  return (next) => async (request) => {
    request.header.set("Authorization", `Bearer ${token}`);
    return next(request);
  };
}
