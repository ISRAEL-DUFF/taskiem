import { useMemo, useRef, useState, type ReactNode } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { ApiError, get, post, type ConnectorInfo } from "../api";
import { useAdvanced, useAuth } from "../auth";
import { Help } from "../onboarding";
import { SectionIndex } from "../frame";
import { useMediaQuery } from "../kit";
import { SPLIT_FROM } from "../lib/frame";
import {
  byCategory,
  initialValues,
  inputKind,
  installedWords,
  lineLabel,
  recipeWords,
  toParams,
  WEEKDAYS,
  type RecipeInstalled,
  type Template,
  type TemplateParam,
} from "../lib/templates";
import { Badge, ErrorBox, Field, PageHeader, useAction, useLoad } from "../ui";
import { Icon } from "../icons";
import { RolePicker, StartRolesPicker } from "../forms/RolePicker";
import { ConnectionPicker, RailPicker } from "../forms/ConnectionPicker";
import { SheetChooser } from "../forms/SheetChooser";
import { ChoicePicker, ColumnPicker, LanguagePicker, SlackChannelPicker, TabPicker, TablePicker, WhatsAppTemplatePicker } from "../forms/Pickers";
import { VoiceTextarea } from "../voiceType";

// The SME template library (docs/templates.md): browse ready workflows,
// read their steps in plain words, and create a draft from one by filling
// in its parameters. Nothing is published from here.

export function Templates() {
  const { can } = useAuth();
  const advanced = useAdvanced();
  const [params, setParams] = useSearchParams();
  const [q, setQ] = useState(params.get("q") ?? "");
  const query = params.get("q") ?? "";
  // Recipes: the templates that make a tool used from the chat (made tools §13).
  const tools = params.get("tool") === "true";
  // The services' own names; without them a template says its id in words.
  const services = useLoad(() => get<{ connectors: ConnectorInfo[] }>("/v1/connectors"), []);
  const names = useMemo(() => new Map((services.data?.connectors ?? []).map((c) => [c.id, c.name])), [services.data]);
  const { data, error } = useLoad(() => {
    const qs = new URLSearchParams();
    if (query) qs.set("q", query);
    if (tools) qs.set("tool", "true");
    const s = qs.toString();
    return get<{ templates: Template[] }>(`/v1/templates${s ? `?${s}` : ""}`);
  }, [query, tools]);
  const selected = params.get("id");
  const keep = (extra: Record<string, string>) => ({ ...(query ? { q: query } : {}), ...(tools ? { tool: "true" } : {}), ...extra });
  const groups = useMemo(() => byCategory(data?.templates ?? []), [data]);
  const current = data?.templates.find((t) => t.id === selected);
  // Wide enough, the kinds of template are listed at the left.
  const index = useMediaQuery(SPLIT_FROM) && groups.length > 1;
  const kinds = useRef<HTMLDivElement>(null);
  return (
    <>
      <PageHeader title="Templates" description="Ready workflows for small businesses. Pick one, fill in the details, and it becomes a draft you can review and publish." />
      <form
        className="describe-bar"
        role="search"
        onSubmit={(e) => {
          e.preventDefault();
          setParams(q.trim() ? { q: q.trim() } : {});
        }}
      >
        <Icon name="search" />
        <input aria-label="Search templates" placeholder="What should it do? e.g. every Friday text my customers who owe me" value={q} onChange={(e) => setQ(e.target.value)} />
        <button type="submit" className="primary">
          Search
        </button>
        {query && (
          <button
            type="button"
            onClick={() => {
              setQ("");
              setParams({});
            }}
          >
            Show all
          </button>
        )}
      </form>
      <div className="segmented template-kinds" role="group" aria-label="Which templates">
        <button type="button" aria-pressed={!tools} onClick={() => setParams(query ? { q: query } : {})}>
          All
        </button>
        <button type="button" aria-pressed={tools} onClick={() => setParams({ ...(query ? { q: query } : {}), tool: "true" })} data-testid="recipes">
          Tools for the chat
        </button>
      </div>
      <Help topic="templates" />
      <ErrorBox error={error} />
      {data && data.templates.length === 0 && <div className="empty card">No template matches. Try other words, or build it with AI from the Workflows page.</div>}
      {current ? (
        <TemplateDetail
          key={current.id}
          template={current}
          canCreate={can("workflow.edit")}
          onBack={() => setParams(keep({}))}
        />
      ) : (
        <div className={index ? "index-desk" : undefined}>
          {index && <SectionIndex of={kinds} />}
          <div ref={kinds}>
            {groups.map(([category, list]) => (
          <section key={category}>
            <h2 className="capitalize" id={`kind-${category.toLowerCase().replace(/[^a-z0-9]+/g, "-")}`}>
              {category}
            </h2>
            <div className="template-grid">
              {list.map((t) => (
                <button key={t.id} className="card template-card" onClick={() => setParams(keep({ id: t.id }))}>
                  <span className="list-icon" aria-hidden="true">
                    <Icon name={categoryIcon(category)} />
                  </span>
                  <strong>{t.title}</strong>
                  <span>{t.summary}</span>
                  {t.tool && <span className="chip tool-chip">Use it from the chat: /{t.tool.command}</span>}
                  <span className="hint">
                    {usesWords(t.connectors, advanced, names)}
                    {!t.available && " · needs a connector not available here"}
                    {t.needs_developer && " · needs a developer"}
                  </span>
                </button>
              ))}
            </div>
          </section>
            ))}
          </div>
        </div>
      )}
    </>
  );
}

