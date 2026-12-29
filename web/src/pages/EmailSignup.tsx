import { useRef, useState } from "react";
import { Link } from "react-router-dom";
import { post, type TermsAsked } from "../api";
import { termsChanged, termsShown } from "../lib/terms";
import { ErrorBox, Field, PasswordInput, useAction } from "../ui";
import { BUSINESS_KINDS, type BusinessKind, startLanding } from "./StartSomething";

// Signing up with an email (docs/onboarding.md#signup): the business's
// name, the person's name, an email and a password, and what the business
// does, sent to POST /v1/signup. The way in links it ("Sign up your business with email")
// beside the phone. The person is signed in at once and lands on Get
// started.

/** The fewest characters a password may have (api/password.go). */
const MIN_PASSWORD = 12;

export function EmailSignup({
  terms: asked,
  onPhone,
}: {
  /** The terms and privacy notice to agree to, when the server has them. */
  terms?: TermsAsked;
  /** Back to the phone way in. */
  onPhone?: () => void;
}) {
  const [business, setBusiness] = useState("");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [kind, setKind] = useState<BusinessKind | "">("");
  const [agree, setAgree] = useState(false);
  // Others came into force while the form was open.
  const [changed, setChanged] = useState<TermsAsked>();
  const terms = changed ?? asked;
  // Bots fill every field they find; people never see this one.
  const [website, setWebsite] = useState("");
  const [done, setDone] = useState(false);
  const act = useAction();
  // A second press before the page has drawn the button off makes nothing more.
  const sending = useRef(false);
  return (
    <div className="login card way-in" data-testid="email-signup">
      <h1>Start your business</h1>
      <p className="way-in-line">For a business, with an email and a password. Only buying from or chatting with businesses? Use your phone number.</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (done || sending.current) return;
          sending.current = true;
          void act.run(async () => {
            try {
              await post("/v1/signup", {
                tenant: business.trim(),
                name: name.trim(),
                email: email.trim(),
                password,
                kinds: kind ? [kind] : [],
                ...(terms ? { accept_terms: agree, ...termsShown(terms) } : {}),
                ...(website ? { website } : {}),
              });
            } catch (e) {
              const now = termsChanged(e);
              if (now) {
                setChanged(now);
                setAgree(false);
              }
              throw e;
            } finally {
              sending.current = false;
            }
            setDone(true);
            // Signed in already: a fresh page in the new business.
            window.location.assign(startLanding("business"));
          }, false);
        }}
      >
        <Field label="Business name">
          <input value={business} onChange={(e) => setBusiness(e.target.value)} required minLength={2} maxLength={80} autoComplete="organization" autoFocus />
        </Field>
        <Field label="Your name">
          <input value={name} onChange={(e) => setName(e.target.value)} required maxLength={80} autoComplete="name" />
        </Field>
        <Field label="Your email" hint="We send a link to it, to check it's yours.">
          <input type="email" inputMode="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="email" />
        </Field>
        <Field label="Password" hint={`At least ${MIN_PASSWORD} characters.`}>
          <PasswordInput
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={MIN_PASSWORD}
            maxLength={1024}
            autoComplete="new-password"
          />
        </Field>
        <fieldset className="start-kinds" data-testid="email-signup-kind">
          <legend>What does your business do?</legend>
          <p className="hint">This sets up what you see first. You can change it any time.</p>
          {BUSINESS_KINDS.map((k) => (
            <label key={k.id} className="row">
              <input type="radio" name="kind" value={k.id} checked={kind === k.id} onChange={() => setKind(k.id)} required />
              <span>{k.label}</span>
            </label>
          ))}
        </fieldset>
        {terms && (
          <label className="row way-in-check">
            <input type="checkbox" checked={agree} onChange={(e) => setAgree(e.target.checked)} required />
            <span>
              I agree to Taskiem's{" "}
              <a href={terms.url} target="_blank" rel="noreferrer">
                terms and privacy notice
              </a>
            </span>
          </label>
        )}
        <div className="sr-only" aria-hidden="true">
          <label>
            Leave this empty
            <input tabIndex={-1} autoComplete="off" name="website" value={website} onChange={(e) => setWebsite(e.target.value)} />
          </label>
        </div>
        <ErrorBox error={act.error} />
        <button className="primary" type="submit" disabled={act.busy || done}>
          {act.busy || done ? "Starting…" : "Start my business"}
        </button>
      </form>
      <p className="hint way-in-other">
        Already have an account? <Link to="/login?with=email">Sign in with email</Link>
      </p>
      {onPhone && (
        <p className="hint way-in-other">
          <button type="button" className="link" disabled={act.busy || done} onClick={onPhone}>
            Use my phone number instead
          </button>
        </p>
      )}
    </div>
  );
}
