const $ = id => document.getElementById(id);
const format = n => Math.round(n).toLocaleString("en-US");
const money = n => (n < 0 ? "−" : "") + "R$" + format(Math.abs(n));
const signed = (n, digits = 1) =>
  (n > 0 ? "+" : n < 0 ? "−" : "") + Math.abs(n).toFixed(digits) + "%";

function comparison(year) {
  const price = housingData.asking;
  const ratio = housingData.trends["São Paulo"][year];
  const base = price / ratio;
  return {price, base, gap: price - base, change: (ratio - 1) * 100};
}

// Snapshot values are endpoint / observation, already adjusted for inflation.
function series(city, year) {
  const trend = housingData.trends[city];
  return Object.keys(trend).filter(y => +y >= year).map(y => ({
    date: +y === 2026 ? 2025.75 : +y,
    change: (trend[year] / trend[y] - 1) * 100
  }));
}

function renderApartment() {
  const year = $("year").value;
  const {price, base, gap, change} = comparison(year);
  $("start").textContent = year;
  $("price").textContent = money(price);
  $("base").textContent = money(base);
  $("gap").textContent = (gap > 0 ? "+" : "") + money(gap);
  $("meaning").textContent = Math.abs(change).toFixed(1) + "% " +
    (gap > 0 ? "above" : "below") + " the inflation benchmark. The effect of investor bids is unknown.";
  $("detail").textContent = "If asking prices had tracked consumer inflation from December " +
    year + ", the same 60 m² would cost " + money(base) + " instead of " + money(price) + ".";
  const max = Math.max(price, base);
  $("marketBar").style.width = price / max * 100 + "%";
  $("baseBar").style.width = base / max * 100 + "%";
  $("year").style.setProperty("--position", (year - 1980) / 45 * 100 + "%");
}

function plot(id, cities, year) {
  const el = $(id);
  if (!el.clientWidth) return;
  const data = cities.map(city => series(city, year));
  const values = data.flat().map(d => d.change);
  const interval = [5,10,20,25,50,100,200].find(step =>
    (Math.max(...values) - Math.min(...values)) / step <= (id === "local" ? 2.5 : 4));
  const bottom = Math.floor(Math.min(...values)/interval) * interval;
  const top = Math.ceil(Math.max(...values)/interval) * interval;
  const w = el.clientWidth, h = id === "local" ? 142 : 272;
  const x = date => 48 + (date - year)/(2025.75 - year) * (w - 72);
  const y = p => 12 + (top - p)/(top - bottom) * (h - 45);
  const ticks = [];
  for (let i = bottom; i <= top; i += interval) {
    ticks.push(`<path d="M48 ${y(i)}H${w-24}" stroke="currentColor" opacity="${i ? .14 : .55}" />
      <text x="40" y="${y(i)+4}" text-anchor="end">${i}%</text>`);
  }
  const step = w < 430 ? 3 : 5;
  for (let i = 0; i <= step; i++) {
    const date = i === step ? 2025.75 : Math.round(year + i*(2025.75-year)/step);
    ticks.push(`<text text-anchor="middle" x="${x(date)}" y="${h-8}">${Math.round(date)}</text>`);
  }
  const labels = [];
  const paths = data.map((line,i) => {
    const color = i ? "var(--blue)" : "var(--accent)";
    const points = line.map(p => x(p.date) + "," + y(p.change)).join(" ");
    const final = line.at(-1);
    labels.push(cities[i] + " " + signed(final.change));
    return `<polyline points="${points}" fill="none" stroke="${color}" stroke-width="3"
      stroke-linejoin="round" ${i ? 'stroke-dasharray="7 4"' : ""}/>
      <circle cx="${x(final.date)}" cy="${y(final.change)}" r="4" fill="${color}"/>`;
  });
  el.innerHTML = `<svg role="img" aria-label="Real change since December ${year} through September 2026. ${labels.join(", ")}"
    viewBox="0 0 ${w} ${h}">${ticks.join("")}${paths.join("")}</svg>`;
}

function choose(id, index, callback) {
  const buttons = [...$(id).querySelectorAll("button")];
  function select(i) {
    buttons.forEach((button,j) => button.setAttribute("aria-pressed", i === j));
    callback(i, buttons[i].textContent);
  }
  buttons.forEach((button,i) => button.onclick = () => select(i));
  select(index);
}

function renderHistory(year) {
  for (const [id, city] of [["sao","São Paulo"],["ny","New York"]]) {
    $(id).textContent = city + " " + signed(series(city, year).at(-1).change);
  }
  plot("history", ["São Paulo", "New York"], year);
}

// Orthographic projection of the city centers. Leader endpoints keep close labels apart.
const locations = [
  ["Los Angeles",173,182,158,155,"left","Los Angeles, Long Beach and Glendale"],
  ["New York",334,164,368,140,"right","New York, Jersey City and White Plains"],
  ["Miami",311,230,354,240,"right","Miami, Miami Beach and Kendall"],
  ["Brasília",452,417,379,405,"left"],
  ["Salvador",490,400,506,361,"right"],
  ["São Paulo",451,448,440,494,"left"]
];