function TemplateDetail({ template: t, canCreate, onBack }: { template: Template; canCreate: boolean; onBack: () => void }) {
  const nav = useNavigate();
  const [values, setValues] = useState(() => initialValues(t.params));
  const [name, setName] = useState("");
  // A recipe installed: its draft, and the command it was given.
  const [installed, setInstalled] = useState<{ id: string; tool: RecipeInstalled }>();
  const tables = t.tables ?? [];
  const act = useAction();
  const fieldErrors = useMemo(() => {
    const e = act.error;
    const out: Record<string, string> = {};
    if (e instanceof ApiError && Array.isArray(e.body.params)) {
      for (const p of e.body.params as { param: string; message: string }[]) out[p.param] = p.message;
    }
    return out;
  }, [act.error]);
  const create = () =>
    act.run(async () => {
      const r = await post<{ id: string; tool?: RecipeInstalled; tables?: { name: string; status: string; error?: string }[] }>(`/v1/templates/${t.id}/instantiate`, {
        params: toParams(t.params, values),
        name: name.trim() || undefined,
      });
      const notMade = (r.tables ?? []).filter((x) => x.status === "failed" || x.status === "skipped");
      if (notMade.length > 0) {
        throw new Error(
          `The draft was created (find it under Workflows), but ${notMade.map((x) => `the table ${x.name} could not be made: ${x.error ?? "unknown reason"}`).join("; ")}.`,
        );
      }
      // A recipe says the command it was given before moving on: the one
      // asked for may have been taken.
      if (r.tool) {
        setInstalled({ id: r.id, tool: r.tool });
        return;
      }
      nav(`/workflows/${r.id}`);
    }, false);
  return (
    <div className="card">
      <div className="toolbar template-head">
        <h2 className="grow" style={{ margin: 0 }}>
          {t.title}
        </h2>
        {canCreate && t.available && <Link to={`/start/guide?template=${t.id}`}>Set it up step by step</Link>}
        <button onClick={onBack}>All templates</button>
      </div>
      <p>{t.description}</p>
      <p className="tag-line">
        {t.tags.map((tag) => (
          <Badge key={tag} value={tag} />
        ))}
      </p>
      {t.tool && (
        <div className="notice recipe-tool" data-testid="recipe-tool">
          <strong>
            Use it from the chat: /{t.tool.command} · {t.tool.name}
          </strong>
          <ul>
            {recipeWords(t.tool).map((w) => (
              <li key={w}>{w}</li>
            ))}
          </ul>
        </div>
      )}
      {installed && (
        <div className="notice ok" role="status" data-testid="recipe-installed">
          <strong>Saved as a draft.</strong> {installedWords(installed.tool)} Publish it and it is in everyone's tools.{" "}
          <Link to={`/workflows/${installed.id}`}>Open the draft</Link>
        </div>
      )}
      <div className="template-cols">
        <div>
      <h3>Steps</h3>
      <ol className="plain-steps" aria-label="Steps">
        {t.steps.map((l, i) => (
          <li key={i} style={{ marginLeft: `${l.depth * 1.5}em` }}>
            {lineLabel(l)}
          </li>
        ))}
      </ol>
      {t.variables.length > 0 && (
        <div className="notice">
          Before it runs, set these variables in <a href="/settings">Secrets &amp; settings</a>:
          <ul>
            {t.variables.map((v) => (
              <li key={v.name}>
                <code>{v.name}</code>: {v.why}
              </li>
            ))}
          </ul>
        </div>
      )}
      {tables.length > 0 && (
        <div className="notice">
          It keeps its records in {tables.length === 1 ? "a data table" : "data tables"} Taskiem makes for you if you do not have {tables.length === 1 ? "it" : "them"} yet:
          <ul>
            {tables.map((tb) => (
              <li key={tb.name}>
                <strong>{tb.title || tb.name}</strong> ({tb.columns.map((c) => c.title || c.name).join(", ")})
              </li>
            ))}
          </ul>
        </div>
      )}
      {!t.available && <div className="notice">This template uses a connector that is not available in this organisation yet.</div>}
      {t.needs_developer && (
        <div className="notice">
          <strong>Needs a developer.</strong> It starts when another system (your website or shop) calls a web address Taskiem gives you, so someone technical
          has to set that up. Templates that start on a schedule or from a form need nobody.
        </div>
      )}
        </div>
        <div>
      {canCreate ? (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void create();
          }}
        >
          <h3>Details</h3>
          {t.params.map((p) => (
            <ParamField
              key={p.name}
              param={p}
              params={t.params}
              values={values}
              value={values[p.name] ?? ""}
              error={fieldErrors[p.name]}
              onChange={(v) => setValues((old) => ({ ...old, [p.name]: v }))}
              onOther={(name, v) => setValues((old) => ({ ...old, [name]: v }))}
            />
          ))}
          <Field label="Workflow name" hint="Leave empty and it gets the name the template gives it, which can differ from the title above. You can change it later.">
            <input value={name} maxLength={200} onChange={(e) => setName(e.target.value)} />
          </Field>
          <ErrorBox error={Object.keys(fieldErrors).length > 0 ? null : act.error} />
          <div className="toolbar">
            <button type="submit" className="primary" disabled={act.busy}>
              Create draft
            </button>
          </div>
          <p className="hint">The draft is checked like any workflow and does nothing until it is published.</p>
        </form>
      ) : (
        <p className="hint">You may look at templates, but not use one. An owner can let you: under Team, they give you the role Builder or Admin.</p>
      )}
        </div>
      </div>
    </div>
  );
}

