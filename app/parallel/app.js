const $=id=>document.getElementById(id);
const icon=name=>`<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${icons[name]}</svg>`;
const set=(id,text)=>$(id).innerHTML=text;
const fmt=n=>Math.round(n).toLocaleString("en-US");
const money=n=>(n<0?"−":"")+(state.city?"$":"R$")+fmt(Math.abs(n));
const signed=n=>(n>0?"+":n<0?"−":"")+Math.abs(n).toFixed(1)+"%";
const pair=(a,b)=>`<div class="pair"><span>${a}</span><b>${b}</b></div>`;
const policies=[
  ["Resident priority","users",20,0,"Reserve 80 of 100 homes for people who will live in them. Investors can buy up to 20."],
  ["Second-home duty","landmark",60,20,"Add a 20% duty to every investor purchase. Inspired by Singapore’s second-home rate for citizens."],
  ["Residents only","house",0,0,"Only buyers who plan to live in the home may bid. All 100 homes are already built."],
  ["Inflation only","trending-up",null,0,"Keep the original price in constant purchasing power. This comparison cannot isolate speculation."],
];
const cities=[pinheiros,brooklyn];
const scenes=cities.map((data,i)=>district(data,i===1));
const state={city:0,year:2026,policy:3,compare:false,bid:85,anchor:1995};
const years=[1995,2000,2005,2008,2012,2015,2019,2022,2024,2026];
const frames=new Map();
let camera=cameraFor(scenes[0]), selected, motion, frame, drag, playback=false;
const inflation=()=>state.policy===3;
const scene=()=>scenes[state.city];
const stamp=y=>(y===2026?"Sep ":"Dec ")+y;
function reference(city,year){
  if(city===0)return priceAt(year);
  const data=housingData.trends["New York"];
  return brooklyn.median*data[2025]/data[year];
}
function compute(s){
  const [title,,limit,tax]=policies[s.policy];
  const baseline=scenario({bid:s.bid,premium:10,limit:60,tax:0});
  const policy=limit===null?null:scenario({bid:s.bid,premium:10,limit,tax});
  const price=reference(s.city,s.year);
  const alt=policy?price*policy.price/baseline.price:reference(s.city,s.anchor);
  return {title,price,alt,delta:alt-price,rate:(alt/price-1)*100,owners:policy?.owners,original:baseline.owners};
}

const bands=[
  {label:"<10%",max:10,rgb:[60,199,151]},
  {label:"10–30%",max:30,rgb:[255,211,89]},
  {label:"30–60%",max:60,rgb:[255,146,61]},
  {label:"60–100%",max:100,rgb:[250,73,87]},
  {label:"100%+",max:Infinity,rgb:[172,85,228]}
];
const gapBand=rate=>bands.findIndex(b=>rate<b.max);
const color=i=>"rgb("+bands[i].rgb.join(",")+")";
const compact=n=>(state.city?"$":"R$")+(n>=999500?(n/1e6).toFixed(2)+"M":Math.round(n/1000)+"K");

// Local price levels and variations are fictional. The same example follows the
// same path across all modes. Neither height nor construction year affects price.
function examplePrice(b,city,year){
  const local=Math.sin(b.x/86)*.55+Math.cos(b.y/74)*.45;
  const variation=(b.id*137%211)/210-.5;
  const scale=1+.19*local+.64*variation;
  const drift=.47*local+.65*variation;
  return reference(city,year)*scale*Math.exp(drift*(year-1995)/31);
}
function sampleFor(b,s,factor=1){
  if(!b.residential)return null;
  const base=examplePrice(b,s.city,s.anchor);
  const price=factor===null?base:examplePrice(b,s.city,s.year)*factor;
  return {base,price,rate:100*(price/base-1)};
}
let values=[];
function pricesAt(s){
  const r=compute(s);
  return [1,inflation()?null:r.alt/r.price].map(factor=>{
    const prices=new Map();
    for(const b of scene().buildings){
      if(b.residential)prices.set(b.id,sampleFor(b,s,factor));
    }
    return prices;
  });
}
function render(){
  const count=state.compare?2:1;
  for(const [i,id] of ["left","right"].entries()){
    if(i>=count)break;
    const canvas=$(id);
    const items=renderMap(canvas,scene(),camera,{
      year:state.year,motion,values:values[i],selected:selected?.id,frame:canvas.clientWidth
    });
    frames.set(id,items);
    labelRoofs(canvas,items);
  }
  $("north").querySelector("svg").style.transform="rotate("+(camera.angle-Math.PI/4)+"rad)";
  $("tilt").textContent=camera.flat?"3D":"2D";
}
function draw(){
  cancelAnimationFrame(frame);
  frame=requestAnimationFrame(render);
}

