const $ = id => document.getElementById(id);
const fmt = x => Math.round(x).toLocaleString("en-US");
const pages = ["watch", "budget", "homes"];
const sources = {
  br: {
    pilot: "https://dadosabertos.poa.br/dataset/itbi",
    help: "https://www.gov.br/cidades/pt-br/acesso-a-informacao/acoes-e-programas/habitacao/programa-minha-casa-minha-vida/mcmv-fgts",
    homes: "https://prefeitura.sp.gov.br/documents/d/licenciamento/relatorio_anual2025_plano_de_trabalho-2026-pdf"
  },
  us: {
    pilot: "https://www.nyc.gov/site/finance/property/property-annualized-sales-update.page",
    help: "https://www.nyc.gov/site/hpd/services-and-information/homefirst-down-payment-assistance-program.page",
    homes: "https://www.nyc.gov/assets/hpd/downloads/pdfs/about/2023-nychvs-selected-initial-findings.pdf"
  }
};
const dialog = document.querySelector("dialog");
let country = "br";
let metric = "year";
let recent = true;
let page;
const isBrazil = () => country === "br";
const money = x => new Intl.NumberFormat(isBrazil() ? "pt-BR" : "en-US", {
  style: "currency", currency: isBrazil() ? "BRL" : "USD", maximumFractionDigits: 0
}).format(x);

function intro(place, title, text) {
  $("eyebrow").textContent = `0${pages.indexOf(page) + 1} / 03   ·   ${place}`;
  $("headline").textContent = title;
  $("subtitle").textContent = text;
}

function modal(label, title, html) {
  $("modal").innerHTML = `<div class="badge">${label}</div><h2 id="modalHeading">${title}</h2>${html}`;
  dialog.showModal();
  dialog.scrollTop = 0;
}

function chart(records, start, quarters) {
  const top = metric === "year" ? 10 : 4;
  const ticks = [0, .5, 1].map(t => `<div class="tick" style="bottom:${100 * t}%"><span>${top * t}%</span></div>`);
  const bars = Array.from({ length: quarters }, (_, i) => {
    const q = i + 1;
    const pair = [start, start + 1].map(year => {
      const row = records[`${year} Q${q}`];
      const value = 100 * row[metric] / row.total;
      return `<div class="bar ${year > start ? "latest" : ""}" style="height:${value / top * 100}%"
        title="${year} Q${q} · ${value.toFixed(2)}%"><span>${value.toFixed(1)}</span></div>`;
    });
    return `<div class="pair">${pair.join("")}<b>Q${q}</b></div>`;
  });
  return `<div class="chart" aria-hidden="true">${ticks.join("")}${bars.join("")}</div>`;
}

