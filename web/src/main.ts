import { Editor } from "./editor.js";
import { showRuns } from "./runs.js";

const SAMPLE = `schema Order xml root "order" {
  field id: int @attr("id")
  field customer: string @path("customer/name")
  field items: list<Item> @path("items/item")
}

schema Item xml {
  field sku: string @path("sku")
  field qty: int @path("qty")
  field price: decimal @path("price")
}

schema Invoice json {
  field id: int
  field customer: string
  field total: decimal
}

map invoice(o: Order) -> Invoice {
  let total = sum(o.items, i => i.price * i.qty)
  emit { id: o.id, customer: upper(o.customer), total: round(total, 2) }
}

flow invoices {
  read xml "orders.xml" each "order" as Order
  apply invoice
  write json lines "invoices.ndjson"
}
`;

function byId<T extends HTMLElement>(id: string): T {
  const el = document.getElementById(id);
  if (!el) throw new Error(`missing #${id}`);
  return el as T;
}

const editor = new Editor(
  byId<HTMLTextAreaElement>("source"),
  byId("gutter"),
  byId<HTMLUListElement>("diagnostics"),
  byId("blocked"),
  byId("status"),
);
editor.setText(SAMPLE);

for (const btn of document.querySelectorAll<HTMLButtonElement>("nav button")) {
  btn.addEventListener("click", () => {
    const view = btn.dataset.view;
    document.querySelectorAll("nav button").forEach((b) => b.classList.toggle("active", b === btn));
    byId("editor-view").hidden = view !== "editor";
    byId("runs-view").hidden = view !== "runs";
    if (view === "runs") void showRuns(byId<HTMLTableElement>("runs"), byId("runs-message"));
  });
}
