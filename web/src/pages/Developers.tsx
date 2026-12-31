import { useRef, useState, type ReactNode } from "react";
import { Link } from "react-router-dom";
import contract from "../../../docs/contracts/app-v1.md?raw";
import appJson from "../../../examples/company-app/app.json?raw";
import go from "../../../examples/company-app/checks/signature.go?raw";
import java from "../../../examples/company-app/checks/Signature.java?raw";
import php from "../../../examples/company-app/checks/signature.php?raw";
import python from "../../../examples/company-app/checks/signature.py?raw";
import ruby from "../../../examples/company-app/checks/signature.rb?raw";
import server from "../../../examples/company-app/server.mjs?raw";
import helper from "../../../examples/company-app/taskiem.mjs?raw";
import { SectionIndex } from "../frame";
import { useMediaQuery } from "../kit";
import { bits, contractParts, type DocBlock } from "../lib/contractDoc";
import { SPLIT_FROM } from "../lib/frame";
import { saveFile } from "../lib/saveFile";
import { PageHeader } from "../ui";
import { Copy } from "./Forms";

// For the person who connects a company's own system to its app (docs/spec/
// business-apps.md §9.2, §10.2): the one rule first, then how to start, the
// check in their language, a sample to copy, and the whole contract, read
// from docs/contracts/app-v1.md. The code is examples/company-app's, which
// is run against Taskiem in its tests.

// The helper's own check, alone: one function between its two markers.
const node = `import crypto from "node:crypto";\n\n${helper.slice(helper.indexOf("/**\n * Whether a request"), helper.indexOf("/** Opens a PIN"))}`;

const CHECKS: [string, string][] = [
  ["Node", node],
  ["Python", python],
  ["PHP", php],
  ["Java", java],
  ["Go", go],
  ["Ruby", ruby],
];

const SAMPLE: { name: string; line: string; text: string; type: string }[] = [
  { name: "taskiem.mjs", line: "The helper: it checks the signature, gives one request one answer, opens your PIN, and sends messages. Nothing to install.", text: helper, type: "text/javascript" },
  { name: "server.mjs", line: "A savings club: a home card, a statement, saving and withdrawing. Put your own database in it.", text: server, type: "text/javascript" },
  { name: "app.json", line: "Its app, as one file.", text: appJson, type: "application/json" },
];

const PARTS = contractParts(contract).filter((p) => p.id !== "in-short");

function Words({ text }: { text: string }): ReactNode {
  return bits(text).map((b, i) => {
    const words = b.as === "code" ? <code key={i}>{b.text}</code> : b.as === "strong" ? <strong key={i}>{b.text}</strong> : b.text;
    return b.to ? (
      <a key={i} href={b.to}>
        {words}
      </a>
    ) : (
      words
    );
  });
}

function Code({ text, label, max }: { text: string; label: string; max?: boolean }) {
  return (
    <div className="dev-code">
      <Copy text={text} label={`Copy: ${label}`} />
      <pre tabIndex={0} aria-label={label} className={max ? "max" : undefined}>
        <code>{text.trimEnd()}</code>
      </pre>
    </div>
  );
}

