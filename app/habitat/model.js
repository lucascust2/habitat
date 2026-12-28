// Source series are kept separate from generated local details and policy assumptions.
const metrics = [
  ["Price growth", "trending-up", "Change after inflation", ["#368aca","#5156af","#925ad2","#d752a2","#ff6d62","#ffc66b"], [-25,0,50,100,150]],
  ["Investor purchases", "key-round", "Share of purchases", ["#23516b","#345e9f","#5764c4","#977aff","#d998fa","#ffe2fd"], [10,20,30,40,50]],
  ["Owner occupancy", "house", "Residents who own", ["#313974","#305694","#2080a4","#11a798","#4ce1b4","#caffb1"], [20,35,50,65,80]],
  ["Land value", "land-plot", "Land share of value", ["#25446c","#366899","#448da8","#b1a461","#ef944e","#ffd281"], [10,20,30,40,50]],
  ["Vacancy", "building-2", "Homes unoccupied", ["#234562","#366397","#427e9e","#ae6598","#ed667d","#ffc879"], [2,4,6,8,10]],
  ["Building age", "construction", "Years since completion", ["#dfab72","#b28381","#8c68a8","#6d6cbd","#5192c0","#6bd6e5"], [5,10,20,30,40]]
];

const places = [
  ["São Paulo","BR","Pinheiros","Itaim Bibi","Jardins","Vila Olímpia","Vila Madalena","Butantã"],
  ["New York","US","Chelsea","West Village","Midtown","SoHo","Hell’s Kitchen","Hoboken"],
  ["Miami","US","Brickell","The Roads","Downtown","Coral Way","Overtown","Little Havana"],
  ["Los Angeles","US","Arts District","Fashion District","Little Tokyo","South Park","Chinatown","Boyle Heights"],
  ["Brasília","BR","Asa Sul","Sudoeste","Asa Norte","Cruzeiro","Noroeste","Lago Sul"],
  ["Salvador","BR","Barra","Ondina","Vitória","Rio Vermelho","Graça","Centro"]
];

function realChange(city, start, year) {
  const series = housingData.trends[places[city][0]];
  return 100 * (series[start] / series[year] - 1);
}
function priceAt(year) {
  return housingData.asking / housingData.trends["São Paulo"][year];
}
function randomSource(seed) {
  return () => (seed = seed * 16807 % 2147483647) / 2147483647;
}
const clamp = (x,a,b) => Math.max(a, Math.min(b,x));

function scenario({limit, tax, bid, premium}) {
  const families = Array.from({length:100},(_,i) =>
    ({resident:true, offer:i < 40 ? 1 + (39-i)/200 : 1 - (i-39)/60 * (1-bid/100)}));
  const investors = Array.from({length:limit},() =>
    ({resident:false,offer:(100+premium)/(100+tax)}));
  const bids = families.concat(investors).sort((a,b)=>b.offer-a.offer);
  const winners = bids.slice(0,100);
  const price = winners[99].offer * housingData.asking;
  const owners = winners.filter(b=>b.resident).length;
  return {price,owners,bids, duty:(100-owners)*price*tax/100};
}

// A fictional cost ledger. Amounts are expressed in end-date purchasing power.
function ledger(value, initial, improvements, fees) {
  const costs = value * fees / 100;
  const residual = value - initial - improvements - costs;
  return {costs, residual, initial, improvements, value};
}

// Replay the same bid assumptions on each year's reference.
// Each cohort is independent. The pass-through is a user assumption.
function replay(adoption, coverage, baseline, policy) {
  return Array.from({length:32},(_,i)=>{
    const year=1995+i;
    const observed=priceAt(year);
    const fraction=year<adoption?0:coverage/100;
    return {year,observed,modeled:observed*(1-fraction*(1-policy.price/baseline.price)),
      addedOwners:fraction*(policy.owners-baseline.owners)};
  });
}