// Find visible roofs near a set of widely spaced targets. Both sides of the
// comparison use the same targets and geometry, so the same homes are labeled.
function labelRoofs(canvas,items){
  const host=$(canvas.id+"Prices");
  const w=canvas.clientWidth,h=canvas.clientHeight;
  // Keep labels on the same roofs while the price and skyline change.
  if(motion?.t&&host.dataset.camera===JSON.stringify([w,h,camera])){
    const visible=new Map(items.map(o=>[o.b.id,o]));
    for(const btn of host.children){
      const o=visible.get(+btn.dataset.id);
      btn.hidden=!o;
      btn.style.opacity=o?o.built:0;
      if(!o)continue;
      btn.style.top=o.pt[1]-o.height+"px";
      btn.style.setProperty("--tone","rgb("+o.sample.rgb.join(",")+")");
      btn.firstChild.textContent=compact(o.sample.price);
      btn.lastChild.textContent=signed(o.sample.rate);
    }
    return;
  }
  host.dataset.camera=JSON.stringify([w,h,camera]);
  const compactView=matchMedia(state.compare?'(max-width:950px)':'(max-width:700px)').matches, short=h<390;
  const xs=w>1080?[.14,.38,.62,.84]:w>590?[.18,.5,.8]:[.25,.68];
  const ys=short?[.60]:h<510?[.4,.7]:[.29,.54,.78];
  const tags=[];
  const half=compactView?61:78;
  // Reserve the same space on both maps even when a control only covers one.
  const obstacles=[];
  for(const view of document.querySelectorAll(".viewport:not([hidden])")){
    const rect=view.getBoundingClientRect();
    for(const el of document.querySelectorAll(".overlay,.tools,.legend,#linked")){
      if(el.closest(".viewport")&&!view.contains(el))continue;
      const box=el.getBoundingClientRect();
      if(!box.width)continue;
      obstacles.push([box.left-rect.left,box.top-rect.top,box.right-rect.left,box.bottom-rect.top]);
    }
  }
  const candidates=items.filter(({sample,pt:[x,y],height})=>{
    const top=y-height;
    return sample&&x>half&&x<w-half&&top>65&&top<h-10&&
      !obstacles.some(([l,t,r,b])=>x+half>l&&x-half<r&&top+10>t&&top-65<b);
  });
  for(const [row,v] of ys.entries()){
    for(const [col,u] of xs.entries()){
      const x=w*u,y=h*v+((row+col)%2?21:-11);
      const distance=o=>Math.hypot(x-o.pt[0],y-o.pt[1]+o.height)-Math.min(50,o.height)*.42;
      candidates.sort((a,b)=>distance(a)-distance(b));
      for(const o of candidates){
        const px=o.pt[0],py=o.pt[1]-o.height;
        if(tags.some(t=>Math.abs(px-t.x)<(compactView?122:167)&&Math.abs(py-t.y)<(short?69:110)))continue;
        if(hitTest(canvas,items,px,py)!==o.b)continue;
        tags.push({x:px,y:py,o});
        break;
      }
    }
  }
  host.replaceChildren(...tags.map(({x,y,o})=>{
    const btn=document.createElement("button");
    btn.className="price";
    btn.dataset.id=o.b.id;
    btn.style.cssText="left:"+x+"px;top:"+y+"px;--tone:"+color(o.theme);
    btn.innerHTML=`<strong>${compact(o.sample.price)}</strong><span>${signed(o.sample.rate)}</span>`;
    btn.setAttribute("aria-label","Example "+money(o.sample.price)+", gap "+signed(o.sample.rate));
    btn.onclick=()=>inspect(o.b);
    return btn;
  }));
}
function closeDetail(){
  selected=null;$("detail").hidden=true;
}
function inspect(b){
  stop();closeDetail();
  if(!b){draw();return}
  selected=b;
  const a=values[0].get(b.id),alt=values[1].get(b.id);
  const street=scene().lines.map(l=>({name:l.name,...streetDistance(b,l)})).sort((a,b)=>a.closest-b.closest)[0];
  set("detail",`<div class="row"><small>${a?"Illustrative home":"Building outline"}</small>
    <button id="dismiss" aria-label="Close"><i>${icon("x")}</i></button></div><h2 id="near"></h2>
    ${a?pair(stamp(state.year),money(a.price))+pair("If prices tracked inflation",money(a.base))+
      pair("Gap since "+state.anchor,signed(a.rate)+" · "+money(a.price-a.base))+
      (state.compare?pair("What if?",money(alt.price)):"")+historyChart(b)+
      '<p>Example prices based on a market index. The amount caused by speculation is unknown.</p>':
      '<p>No residential example for this outline.</p>'}
    <button id="source">How we calculated it ${icon("arrow-up-right")}</button>`);
  $("near").textContent="Near "+street.name;
  $("detail").hidden=false;
  $("dismiss").onclick=()=>{closeDetail();draw()};
  $("source").onclick=guide;
  draw();
}
function historyChart(b){
  const start=Math.min(state.anchor,state.year-1);
  const data=Array.from({length:state.year-start+1},(_,i)=>examplePrice(b,state.city,start+i));
  const lo=Math.min(...data),range=Math.max(...data)-lo||1;
  const y=n=>75-66*(n-lo)/range;
  const path=data.map((n,i)=>[4+i*272/(data.length-1),y(n)].join(",")).join(" ");
  const base=y(values[0].get(b.id).base);
  return `<svg class="history" viewBox="0 0 280 100" role="img" aria-label="Example prices after inflation, ${start} to ${state.year}">
    <path d="M4 ${base}H276" stroke="#a9b6cb" stroke-dasharray="4 4"/>
    <polyline points="${path}" fill="none" stroke="#60e6c0" stroke-width="2"/>
    <text x="4" y="96">${start}</text><text x="276" text-anchor="end" y="96">${state.year}</text></svg>`;
}
function showImpact(price,alt){
  $("effect").textContent=signed(100*(alt/price-1));
  $("difference").textContent=money(Math.abs(alt-price))+(alt<price?" less":alt>price?" more":" change");
}