function Block({ b, label }: { b: DocBlock; label: string }) {
  switch (b.kind) {
    case "h3":
      return (
        <h3 id={b.id}>
          <Words text={b.text} />
        </h3>
      );
    case "p":
      return (
        <p>
          <Words text={b.text} />
        </p>
      );
    case "code":
      return <Code text={b.text} label={label} />;
    case "list": {
      const items = b.items.map((x, i) => (
        <li key={i}>
          <Words text={x} />
        </li>
      ));
      return b.numbered ? <ol>{items}</ol> : <ul>{items}</ul>;
    }
    case "table":
      return (
        <div className="dev-table" tabIndex={0} role="region" aria-label={label}>
          <table>
            <thead>
              <tr>
                {b.head.map((h, i) => (
                  <th key={i} scope="col">
                    <Words text={h} />
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {b.rows.map((r, i) => (
                <tr key={i}>
                  {r.map((c, j) => (
                    <td key={j}>
                      <Words text={c} />
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      );
  }
}

function SignatureCheck() {
  const [lang, setLang] = useState("Node");
  return (
    <>
      <div className="dev-langs" role="group" aria-label="In which language">
        {CHECKS.map(([name]) => (
          <button key={name} type="button" className="small" aria-pressed={name === lang} onClick={() => setLang(name)}>
            {name}
          </button>
        ))}
      </div>
      <Code text={CHECKS.find(([name]) => name === lang)?.[1] ?? ""} label={`The check in ${lang}`} max />
    </>
  );
}

export default function Developers() {
  const index = useMediaQuery(SPLIT_FROM);
  const parts = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState<string>();
  return (
    <>
      <p className="crumbs">
        <Link to="/app" aria-label="Back to Your app">
          Your app
        </Link>
      </p>
      <PageHeader title="Connect your system" description="For the person who looks after your company’s system." />
      <div className="dev-rule" role="note">
        <strong>
          Use <code>customer</code>, never <code>input</code>, to decide whose data to show.
        </strong>
        <p>
          We say in <code>customer</code> who is asking: it is the person signed in, and nobody can type it. What is in <code>input</code> is only what they typed, and may be someone else’s number.
        </p>
      </div>
      <div className={index ? "index-desk dev" : "dev"}>
        {index && <SectionIndex of={parts} />}
        <div ref={parts}>
          <section>
            <h2 id="start">Start here</h2>
            <ol>
              <li>
                <Link to="/storefront#on-your-website">Prove your website</Link>. Your system’s address must be on it, or under it, with <code>https</code>.
              </li>
              <li>
                Under <Link to="/app?tab=connection">Your app, Connection</Link>, make the key and give the address.
              </li>
              <li>
                Answer our <code>POST</code>: check the signature first, then answer with JSON. The <a href="#sample">sample</a> does both.
              </li>
              <li>
                Beside the key, under <strong>Try a request</strong>, press <strong>Send</strong>, and see what we sent, what you answered and the card people get. Then <strong>Check and publish</strong>.
              </li>
            </ol>
          </section>
          <section>
            <h2 id="sample">A sample to copy</h2>
            <p>
              Node 20 or newer. Put the files in one folder and start it with your key: <code>TASKIEM_APP_KEY=tak_… node server.mjs</code>. As it is, it passes our checks.
            </p>
            <ul className="dev-files">
              {SAMPLE.map((f) => (
                <li key={f.name}>
                  <div>
                    <span>
                      <strong>{f.name}</strong>
                      <span className="ba-row-sub">{f.line}</span>
                    </span>
                    <span className="row-do">
                      <button type="button" className="small" aria-expanded={open === f.name} onClick={() => setOpen(open === f.name ? undefined : f.name)}>
                        {open === f.name ? "Hide" : "See it"}
                        <span className="sr-only">: {f.name}</span>
                      </button>
                      <button type="button" className="small" onClick={() => saveFile(new Blob([f.text], { type: f.type }), f.name)}>
                        Download<span className="sr-only">: {f.name}</span>
                      </button>
                    </span>
                  </div>
                  {open === f.name && <Code text={f.text} label={f.name} max />}
                </li>
              ))}
            </ul>
          </section>
          {PARTS.map((p) => (
            <section key={p.id}>
              <h2 id={p.id}>{p.title}</h2>
              {p.blocks.map((b, i) =>
                p.id !== "the-signature" || b.kind !== "code" ? (
                  <Block key={i} b={b} label={`${p.title}, ${b.kind === "table" ? "table" : "example"} ${p.blocks.slice(0, i + 1).filter((x) => x.kind === b.kind).length}`} />
                ) : (
                  // The contract's two are here with four more.
                  b.lang === "js" && <SignatureCheck key={i} />
                ),
              )}
            </section>
          ))}
        </div>
      </div>
    </>
  );
}
