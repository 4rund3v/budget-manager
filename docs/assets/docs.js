// Adds the shared navigation, wraps tables so they scroll on phones, and draws diagrams.
const pages = [
  ["index.html", "Walkthrough"], ["product.html", "Product and money rules"], ["architecture.html", "Architecture"],
  ["backend.html", "Backend"], ["database.html", "Database"], ["observability.html", "Logs and metrics"],
  ["frontend.html", "Frontend"], ["deployment.html", "Deployment"], ["decisions.html", "Decisions"],
  ["enterprise.html", "Enterprise comparison"],
];
const current = location.pathname.split("/").pop() || "index.html";
const link = ([file, title]) => {
  const a = document.createElement("a");
  a.href = file; a.textContent = title;
  if (file === current) a.setAttribute("aria-current", "page");
  return a;
};
const nav = document.createElement("nav");
nav.append(...pages.map(link));
document.body.prepend(nav);
const following = pages[pages.findIndex(([file]) => file === current) + 1];
if (following) {
  const p = document.createElement("p");
  p.className = "next";
  p.append("Next: ", link(following));
  document.querySelector("main").append(p);
}
for (const table of document.querySelectorAll("table")) {
  const div = document.createElement("div");
  div.className = "scroll";
  table.replaceWith(div); div.append(table);
}
mermaid.initialize({ startOnLoad: true, theme: matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "neutral" });
