import { ApiError } from "../api";
import { useAuth } from "../auth";

/** Somebody with no password or passkey of their own yet, who signed in a
 * while ago: signing in once more is their proof (api/passkeys.go
 * proveFactor), and this is the way to do it. */
export function SignInAgain({ error }: { error: unknown }) {
  const { logout } = useAuth();
  const reauth = error instanceof ApiError ? error.body.reauth : undefined;
  if (!Array.isArray(reauth) || !reauth.includes("sign_in")) return null;
  return (
    <div className="notice" role="status" data-testid="sign-in-again">
      <p>
        It has been more than 10 minutes since you signed in. Sign in once more, the way you did before, then come back
        here and add it.
      </p>
      <button className="small primary" type="button" onClick={() => void logout()}>
        Sign in again
      </button>
    </div>
  );
}