export function ParamField({
  param: p,
  value,
  error,
  onChange,
  params = [],
  values = {},
  onOther,
}: {
  param: TemplateParam;
  value: string;
  error?: string;
  onChange: (v: string) => void;
  /** The template's other parameters and their values, for pickers that depend on one. */
  params?: TemplateParam[];
  values?: Record<string, string>;
  onOther?: (name: string, v: string) => void;
}) {
  const kind = inputKind(p);
  const label = p.required ? p.title : `${p.title} (optional)`;
  const hint = (
    <>
      {p.description}
      {p.example !== undefined && kind !== "checkbox" && p.type !== "roles" && String(p.example) !== "" && <> For example: {String(p.example)}</>}
      {error && (
        <span className="error-text" role="alert" style={{ display: "block" }}>
          {error === "is required" ? "Please fill this in." : /^(is|must) /.test(error) ? `This ${error}.` : `${error}.`}
        </span>
      )}
    </>
  );
  let input;
  // A connection is picked from the business's own, with Connect in place.
  if (p.type === "connection" && p.capability?.length) {
    return (
      <Field label={label} hint={hint}>
        <RailPicker label={label} capabilities={p.capability} value={value} onChange={onChange} />
      </Field>
    );
  }
  if (p.type === "connection") {
    return (
      <Field label={label} hint={hint}>
        <ConnectionPicker label={label} connector={p.connector ?? ""} value={value} onChange={onChange} />
      </Field>
    );
  }
  const from = p.from ? (values[p.from] ?? "") : "";
  const picked = (input: ReactNode) => (
    <Field label={label} hint={hint}>
      {input}
    </Field>
  );
  switch (p.picker) {
    case "sheet_tab":
      return picked(<TabPicker label={label} sheet={from} value={value} onChange={onChange} />);
    case "table":
      return picked(<TablePicker label={label} value={value} onChange={onChange} />);
    case "column":
      return picked(<ColumnPicker label={label} table={from} value={value} onChange={onChange} />);
    case "whatsapp_template": {
      // Choosing the template fills in its language too.
      const lang = params.find((x) => x.picker === "whatsapp_language" && x.from === p.name);
      return picked(
        <WhatsAppTemplatePicker
          label={label}
          value={value}
          language={lang ? values[lang.name] : undefined}
          onChange={(name, language) => {
            onChange(name);
            if (lang && language) onOther?.(lang.name, language);
          }}
        />,
      );
    }
    case "whatsapp_language":
      return picked(<LanguagePicker label={label} value={value} onChange={onChange} />);
    case "slack_channel":
      return picked(<SlackChannelPicker label={label} connection={from} value={value} onChange={onChange} />);
    case "choice":
      return picked(<ChoicePicker label={label} choices={p.choices ?? ""} connection={from} value={value} onChange={onChange} />);
  }
  // A spreadsheet is chosen by its link, never an id.
  if (p.picker === "sheet" || p.name === "spreadsheet_id" || p.name.endsWith("_spreadsheet_id")) {
    return (
      <Field label={label} hint={hint}>
        <SheetChooser value={value} onChange={onChange} />
      </Field>
    );
  }
  // Whom a message goes to: any role of the business.
  if (p.picker === "any_role") {
    return (
      <Field label={label} hint={hint}>
        <RolePicker label={label} value={value} onChange={onChange} every />
      </Field>
    );
  }
  // Who may use a recipe's tool: ticked; owners always may.
  if (p.type === "roles") {
    const ticked = value.split(",").map((r) => r.trim()).filter((r) => r !== "" && r !== "owner");
    return (
      <div className="field">
        <StartRolesPicker title={label} none="Only owners." value={ticked} onChange={(roles) => onChange(["owner", ...roles].join(", "))} />
        <span className="hint">{hint}</span>
      </div>
    );
  }
  // A role a template's approval names is picked, never typed.
  if (/(^|_)role$/.test(p.name) && p.type === "string") {
    return (
      <Field label={label} hint={hint}>
        <RolePicker label={label} value={value} onChange={onChange} />
      </Field>
    );
  }
  switch (kind) {
    case "textarea":
      input = <VoiceTextarea rows={3} value={value} maxLength={p.max_length ?? 900} onChange={(e) => onChange(e.target.value)} aria-invalid={!!error} />;
      break;
    case "number":
      input = <input type="number" step="any" min={p.minimum} max={p.maximum} value={value} onChange={(e) => onChange(e.target.value)} aria-invalid={!!error} />;
      break;
    case "time":
      input = <input type="time" value={value} onChange={(e) => onChange(e.target.value)} aria-invalid={!!error} />;
      break;
    case "checkbox":
      input = <input type="checkbox" checked={value === "true"} onChange={(e) => onChange(e.target.checked ? "true" : "false")} />;
      break;
    case "select": {
      const options = p.enum && p.enum.length > 0 ? p.enum : WEEKDAYS;
      input = (
        <select value={value} onChange={(e) => onChange(e.target.value)} aria-invalid={!!error}>
          <option value="">Choose…</option>
          {options.map((o) => (
            <option key={o} value={o}>
              {o}
            </option>
          ))}
        </select>
      );
      break;
    }
    default:
      input = <input value={value} maxLength={p.max_length ?? 200} onChange={(e) => onChange(e.target.value)} aria-invalid={!!error} />;
  }
  return (
    <Field label={label} hint={hint}>
      {input}
    </Field>
  );
}

/** A template group's icon on its cards. */
function categoryIcon(category: string): string {
  const c = category.toLowerCase();
  if (c.includes("alert")) return "alerts";
  if (c.includes("approv")) return "approvals";
  if (c.includes("pay") || c.includes("money") || c.includes("invoice")) return "money";
  if (c.includes("order") || c.includes("shop") || c.includes("sale")) return "orders";
  if (c.includes("school")) return "schools";
  if (c.includes("form")) return "forms";
  if (c.includes("report")) return "reports";
  return "templates";
}

/** What a template uses, by the services' own names ("Gmail · Moniepoint terminals"); what a step needs of a kind of account is shown under Advanced only. */
export function usesWords(connectors: string[], advanced: boolean, names: Map<string, string> = new Map()): string {
  return connectors
    .filter((c) => advanced || !c.startsWith("capability:"))
    .map((c) => c.split("@")[0] ?? c)
    .map((c) => (advanced ? c : c === "xenibase" ? "Your tables" : names.get(c) ?? c.replaceAll("_", " ").replace(/^./, (x) => x.toUpperCase())))
    .join(" · ");
}
