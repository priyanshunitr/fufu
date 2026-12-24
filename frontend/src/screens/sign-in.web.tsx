import { useState, type FormEvent } from "react";
import { Redirect } from "../navigation";
import { useAuth, type AuthOptions } from "../features/auth/AuthProvider";
import { useResource } from "../lib/useResource";
import { api, message } from "../lib/api";
import "./welcome.css";

export default function WebSignIn() {
  const { user, signIn, signInWithPassword } = useAuth();
  const options = useResource<AuthOptions>("/auth/options");
  const [register, setRegister] = useState(false);
  const [sent, setSent] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [visible, setVisible] = useState(false);
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  if (user) return <Redirect href={user.onboarded ? "/discover" : "/onboarding"} />;
  const passwordMode = !options.data || options.data.mode === "password";
  const action = passwordMode ? (register ? "Create account" : "Sign in") :
    sent ? "Verify code" : options.data?.email_code_required ? "Send code" : "Continue";

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (busy || !options.data) return;
    setBusy(true);
    setError("");
    try {
      if (passwordMode) {
        await signInWithPassword(email.trim(), password, register);
      } else if (options.data.email_code_required && !sent) {
        await api("/auth/request-code", { method: "POST", body: { email: email.trim() } });
        setSent(true);
        return;
      } else {
        await signIn(email.trim(), sent ? code : undefined);
      }
    } catch (err) {
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="welcome">
      <section className="sky" aria-label="fufu">
        <div className="wordmark"><img src="/mark.svg" alt="" />fufu</div>
        <h1>Good things<br />start with <em>hello.</em></h1>
        <img className="birds" src="/birds.svg" alt="" />
      </section>
      <section className="signin-panel">
        <div className="signin-body">
          <h2>{register ? "Create your account" : sent ? "Check your inbox" : "Welcome back"}</h2>
          <p>{sent ? "Enter the six-digit code we sent you." : register ? "Meet people who share your interests." : "Sign in to pick up where you left off."}</p>
          <form onSubmit={submit}>
            <label htmlFor="email">Email address</label>
            <input id="email" name="email" type="email" placeholder="you@example.com" autoComplete="email" required readOnly={sent} value={email} onChange={e => setEmail(e.target.value)} />
            {passwordMode && <>
              <label htmlFor="password">Password</label>
              <div className="password-field">
                <input id="password" name="password" type={visible ? "text" : "password"} placeholder={register ? "At least 6 characters" : "Enter your password"} autoComplete={register ? "new-password" : "current-password"} minLength={register ? 6 : undefined} required value={password} onChange={e => setPassword(e.target.value)} />
                <button type="button" aria-label={visible ? "Hide password" : "Show password"} onClick={() => setVisible(!visible)}>
                  <svg width="21" height="21" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round"><path d="M2 12Q12 -3 22 12Q12 27 2 12Z"/><circle cx="12" cy="12" r="3"/>{visible && <path d="M3 3L21 21" />}</svg>
                </button>
              </div>
              {!register && <a className="trouble" href="/support">Trouble signing in?</a>}
            </>}
            {sent && <>
              <label htmlFor="code">Email code</label>
              <input id="code" autoComplete="one-time-code" inputMode="numeric" pattern="[0-9]{6}" maxLength={6} required value={code} onChange={e => setCode(e.target.value)} />
              <button className="trouble" type="button" onClick={() => {setSent(false); setCode(""); setError("");}}>Change email</button>
            </>}
            {(error || options.error) && <p role="alert">{options.error ? "Couldn’t connect to fufu. Please try again." : error}</p>}
            {options.error ? <button type="button" className="primary" onClick={options.refresh}>Reconnect</button> :
              <button type="submit" className="primary" disabled={options.loading || busy}>{busy ? "Please wait…" : options.loading ? "Connecting…" : action}</button>}
          </form>
          {passwordMode && <div className="switch">{register ? "Already have an account?" : "New to fufu?"} <button type="button" disabled={busy} onClick={() => {
            setRegister(!register); setPassword(""); setVisible(false); setError("");
          }}>{register ? "Sign in" : "Create an account"}</button></div>}
        </div>
        <footer><span>18+ only</span><a href="/rules">Community rules</a><a href="/privacy">Privacy</a><a href="/support">Help</a></footer>
      </section>
    </main>
  );
}
