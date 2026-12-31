/** The plan's limits in words a business reads (engine/runtime/limits.go
 * LimitKeys): its name, and what it means. One the page does not know keeps
 * the server's own. */
export const LIMIT_WORDS: Record<string, [name: string, what: string]> = {
  ingest_rate: ["Incoming messages a second", "How many messages from other systems can start work at once. More are kept, and wait their turn."],
  ingest_burst: ["Incoming messages in one rush", "How many may come together before they wait their turn."],
  ingest_ceiling: ["Most incoming messages a second", "Above this, messages from other systems are turned away."],
  ingest_ceiling_burst: ["Most incoming messages in one rush", "How many may come together before some are turned away."],
  max_running_runs: ["Automatic jobs at work at once", "Jobs waiting for a person or a time are not counted. More wait their turn."],
  max_queued_runs: ["Automatic jobs waiting", "When this many wait, a new one is turned away."],
  runs_per_day: ["Automatic jobs a day", "More are turned away until the next day."],
  runs_per_month: ["Automatic jobs a month", "More are turned away until the next month."],
  max_workflows: ["Workflows", "How many you may keep."],
  max_steps_per_run: ["Steps in one automatic job", "A job that takes more stops as failed."],
  worker_concurrency: ["Steps at work at once", "More wait their turn."],
  max_payload_bytes: ["Largest incoming message, in bytes", "A larger one is turned away."],
  max_secrets: ["Secrets", "How many you may save."],
  max_connections: ["Connections", "How many outside services may be connected."],
  ai_monthly_tokens: ["Taskiem's AI help a month", "Counted in tokens, small pieces of words. When it is used up, you can still build by hand."],
  whatsapp_templates_monthly: ["WhatsApp messages Taskiem starts, a month", "The ones sent to somebody who has not written to you lately. Beyond this, each is charged, and only marketing ones are held back."],
  container_minutes_monthly: ["Minutes of your own programs a month", "For workflow steps that run a program of yours. 0 here means they are off."],
  container_concurrency: ["Your own programs at work at once", "0 means the usual number."],
  max_retention_days: ["Days a finished job's history is kept", "The longest any workflow may keep it."],
  max_data_tables: ["Tables", "How many you may make."],
  max_data_table_columns: ["Columns in one table", "How many one table may have."],
  storefront_items: ["Products and services in your shop", "More are left off the shop's page."],
  storefront_orders_monthly: ["Shop orders a month", "Beyond this, your order forms say orders are paused."],
  storefront_bookings_monthly: ["Bookings a month", "Beyond this, bookings are paused."],
  sms_monthly: ["SMS to customers a month", "Beyond this, only codes are sent."],
  embed_sites: ["Websites that show your shop or forms", "How many may show them inside their own pages."],
  form_followups: ["Reminders of orders left unfinished, a month", "Beyond this, none is sent."],
  link_messages_daily: ["Messages to linked businesses a day", "More are turned away until the next day."],
  max_saved_objects: ["Saved things", "Accounts, people, places, texts and files."],
  max_pages: ["Pages", "How many you may make. Drafts count."],
  voice_minutes_monthly: ["Minutes of voice a month", "Beyond this, recordings are kept for you to sort by hand."],
};

export function limitWords(key: string, help = ""): { name: string; what: string } {
  const w = LIMIT_WORDS[key];
  return w ? { name: w[0], what: w[1] } : { name: key.replaceAll("_", " "), what: help };
}
