// The run monitor. The server side is task CD-1402; until then the API
// answers 501 and the view says so.

import { ApiError, listRuns, type RunSummary } from "./api.js";

export async function showRuns(table: HTMLTableElement, message: HTMLElement): Promise<void> {
  try {
    const runs = await listRuns();
    message.hidden = runs.length > 0;
    message.textContent = "No runs yet.";
    table.hidden = runs.length === 0;
    table.tBodies[0].replaceChildren(...runs.map(row));
  } catch (err) {
    table.hidden = true;
    message.hidden = false;
    message.textContent =
      err instanceof ApiError && err.status === 501
        ? `The run monitor is not built yet (${err.task ?? "planned"}).`
        : "Could not load runs: " + (err as Error).message;
  }
}

function row(r: RunSummary): HTMLTableRowElement {
  const tr = document.createElement("tr");
  const cells = [
    r.flow,
    new Date(r.startedAt).toLocaleString(),
    r.messages.toLocaleString(),
    `${Math.round(r.ratePerSec).toLocaleString()}/s`,
    `${(r.peakRssBytes / (1 << 20)).toFixed(1)} MiB`,
    r.state,
  ];
  for (const c of cells) {
    const td = document.createElement("td");
    td.textContent = c;
    tr.append(td);
  }
  return tr;
}