function showScenario(r){
  $("policy").value=state.policy;
  $("assumption").textContent=inflation()
    ?"Hold the "+state.anchor+" price constant after inflation. The investor share of the gap is unknown."
    :policies[state.policy][4];
  showImpact(r.price,r.alt);
  $("buyers").hidden=inflation();
  if(!inflation()){
    set("buyers",'<small>Resident buyers per 100 homes</small>'+
      [["Before",r.original],["After",r.owners]].map(([label,n])=>
        pair(label,n)+'<div><div style="width:'+n+'%"></div></div>').join(""));
  }
  $("modelNote").textContent=inflation()
    ?"Each example returns to its starting value in constant money. Choose a starting year in the map legend. A 100% gap means prices doubled, so returning to the benchmark cuts the price by 50%."
    :"In this fictional auction, 100 households compete with 60 investor bids. The last winning bid sets the price for all 100 homes. The maps apply that percentage change to every example, holding supply and rents fixed.";
}

function update(){
  closeDetail();
  if(state.anchor>state.year)state.anchor=1995;
  values=pricesAt(state);
  const r=compute(state),compare=state.compare;
  $("stage").classList.toggle("compare",compare);
  $("scenario").hidden=$("after").hidden=$("linked").hidden=!compare;
  $("intro").hidden=compare;
  $("workspace").classList.toggle("simulating",compare);
  $("what").setAttribute("aria-expanded",compare);
  if(compare)showScenario(r);
  $("year").value=state.year;
  cursor(state.year);
  $("anchor").value=state.anchor;
  for(const op of $("anchor").options)op.disabled=+op.value>state.year;
  [...$("dates").children].forEach((b,i)=>b.setAttribute("aria-pressed",state.year===years[i]));
  const change=realChange(state.city,state.anchor,state.year);
  const area=state.city?"New York metro":"São Paulo";
  if(!compare){
    const base=reference(state.city,state.anchor);
    set("market",area+" · "+stamp(state.year));
    set("bars",[["Market example",r.price],["Inflation only · "+state.anchor,base]].map(([label,n])=>
      pair(label,money(n))+'<div style="width:'+100*n/Math.max(r.price,base)+'%"></div>').join(""));
  }
  set("leftCard",compare?`<small>Before · Reference</small><strong>${money(r.price)}</strong>`:
    `<small>${area} · ${stamp(state.year)}</small><strong>${signed(change)}</strong><span>vs. inflation since ${state.anchor}</span>`);
  set("rightCard",compare?`<small>After · Simulation</small><strong>${money(r.alt)}</strong>`:"");
  if(!compare)set("rightPrices","");
  draw();
}
function guide(){
  stop();
  const data=cities[state.city],ny=state.city,r=compute(state);
  const model=`<h2>How far above inflation?</h2>
    <p>The large percentage tracks the market index. Roof prices and color differences are fictional examples. Gray outlines have no residential example. We vary the starting amount and growth around the index to show how a future map could work.</p>
    ${pair("Market reference · "+stamp(state.year),money(r.price))}
    ${pair("Tracking inflation from "+state.anchor,money(reference(state.city,state.anchor)))}
    <p>Divide the example price by its inflation benchmark and subtract one. A gap of 100% means twice the benchmark. Land, construction, credit and other changes can all contribute. The investor contribution remains unknown.</p>
    ${state.compare?`<h2>${r.title}</h2><p>${policies[state.policy][4]}</p>
    ${inflation()?"":`<p>In an invented 100-home auction, 100 families compete with 60 investor bids. The 40th family bids the reference, and the lowest bids 85%. Investors budget 110% including any duty. All winners pay the 100th eligible bid. We apply the resulting percentage change to every example, holding construction and rents fixed.</p>`}
    ${pair("Simulated reference",money(r.alt))}${pair("Change",signed(r.rate))}`:""}`;

  const records=`<h2>What the data supports</h2>
    ${pair("Mapped outlines",fmt(data.buildings.length))}
    ${pair("With height information",fmt(data.buildings.filter(b=>b[0]).length))}
    ${pair("Transfer sample",data.count+" records")}
    ${pair("Sample median",money(data.median))}
    <p>${ny?"The reference uses the median of 54 Brooklyn class A and B sale records of at least $10,000 on lots with one footprint in the sample window in 2025. These include whole one- and two-family properties. The FHFA New York metro division index, including refinancing appraisals, scales that example through time after CPI-U. Prices use 2025 dollars.":"The reference is 60 m² at São Paulo’s September 2026 average asking price, adjusted over time using FipeZAP and IPCA. For context the separate transfer sample covers Jan–Aug 2026 ITBI payment sheets, full apartment purchases over R$10,000 with Pinheiros in the neighborhood field. The sample median is a declared amount."}</p>
    <p>${ny?"NYC supplies roof heights in feet and construction years. Heights are converted to meters.":"Microsoft footprints are linked by centroid to municipal parcels. Roof height assumes three meters per median reported floor. On parcels with several footprints only the largest gets this estimate. The IPTU corrected year can reflect improvements."} Unknown heights use a low placeholder. Undated outlines stay visible. Newer dated buildings are hidden during replay. Demolished buildings are missing, so past skylines are approximations.</p>
    <h3>Sources and credits</h3>
    <p>${ny?'<a href="https://data.cityofnewyork.us/d/5zhs-2jue">NYC buildings</a> · <a href="https://data.cityofnewyork.us/d/64uk-42ks">PLUTO</a> · <a href="https://www.nyc.gov/site/finance/property/property-annualized-sales-update.page">NYC Finance</a> · <a href="https://www.fhfa.gov/data/hpi/datasets">FHFA</a>':'<a href="https://github.com/microsoft/GlobalMLBuildingFootprints">Microsoft building footprints</a> · <a href="https://prefeitura.sp.gov.br/web/fazenda/w/acesso_a_informacao/31501">São Paulo ITBI</a> · <a href="https://github.com/imobsp/itbi-sp/releases">Community mirrors of IPTU, parcels and ITBI</a> · <a href="https://www.fipe.org.br/pt-br/indices/fipezap/">FipeZAP</a>'}</p>
    <p>Streets and green spaces © <a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a> via <a href="https://openfreemap.org/">OpenFreeMap</a> and <a href="https://openmaptiles.org/">OpenMapTiles</a>. Local research preview. <a href="#solutions">Policy research ↗</a></p>`;

  set("paper",model+records);
  $("info").showModal();$("info").scrollTop=0;
}
function cursor(year){
  const dates=$("dates");
  const dots=[...dates.children].filter(b=>b.offsetWidth);
  const right=dots.findIndex(b=>+b.textContent>=year);
  if(right<0)return;
  const a=dots[Math.max(0,right-1)],b=dots[right];
  const position=el=>el.offsetLeft+el.offsetWidth/2;
  const t=(year-a.textContent)/(b.textContent-a.textContent||1);
  dates.style.setProperty("--cursor",mix(position(a),position(b),t)+"px");
}
const mix=(a,b,t)=>a+(b-a)*t;
function blendPrice(a,b,t){
  const start=bands[gapBand(a.rate)].rgb,end=bands[gapBand(b.rate)].rgb;
  return {base:a.base,price:mix(a.price,b.price,t),rate:mix(a.rate,b.rate,t),
    rgb:start===end?start:start.map((v,i)=>Math.round(mix(v,end[i],smooth(t))))};
}