function watch() {
  const br = isBrazil();
  const place = br ? "Porto Alegre" : "Brooklyn";
  const what = br ? "ITBI payments on apartments" : "sales of one-family homes";
  const days = metric === "year" ? 365 : 180;
  const records = pilot[country];
  const start = recent ? 2025 : 2024;
  const quarters = recent ? 3 : 4;
  const prev = period(records, start, metric, quarters);
  const now = period(records, start + 1, metric, quarters);
  const delta = now.rate - prev.rate;
  const message = recent
    ? (br ? "Most of the increase came from payments 181 to 365 days apart. The shorter window shows a much smaller rise." :
      "Repeat shares fell under both definitions. Check deed types and recording delays before drawing conclusions.")
    : (br ? (metric === "year" ? "Repeat payments rose in number. Total payments grew faster, so the share fell." :
      "About the same share in both years. A payment can reflect a correction or another type of transfer.") :
      "The direction reverses when you switch windows. Renovations and non-market transfers need checking.");
  intro(`${place} · ${start} to ${start + 1}`, "How often do homes change hands?",
    `Track repeat ${what}. A quick return to the records can warrant a closer look. It cannot establish motive.`);
  $("content").innerHTML = `<div class="grid">
    <section class="panel">
      <div class="row"><h2>Repeat activity</h2>
        <div class="switch" role="group" aria-label="Time since previous record">
          <button data-window="year" aria-pressed="${metric === "year"}">31–365 days</button>
          <button data-window="short" aria-pressed="${metric === "short"}">31–180 days</button>
        </div>
      </div>
      <p class="sub">Share of eligible ${br ? "payments" : "sales"} with a prior record for the same property</p>
      ${chart(records, start, quarters)}
      <div class="row"><div class="legend"><i class="swatch"></i>${start}<i class="swatch latest"></i>${start + 1}</div>
        <button id="method" class="source">Data &amp; method ↗</button>
      </div>
      <div class="row period">
        <select id="period" aria-label="Comparison period">
          <option value="recent" ${recent ? "selected" : ""}>Jan–Sep 2025 vs 2026</option>
          <option value="full" ${recent ? "" : "selected"}>Full years 2024 vs 2025</option>
        </select>
        <span class="note">${br ? "Porto Alegre Treasury · ITBI payments" : "NYC Finance · Sales by date"}</span>
      </div>
    </section>
    <aside aria-live="polite">
      <span class="label">${place} · ${recent ? "Jan–Sep 2026" : "2025"}</span>
      <div class="big">${now.rate.toFixed(2)}%</div>
      <h3>${Math.abs(delta) < .01 ? "Nearly unchanged" : (delta > 0 ? "Up " : "Down ") + Math.abs(delta).toFixed(2) + " percentage points"}</h3>
      <p>${message}</p>
      <div class="stats">${[prev, now].map((a, i) => `<div class="row"><b>${start + i}</b><b>${fmt(a.count)} of ${fmt(a.total)}</b><strong>${a.rate.toFixed(2)}%</strong></div>`).join("")}</div>
      <button class="source" id="why">Would this trigger an alert? ↗</button>
    </aside>
  </div>`;
  $("period").onchange = event => {
    recent = event.target.value === "recent";
    watch();
    $("period").focus({ preventScroll: true });
  };
  document.querySelectorAll("[data-window]").forEach(button => {
    button.onclick = () => {
      metric = button.dataset.window;
      watch();
      document.querySelector('[data-window="' + metric + '"]').focus({ preventScroll: true });
    };
  });
  $("method").onclick = () => modal("Observed records", place + " sample", `
    <p>${br ? "Single-line, paid ITBI guides for 100% apartment transfers. Group by registry zone and matrícula. The tax payment date may differ from the deed date. Bundled units and parking are excluded." :
      "Brooklyn class 01, one residential unit, zero commercial units and at least $10,000 recorded. Group by borough, block and lot. Some sales may still be between related parties."}</p>
    <p>Count each property once per day. The numerator counts eligible days with a previous eligible day 31 to ${days} days earlier. Divide by all eligible property-days. Pool counts across matching quarters. Q4 2026 is incomplete and excluded.</p>
    <table><thead><tr><th>Period</th><th>Repeats</th><th>Eligible</th><th>Share</th></tr></thead>
    <tbody>${Object.entries(records).map(([q, r]) => `<tr><td>${q}</td><td>${r[metric]}</td><td>${fmt(r.total)}</td><td>${(r[metric] / r.total * 100).toFixed(2)}%</td></tr>`).join("")}</tbody></table>
    <p>In the 365-day sample, ${br ? "36 of 622" : "27 of 78"} repeats in January–September 2026 had different address text for the same key. Formatting or a changed property could explain this. These samples differ in property type, coverage and timing. Do not rank them against each other.</p>
    <a href="${sources[country].pilot}" target="_blank" rel="noopener">Municipal downloads ↗</a>
    ${br ? "" : ' · <a href="https://www.nyc.gov/site/finance/property/property-rolling-sales-data.page" target="_blank" rel="noopener">Rolling 2026 file ↗</a>'}`);
  $("why").onclick = () => modal("Historical test", recent && br ? "Worth investigating" : "No alert issued", `
    <p>${recent && br ? "The longer-window share is above every January–September baseline since 2022. It peaked in Q1, then eased. In Q3, the shorter-window share actually fell year over year." : message}</p>
    <p>Before an alert, require fresh data, a sustained rise across both windows, worsening buyer affordability and a human check of revisions and renovations. This sample lacks that corroboration.</p>
    <p><strong>What to do now</strong> &nbsp; Test your monthly budget, or check the source for changes in the way transfers are recorded.</p>
    <a href="#budget" onclick="this.closest('dialog').close()">Try a budget →</a>`);
}

const scenarios = {
  br: { income: 8500, price: 380000, cash: 80000, rate: 10.85, extras: 550, share: 30 },
  us: { income: 11000, price: 600000, cash: 120000, rate: 7.21, extras: 900, share: 30 }
};
const inputs = structuredClone(scenarios);

