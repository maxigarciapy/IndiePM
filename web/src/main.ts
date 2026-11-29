import "./style.css";

type Health = { status: string; database: string };
type Version = { version: string };

const list = document.getElementById("status")!;

function addRow(label: string, value: string, ok: boolean): void {
  const li = document.createElement("li");
  const name = document.createElement("span");
  const result = document.createElement("span");
  name.textContent = label;
  result.textContent = value;
  result.className = ok ? "ok" : "bad";
  li.append(name, result);
  list.append(li);
}

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url);
  if (!res.ok) throw new Error(`${url} returned ${res.status}`);
  return res.json() as Promise<T>;
}

async function main(): Promise<void> {
  try {
    const health = await getJSON<Health>("/api/health");
    addRow("Server", health.status, health.status === "ok");
    addRow("Database", health.database, health.database === "up");
    const v = await getJSON<Version>("/api/version");
    addRow("Version", v.version, true);
  } catch {
    addRow("Server", "unreachable", false);
  }
}

void main();