function markers() {
  $("markers").innerHTML = '<svg viewBox="0 0 640 600" aria-hidden="true">' +
    locations.map(([,x,y,u,v]) => `<path d="M${x} ${y}L${u} ${v}" stroke="currentColor" opacity=".7"/>`).join("") + "</svg>";
  locations.forEach(([city,x,y,u,v,side]) => {
    $("market").add(new Option(city, city));
    const pin = document.createElement("button");
    pin.style.left = x/6.4 + "%";
    pin.style.top = y/6 + "%";
    pin.className = side;
    pin.innerHTML = `<span style="--x:${(u-x)/6.4}cqw;--y:${(v-y)/6.4}cqw">${city}</span>`;
    pin.onclick = () => {
      $("market").value = city;
      renderAtlas();
    };
    $("markers").append(pin);
  });
  $("market").value = "Miami";
  $("market").onchange = $("since").onchange = renderAtlas;
}

function renderAtlas() {
  const city = $("market").value, year = +$("since").value;
  const area = locations.find(row => row[0] === city)[6];
  $("growth").textContent = signed(series(city, year).at(-1).change);
  $("scope").textContent = area ? "FHFA · " + area + " metro division. Includes refinancing appraisals." :
    "FipeZAP · " + city + " city. Advertised apartment prices can differ from final sale prices.";
  $("markers").querySelectorAll("button").forEach(pin =>
    pin.setAttribute("aria-pressed", pin.textContent === city));
  plot("local", [city], year);
}

function renderAuction(limit, bid) {
  const [,,owners, change] = housingData.bids.find(([max,last]) => max === limit && bid === last);
  $("owners").textContent = owners + " / 100";
  $("discount").textContent = signed(change,0);
  $("live").textContent = owners + " owner-occupied";
  $("rent").textContent = (100-owners) + " rented";
  $("outcome").textContent = limit === 60 ?
    "Original auction. All homes sell at the lowest winning bid. Try a limit of 20." :
    (owners-40) + " more families own. The lowest winning bid falls " + Math.abs(change) +
      "% from the original auction. These offers are fictional.";
  $("block").querySelectorAll(".flat").forEach((flat,i) =>
    flat.classList.toggle("owned", (i * 37) % 100 < owners));
}

function bars(id, rows) {
  const max = Math.max(...rows.map(row => row[1]));
  $(id).innerHTML = rows.map(([label,value,display]) => `
    <div class="row"><span>${label}</span><i style="width:${value/max * 100}%"></i>
    <b>${display}</b></div>`).join("");
}

function setup() {
  let anchor = 1995, limit = 60, bid = 85;
  $("tower").innerHTML = tower();
  $("block").innerHTML = block();
  $("year").oninput = renderApartment;
  renderApartment();
  document.querySelector(".spot").onclick = () => document.querySelector("dialog").showModal();
  markers();
  choose("limit",0,(_,text) => { limit = +text; renderAuction(limit, bid); });
  choose("bid",1,(_,text) => { bid = parseInt(text,10); renderAuction(limit, bid); });
  choose("anchor",1,(_,text) => { anchor = +text; renderHistory(anchor); });
  choose("duty",1,i => {
    const rate = [0,20,30][i];
    $("tax").textContent = rate + "%";
    $("cost").textContent = "S$" + format(500000 * rate/100) + " extra on a S$500,000 home";
  });
  bars("land", housingData.lots.map(([year,value,n]) =>
    [year + " <small>" + format(n) + " lots</small>",value,money(value)]));
  bars("effects", housingData.bids.filter(row => row[0] === 20).map(([,offer,,change]) =>
    [offer + "% bid", -change, -change + "% drop"]));

  function showView() {
    const view = location.hash.slice(1) || "apartment";
    if (!["apartment","atlas","building"].includes(view)) return;
    document.body.dataset.view = view;
    document.querySelectorAll(".spread").forEach(section => section.hidden = section.id !== view);
    document.querySelectorAll("#views a").forEach(link => {
      if (link.hash === "#" + view) link.setAttribute("aria-current","page");
      else link.removeAttribute("aria-current");
    });
    if (view === "atlas") renderAtlas();
    window.scrollTo(0,0);
  }
  document.querySelectorAll('a[href="#apartment"],a[href="#atlas"],a[href="#building"]').forEach(link => {
    link.addEventListener("click", event => {
      if (location.hash === link.hash) {
        event.preventDefault();
        showView();
      }
    });
  });
  window.addEventListener("hashchange",showView);
  showView();
  const observer = new ResizeObserver(() => {
    renderHistory(anchor);
    if (!$("atlas").hidden) renderAtlas();
  });
  observer.observe($("history"));
  observer.observe($("local"));
}

if (typeof document !== "undefined") setup();