function calculator() {
  const br = isBrazil();
  const values = inputs[country];
  const fields = [
    ["price", "Home price", 100000, 1500000, 5000],
    ["cash", "Down payment", 0, 400000, 1000],
    ["income", "Gross income / mo", 1000, 40000, 100],
    ["rate", "Annual interest", 0, 20, .01],
    ["extras", "Other costs / mo", 0, 3000, 50],
    ["share", "Budget share", 15, 50, 1]
  ];
  intro(br ? "Brazil · BRL" : "United States · USD", "What can I afford?",
    "Change the price, loan or savings to see the monthly gap. These example budgets stay in this tab.");
  $("content").innerHTML = `<div class="grid">
    <section class="panel">
      <div class="row"><h2>Try a household budget</h2><button id="reset">Reset</button></div>
      <div class="inputs">${fields.map(([key, name, min, max, step]) => `
        <label><span class="row">${name} <output id="v-${key}" for="${key}"></output></span>
        <input type="range" id="${key}" min="${min}" max="${max}" step="${step}" value="${values[key]}"></label>`).join("")}</div>
      <p class="note">Include taxes, insurance, maintenance and building fees in other costs. Keep closing costs and emergency savings separate.</p>
      <button class="source" id="assume">Loan assumptions &amp; rate source ↗</button>
    </section>
    <aside>
      <div class="badge">Example · 30 years</div>
      <div id="estimate" aria-live="polite"></div>
      <a class="source" href="${sources[country].help}" target="_blank" rel="noopener">${br ? "Explore Minha Casa, Minha Vida" : "Check NYC HomeFirst eligibility"} ↗</a>
    </aside>
  </div>`;
  function update() {
    $("cash").max = Math.min(400000, values.price);
    values.cash = Number($("cash").value);
    for (const [key] of fields) {
      const value = values[key];
      const label = key === "rate" || key === "share" ? value + "%" : money(value);
      $("v-" + key).textContent = label;
      $(key).setAttribute("aria-valuetext", label);
    }
    const result = budget(values);
    $("estimate").innerHTML = `<div class="big">${money(result.payment)}</div><p>Estimated monthly cost</p>
      <div class="stats">
        <div class="row">Monthly budget <strong>${money(result.limit)}</strong></div>
        <div class="row">Price within budget <strong>${result.limit < values.extras ? "None" : money(result.ceiling)}</strong></div>
      </div>
      <h3>${money(Math.abs(result.gap))} ${result.gap > 0 ? "over" : "within"} budget</h3>
      <p>${result.limit < values.extras ? "Other costs alone exceed this budget." : result.gap > 0 ?
        "Try a lower price or check local assistance before stretching your budget." :
        "Check closing costs and other debts before making an offer."}</p>`;
  }
  for (const [key] of fields) {
    $(key).oninput = event => { values[key] = Number(event.target.value); update(); };
  }
  $("reset").onclick = () => { inputs[country] = { ...scenarios[country] }; calculator(); };
  $("assume").onclick = () => modal("Scenario assumptions", "A monthly payment test", `
    <p>Assume 360 equal monthly payments, a nominal annual rate divided by 12, plus constant other costs. The price limit adds available down payment to the loan supported by your chosen monthly budget. No loan-to-value rules, price changes, mortgage approval or aid are assumed.</p>
    <p>${br ? "The starting rate borrows the number from BCB series 20774 for November 2026. This is a national new-loan average used illustratively. A Brazilian contract may use SAC, indexation, a different annual-to-monthly conversion or subsidies." :
      "The starting rate is the Freddie Mac 30-year fixed average on December 24, 2026. Mortgage insurance, property taxes, HOA charges and maintenance vary. Include those in other costs."}</p>
    <p>All other starting values are hypothetical. The 30% share is adjustable. Actual eligibility and costs depend on local rules and your lender.</p>
    <a href="${br ? "https://api.bcb.gov.br/dados/serie/bcdata.sgs.20774/dados?formato=json&dataInicial=01/11/2026&dataFinal=30/11/2026" : "https://www.freddiemac.com/pmms/docs/PMMS_history.csv"}" target="_blank" rel="noopener">Rate series ↗</a>`);
  update();
}