function stop(){
  playback=false;
  if(motion){
    cancelAnimationFrame(motion.frame);
    state.year=motion.t<.5?motion.from:motion.to;
    motion=null;
    update();
  }
  set("play",icon("play"));$("play").setAttribute("aria-label","Play history");
}
function go(y){
  const to=+y,from=state.year;
  if(to===from)return;
  closeDetail();
  if(to<state.anchor){
    state.anchor=1995;
    update();
  }
  const target={...state,year:to};
  const reduced=matchMedia("(prefers-reduced-motion: reduce)").matches;
  const duration=playback&&to>from?850:Math.min(1200,540+Math.abs(to-from)*36);
  const start=values,end=pricesAt(target);
  const a=compute(state),b=compute(target);
  if(!reduced&&!state.compare){
    const period=(state.city?"New York metro":"São Paulo")+" · "+from+" → "+to;
    $("leftCard").firstChild.textContent=period;
    $("market").textContent=period;
  }
  const started=performance.now();
  motion={from,to,t:0};
  function tick(now){
    const t=clamp((now-started)/duration,0,1);
    if(t===1||reduced&&(!playback||to<from)){
      motion=null;
      state.year=to;
      update();
      if(playback&&to<2026)go(to+1);
      else stop();
      return;
    }
    motion.frame=requestAnimationFrame(tick);
    if(reduced)return;
    motion.t=t;
    const f=playback&&to>from?t:smooth(t);
    cursor(mix(from,to,f));
    values=start.slice(0,state.compare?2:1).map((prices,i)=>{
      const result=new Map();
      for(const [id,sample] of prices)result.set(id,blendPrice(sample,end[i].get(id),f));
      return result;
    });
    const price=mix(a.price,b.price,f),alt=mix(a.alt,b.alt,f);
    const base=reference(state.city,state.anchor);
    if(state.compare){
      $("leftCard").lastChild.textContent=money(price);
      $("rightCard").lastChild.textContent=money(alt);
      showImpact(price,alt);
    }else{
      $("leftCard").querySelector("strong").textContent=signed(100*(price/base-1));
      $("bars").querySelector("b").textContent=money(price);
      $("bars").children[1].style.width=100*price/Math.max(price,base)+"%";
      $("bars").children[3].style.width=100*base/Math.max(price,base)+"%";
    }
    render();
  }
  motion.frame=requestAnimationFrame(tick);
}
function resetCamera(){
  camera=cameraFor(scene());closeDetail();draw();
}
function zoom(f){
  camera.zoom=clamp(camera.zoom*f,.74,3.6);draw();
}
function pan(x,y,dx,dy,p){
  const lim=state.city?350:670;
  camera.x=clamp(x-(p.c*dx+p.s*dy/p.slope)/p.z,-lim,lim);
  camera.y=clamp(y-(-p.s*dx+p.c*dy/p.slope)/p.z,-lim,lim);
  draw();
}
function gestures(canvas){
  canvas.onwheel=e=>{e.preventDefault();zoom(Math.exp(-clamp(e.deltaY,-90,90)*.003))};
  canvas.onpointerdown=e=>{
    if(!e.isPrimary)return;
    stop();
    drag={x:e.clientX,y:e.clientY,ox:camera.x,oy:camera.y};
    canvas.setPointerCapture(e.pointerId);
  };
  const hit=e=>hitTest(canvas,frames.get(canvas.id)||[],e.offsetX,e.offsetY);
  canvas.onpointermove=e=>{
    if(!e.isPrimary)return;
    if(drag){
      pan(drag.ox,drag.oy,e.clientX-drag.x,e.clientY-drag.y,canvas.projection);
      return;
    }
  };
  canvas.onpointercancel=()=>drag=null;
  canvas.onpointerup=e=>{
    if(!e.isPrimary)return;
    if(drag && Math.hypot(e.clientX-drag.x,e.clientY-drag.y)<6)inspect(hit(e));
    drag=null;
  };
  canvas.onkeydown=e=>{
    const d={ArrowUp:[0,50],ArrowDown:[0,-50],ArrowLeft:[50,0],ArrowRight:[-50,0]}[e.key];
    if(d){e.preventDefault();pan(camera.x,camera.y,...d,canvas.projection)}
    if(e.key==="+"||e.key==="=")zoom(1.2);
    if(e.key==="-")zoom(1/1.2);
    if(e.key==="Enter"){
      const dist=b=>Math.hypot(b.x-camera.x,b.y-camera.y);
      inspect(frames.get(canvas.id).map(a=>a.b).sort((a,b)=>dist(a)-dist(b))[0]);
    }
  };
}

