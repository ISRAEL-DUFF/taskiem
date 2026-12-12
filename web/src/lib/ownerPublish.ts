import { ApiError, post } from "../api";
import { stepUpAssert } from "../passkeys";

/**
 * Publishes a version, or approves a request to publish one (path is the
 * publish or the publish/approve address). A version with a step that
 * sends money out is the owner's to publish, with a passkey
 * (docs/governance.md, Workflows that pay): the server says so with 403
 * `owner_publishes`. For an owner it names the passkey to ask for; the
 * owner is asked, and the publish is sent again with it. Anyone else gets
 * the refusal as it is.
 */
export async function postPublish<T>(path: string, body?: Record<string, unknown>): Promise<T> {
  try {
    return await post<T>(path, body);
  } catch (e) {
    if (!asksOwnerPasskey(e)) throw e;
    const passkey = await stepUpAssert(String(e.body.operation), String(e.body.target));
    return post<T>(path, { ...(body ?? {}), passkey });
  }
}

/** Whether a publish was refused because an owner's passkey is wanted, and this person is an owner who can give one. */
export function asksOwnerPasskey(e: unknown): e is ApiError {
  return (
    e instanceof ApiError &&
    e.status === 403 &&
    e.body.code === "owner_publishes" &&
    e.body.step_up === "required" &&
    typeof e.body.operation === "string" &&
    typeof e.body.target === "string"
  );
}