function homes() {
  const br = isBrazil();
  const groups = br ? [
    ["Full compliance", 520], ["Project submitted", 321], ["Deadline expired", 751],
    ["Still within deadline", 386], ["Suspended", 202], ["Notice cancelled", 691]
  ] : [
    ["Seasonal or occasional use", 58810], ["Awaiting or under renovation", 41270],
    ["Vacant for 12+ months", 13680], ["Other single reasons", 31340]
  ];
  const colors = ["#1b6651", "#86b399", "#ef8052", "#e9b24f", "#99afbd", "#697782"];
  intro(br ? "São Paulo · 2014 to 2025" : "New York City · 2023", "Could these homes be lived in?",
    br ? "Follow the city’s action on idle and underused property. A notification may cover land, a building or another type of property." :
      "Look at why vacant homes stayed off the market. A legal dispute and a renovation need different responses.");
  $("content").innerHTML = `<div class="grid">
    <section class="panel">
      <h2>${br ? "2,871 properties notified" : "145,100 units with one reason"}</h2>
      <p class="sub">${br ? "São Paulo’s PEUC process · cumulative status at the end of 2025" : "NYC Housing and Vacancy Survey · estimates rounded by the city"}</p>
      <div class="stack" aria-hidden="true">${groups.map(([, n], i) => `<div style="flex:${n};background:${colors[i]}"></div>`).join("")}</div>
      ${groups.map(([label, n], i) => `<div class="row category"><span><i class="dot" style="background:${colors[i]}"></i>${label}</span><b>${fmt(n)}</b></div>`).join("")}
      <p class="note">${br ? "PEUC requires owners of certain properties to subdivide, develop or use them. City report, p. 22." : "Another 82,380 units had multiple reasons and are excluded here. Other single reasons are the remainder, including legal disputes. Survey, p. 29."}</p>
    </section>
    <aside>
      <span class="label">${br ? "Deadline expired" : "12+ months as sole reason"}</span>
      <div class="big">${br ? "751" : "13,680"}</div>
      <h3>${br ? "Which cases need review?" : "Why are they still empty?"}</h3>
      <p>${br ? "The city checks these cases annually. Some may already face progressive property tax. Compliance alone cannot tell us how many families moved in." :
        "The survey cannot tell us which units could safely return to use, at what price, or who would live there."}</p>
      <p>${br ? "Ask for a follow-up count of habitable homes occupied after compliance." : "Request aggregate repairs, occupancy and rent outcomes before prioritizing rehabilitation."}</p>
      <a class="source" href="${sources[country].homes}" target="_blank" rel="noopener">Read the city report ↗</a>
    </aside>
  </div>`;
}

function ideal() {
  const br = isBrazil();
  const plan = {
    watch: ["Review a neighborhood alert", "100 rapid repeats in a fictional district",
      "Of 1,000 transfers this quarter, 100 repeat a property within a year. Last year, 30 of 1,000 were unexplained. Use permits and deeds to explain some of this year’s repeats.",
      "Repeats explained", 60, 100, n => `${100 - n} unresolved · ${((100 - n) / 10).toFixed(1)}% vs 3.0% last year`,
      "This example illustrates the message. The threshold still needs validation. Publication would require a documented review, uncertainty estimates and a correction path."],
    budget: ["Find a home within reach", "A verified down-payment offer",
      "Suppose a local counselor confirms a non-repayable grant. Keep your current rate and price, and apply it only to outstanding principal.",
      "Hypothetical grant", 20000, 80000, n => {
        const values = inputs[country];
        const before = budget(values);
        const after = budget({ ...values, cash: values.cash + n });
        return `${money(before.payment - after.payment)} saved each month · ${money(after.payment)} new cost`;
      },
      "Compare eligible listings with actual taxes, fees and closing costs. Confirm eligibility with a counselor and track successful purchases and payment stress after one year. The grant here is fictional."],
    homes: ["Follow homes back into use", "100 independently verified, repairable homes",
      "Suppose inspectors confirm safety and legal access, a public program funds repairs, and local partners verify occupancy. How many homes remain affordable and occupied after one year?",
      "One-year success rate", 55, 100, n => `${n} homes occupied within budget`,
      "Test against a comparable group awaiting assistance. Track costs per additional home and displaced households. This example uses a new cohort, separate from the city totals."]
  }[page];
  const [title, heading, setup, label, initial, max, result, action] = plan;
  modal("Ideal scenario · simulated", title, `
    <h3>${heading}</h3><p>${setup}</p>
    <label class="range"><span class="row">${label}<output for="whatif" id="value"></output></span>
    <input id="whatif" type="range" min="0" max="${max}" step="${max / 100}" value="${initial}"></label>
    <h3 id="outcome" aria-live="polite"></h3>
    ${page === "watch" ? `<label class="check"><input type="checkbox" id="confirm" checked>
        Assume the prior quarter and shorter window also show a rise, costs increased, and a reviewer checked the data.</label>
      <div id="preview" aria-live="polite"></div>` : ""}<hr>
    <p>${action}</p>
    <p><strong>Needed in ${br ? "Brazil" : "the US"}</strong> &nbsp; ${({
      watch: br ? "Authorized registry links and the true nature of each ITBI event." : "Validated deed exceptions and control across entities and counties.",
      budget: br ? "Verified FGTS terms, amortization schedule and local ITBI fees." : "Confirmed assistance terms, local assessments and insurance quotes.",
      homes: br ? "An authorized link between compliance, permits and verified move-ins." : "A local housing partner with rehabilitation and lease outcomes."
    })[page]}</p>`);
  function update() {
    const n = Number($("whatif").value);
    $("value").textContent = page === "budget" ? money(n) : n + (page === "homes" ? "%" : "");
    $("outcome").textContent = result(n);
    if (page === "watch") {
      $("preview").textContent = n < 70 && $("confirm").checked
        ? "Sample alert · In River District, unexplained repeat transfers and monthly costs rose together. The cause is unknown. Compare your budget and check local buyer assistance."
        : "No alert · The share did not rise or the evidence is incomplete.";
    }
  }
  $("whatif").oninput = update;
  if (page === "watch") $("confirm").onchange = update;
  update();
}