function compareMode(enabled){
  stop();
  const switchView=()=>{
    $("explain").open=false;
    $("scenario").scrollTop=0;
    state.compare=enabled;
    update();
    cancelAnimationFrame(frame);
    render();
    $(enabled?"policy":"what").focus({preventScroll:true});
  };
  if(document.startViewTransition&&!matchMedia("(prefers-reduced-motion: reduce)").matches){
    document.startViewTransition(switchView);
  }else switchView();
}

function storyCharts(){
  const series=[0,1].map(city=>Array.from({length:32},(_,i)=>100+realChange(city,1995,1995+i)));
  const top=Math.ceil(Math.max(...series.flat())/50)*50;
  const x=i=>42+i*540/31,y=n=>240-216*n/top;
  const lines=series.map((data,i)=>{
    const points=data.map((v,j)=>x(j)+","+y(v)).join(" ");
    return `<polyline points="${points}" fill="none" stroke="currentColor" stroke-width="3.5" class="line${i}"/>`;
  });
  set("trend",`<div class="series">${series.map((data,i)=>`<b class="line${i}">${i?"New York metro":"São Paulo"} · ${Math.round(data.at(-1))}</b>`).join("")}</div>
    <svg viewBox="-16 0 632 278" role="img" aria-label="Inflation-adjusted home prices relative to 1995">
    ${Array.from({length:top/50+1},(_,i)=>`<text x="32" text-anchor="end" y="${y(i*50)+5}">${i*50}</text>
    <path d="M42 ${y(i*50)}H582" stroke="${i===2?"#657886":"#d8dfde"}" stroke-dasharray="${i===2?5:0}"/>`).join("")}
    ${[0,5,10,15,20,25,31].map(i=>`<text text-anchor="middle" x="${x(i)}" y="267">${1995+i}</text>`).join("")}
    ${lines.join("")}</svg>`);
  set("auction",`<div class="series"><b>Resident buyers</b><b>Investor buyers</b></div>`+
    [[60,0,"Open bidding"],[20,0,"Resident priority"],[60,20,"20% duty"],[0,0,"Residents only"]].map(([limit,tax,name])=>{
      const result=scenario({limit,tax,premium:10,bid:85});
      const n=result.owners;
      return `<div class="row">${name}<b>${signed(100*(result.price/housingData.asking-1))}</b></div>
        <div class="stack"><span style="width:${n}%">${n}</span>${n<100?100-n:""}</div>`;
    }).join(""));
}

function start(){
  document.querySelectorAll("[data-icon]").forEach(n=>n.outerHTML=icon(n.dataset.icon));
  set("anchor",[1995,2000,2008,2015,2019,2022].map(y=>`<option>${y}</option>`).join(""));
  set("key",bands.map((b,i)=>`<span style="--tone:${color(i)}">${b.label}</span>`).join(""));
  $("anchor").onchange=e=>{const anchor=+e.target.value;stop();state.anchor=anchor;update()};
  $("what").onclick=()=>compareMode(true);
  $("exit").onclick=()=>compareMode(false);
  $("explain").ontoggle=()=>{
    if($("explain").open)$("modelNote").scrollIntoView({block:"nearest"});
    else $("scenario").scrollTop=0;
  };
  $("simulate").onclick=()=>{
    $("story").close();
    state.policy=0;
    compareMode(true);
  };
  document.addEventListener("click",e=>{
    const link=e.target.closest('a[href="#article"],a[href="#solutions"]');
    if(!link)return;
    e.preventDefault();
    stop();
    $("info").close();
    $("story").showModal();
    $("story").scrollTop=link.hash==="#article"?0:$("solutions").offsetTop-70;
  });
  storyCharts();
  $("policy").onchange=e=>{const policy=+e.target.value;stop();state.policy=policy;update()};
  $("guide").onclick=$("method").onclick=guide;
  document.onkeydown=e=>{
    if(e.key!=="Escape"||$("info").open||$("story").open)return;
    if(selected){closeDetail();draw()}
    else if(state.compare)compareMode(false)
  };
  set("dates",years.map(y=>`<button>${y}</button>`).join(""));
  set("year",Array.from({length:32},(_,i)=>`<option>${1995+i}</option>`).join(""));
  $("year").onchange=e=>{const year=e.target.value;stop();go(year)};
  [...$("dates").children].forEach((b,i)=>b.onclick=()=>{stop();go(years[i])});
  $("city").onchange=e=>{stop();state.city=e.target.selectedIndex;resetCamera();update()};

  $("zoomIn").onclick=()=>zoom(1.25);
  $("zoomOut").onclick=()=>zoom(.8);
  $("turn").onclick=()=>{camera.angle-=Math.PI/6;draw()};
  $("north").onclick=()=>{camera.angle=0;draw()};
  $("tilt").onclick=()=>{camera.flat=!camera.flat;draw()};
  $("home").onclick=resetCamera;
  $("play").onclick=()=>{
    if(playback)return stop();
    stop();
    playback=true;
    set("play",icon("pause"));$("play").setAttribute("aria-label","Pause history");
    go(state.year===2026?1995:state.year+1);
  };

  gestures($("left"));gestures($("right"));
  new ResizeObserver(()=>{cursor(state.year);draw()}).observe($("stage"));
  document.fonts.ready.then(draw);
  stop();update();
}
start();