function notes() {
  modal("Research brief · 28 Dec 2026", "Three ways to help", `
    <h3>1. Investigate repeat transfers</h3>
    <p>In January–September 2026 the longer-window share rose in Porto Alegre and edged down in Brooklyn. A transfer record cannot identify a speculator. Check renovations and related parties before making an area claim.</p>
    <p><strong>Brazil</strong> · Start with <a href="${sources.br.pilot}">Porto Alegre ITBI</a> payments. Link São Paulo transfers only after checking the city files.</p>
    <p><strong>USA</strong> · Start with <a href="${sources.us.pilot}">NYC sales</a> and ACRIS deeds. The <a href="https://www.govinfo.gov/content/pkg/PLAW-119publ101/pdf/PLAW-119publ101.pdf">ROAD Act §1001</a> has exceptions that require more data than a buyer name.</p>
    <h3>2. Close the purchase gap</h3>
    <p>High carrying costs can put homes out of reach even when repeat activity falls. Help buyers distinguish down-payment constraints from monthly costs.</p>
    <p><strong>Brazil</strong> · Excessive urban rent burden accounted for 3.59 million of the <a href="https://fjp.mg.gov.br/deficit-habitacional-recua-34-no-brasil-e-soma-5-773-983-domicilios/">5.77 million housing deficit in 2024</a>. Combine local offers, BCB rates and verified MCMV rules.</p>
    <p><strong>USA</strong> · The <a href="https://www.census.gov/housing/hvs/files/qtr326/Q326press.pdf">Q3 2026 ownership rate</a> was 36.6% for households headed by someone under 35. Pair Freddie Mac rates with county taxes and local assistance.</p>
    <h3>3. Track return to use</h3>
    <p>Vacancy includes many circumstances. <a href="https://cdhowe.org/publication/ripple-effects-impact-empty-homes-tax-housing-market/">Vancouver’s tax study</a> found fewer vacancies without a detectable average rent reduction.</p>
    <p><strong>Brazil</strong> · Use <a href="${sources.br.homes}">São Paulo’s PEUC reports</a> to follow compliance. Seek verified occupancy outcomes.</p>
    <p><strong>USA</strong> · Pair <a href="${sources.us.homes}">NYC survey reasons</a> with area permit and completion data. Ask local partners to confirm occupancy.</p>
    <hr><p>More sources and limitations are in <a href="../docs/research.md">research.md</a> and <a href="../docs/data.md">data.md</a>. External sources require internet access.</p>`);
}

function render() {
  page = pages.includes(location.hash.slice(1)) ? location.hash.slice(1) : "watch";
  document.querySelectorAll("nav a").forEach(a => {
    if (a.hash === "#" + page) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  });
  document.querySelectorAll("[data-country]").forEach(button => {
    button.setAttribute("aria-pressed", button.dataset.country === country);
  });
  ({ watch, budget: calculator, homes })[page]();
}

$("country").onclick = event => {
  if (event.target.dataset.country) {
    country = event.target.dataset.country;
    render();
  }
};
$("ideal").onclick = ideal;
$("notes").onclick = notes;
window.addEventListener("hashchange", render);
render();
