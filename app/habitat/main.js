const $ = id => document.getElementById(id);
const all = s => [...document.querySelectorAll(s)];
const icon = name => `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true">${icons[name]}</svg>`;
const fmt = n => Math.round(n).toLocaleString("en-US");
const money = (n,us=false) => (n<0?"−":"")+(us?"$":"R$")+fmt(Math.abs(n));
const pct = n => (n>0?"+":"")+n.toFixed(1)+"%";
const set = (id,content) => $(id).innerHTML=content;
const mark = (button,active) => button.setAttribute("aria-pressed",active);
const rule = (label,value) => `<div class="pair"><span>${label}</span><strong>${value}</strong></div>`;
const stat = (label,value,cls="") => `<div><small>${label}</small><strong class="${cls}">${value}</strong></div>`;
const selectYears = (start,end) => Array.from({length:end-start+1},(_,i)=>`<option>${start+i}</option>`).join("");
function progress(el) {
  el.style.setProperty("--pos",100*(el.value-el.min)/(el.max-el.min)+"%");
}
all("[data-icon]").forEach(el=>el.outerHTML=icon(el.dataset.icon));

const mapState = {city:0, layer:0, year:2026,base:1995,zoom:1.28,dx:0,dy:0,flat:false};
let world, picks=[], selected, frame, timer, dragging, hiddenPanel=false;
let file, defaultFile;
const districtNames = () => places[mapState.city].slice(2);
const district = t => t.x < -282 ? 5 : t.y < -210 ? 4 : t.x>260 ? 2 : t.y>240 ? 3 : t.x>55 ? 1 : 0;
function metricValue(t) {
  const {city,year,base,layer}=mapState;
  return localMetrics(t,year,base,realChange(city,base,year))[layer];
}
function metricText(v) {
  return mapState.layer===5?Math.round(v)+" yr":(mapState.layer===0?pct(v):v.toFixed(1)+"%");
}
function metricColor(v) {
  const m=metrics[mapState.layer];
  return m[3][m[4].filter(n=>n<=v).length];
}
function benchmark() {
  const {city,base,year}=mapState;
  const name=places[city][0];
  const real = realChange(city,base,year);
  const values=Array.from({length:year-base+1},(_,i)=>realChange(city,base,base+i));
  const hi=Math.max(...values,1),lo=Math.min(...values,0);
  const y=v=>55-(v-lo)/(hi-lo)*48;
  const path=values.map((v,i)=>(i?"L":"M")+(2+207*i/Math.max(1,values.length-1))+" "+y(v)).join(" ");
  set("benchmark",`
    <div class="bar"><small>Market index</small><span class="verified">Historical</span></div>
    <div class="big">${pct(real)}</div>
    <div class="hint">After inflation since Dec ${base}</div>
    <svg class="spark" role="img" aria-label="${name} real growth ${pct(real)}" viewBox="0 0 214 62">
      <defs><linearGradient id="fade" x2="0" y2="1"><stop stop-color="#51e5bc" stop-opacity=".32"/><stop offset="1" stop-color="#51e5bc" stop-opacity="0"/></linearGradient></defs>
      <path d="M0 ${y(0)}H214" stroke="#6e8297" stroke-dasharray="3 4"/>
      <path d="${path} L209 62H2Z" fill="url(#fade)"/>
      <path d="${path}" fill="none" stroke="#5ce8c2" stroke-width="2.2"/>
      <circle cx="209" cy="${y(real)}" r="3.2" fill="#5ce8c2"/>
    </svg>
    <div class="bar hint"><span>${base}</span><span>${places[city][1]==="BR"?"Asking prices":"FHFA metro index"}</span><span>${year}</span></div>
    ${city===0?`<div class="ref">${rule("60 m² example",money(priceAt(year)))}${rule("Inflation only",money(priceAt(base)))}${rule("Price gap",money(priceAt(year)-priceAt(base)))}<div class="hint">In Sep 2026 reais</div></div>`:""}
    <button class="link compare" id="compare">${icon("arrow-right-left")}Compare markets</button>
  `);
  $("compare").onclick=()=>{
    $("compareYear").value=Math.max(2010,base);
    compareMarkets();$("comparison").showModal();
  };
}
function compareMarkets() {
  const start=+$("compareYear").value;
  const changes=places.map((_,i)=>realChange(i,start,2026));
  const max=Math.max(...changes.map(Math.abs));
  set("cities",places.map(([place,cc],i)=>`<button class="city" data-index="${i}">
    <span>${place} <small>${cc}</small></span>
    <span class="axis"><i style="left:${50+Math.min(0,changes[i])/max*50}%;width:${Math.abs(changes[i])/max*50}%;background:var(--${changes[i]>=0?"green":"orange"})"></i></span>
    <strong>${pct(changes[i])}</strong>${icon("chevron-right")}</button>`).join(""));
  all(".city").forEach(button=>button.onclick=()=>{
    stop();$("market").value=button.dataset.index;market();
    mapState.base=start;time();$("comparison").close();
    $("layers").classList.remove("open");
  });
}
function legend() {
  const {layer,city}=mapState;
  const [name,,unit,colors,breaks]=metrics[layer];
  set("mapname",places[city][0]+" · "+name);
  set("legend",`<p>${unit}${layer===5?"":" (%)"}</p>
    <div class="ramp">${colors.map(c=>`<i style="background:${c}"></i>`).join("")}</div>
    <div class="numbers">${breaks.map(v=>`<span>${v}</span>`).join("")}</div>`);
  all("#layerlist button").forEach((b,i)=>mark(b,i===layer));
}
function inspect() {
  const t=selected;
  if(!t || hiddenPanel || mapState.year<t.built) {
    $("inspector").hidden=true;
    return;
  }
  $("inspector").hidden=false;
  const {year,base,city,layer}=mapState;
  const v=metricValue(t), n=localMetrics(t,year,base,realChange(city,base,year));
  const rows=[1,2,3,4,5].filter(i=>i!==layer).slice(0,3);
  set("inspector",`
    <div class="bar"><small>Building #${t.id}</small><button id="dismiss" aria-label="Close inspector">${icon("x")}</button></div>
    <h2>${districtNames()[district(t)]}</h2>
    <p>${t.homes} homes · ${t.floors} floors · Built ${t.built}</p>
    <div class="readingValue"><div class="bar"><span>${metrics[layer][0]}</span><span class="tag">Mock</span></div>
    <strong style="color:color-mix(in srgb,${metricColor(v)} 65%,white)">${metricText(v)}</strong>
    <p>${layer===0?"Area estimate · "+base+" to "+year:"Illustrative data for "+year}</p></div>
    ${rows.map(i=>rule(metrics[i][0],i===5?n[i]+" years":n[i].toFixed(1)+"%")).join("")}
    <button class="primary" id="trace" ${t.built===2026?"disabled":""}>${t.built===2026?"No prior year to compare":"Investigate a sale "+icon("arrow-right")}</button>
  `);
  $("dismiss").onclick=()=>{hiddenPanel=true;inspect();paintLabels()};
  $("trace").onclick=()=>{
    file={city,id:t.id,built:t.built,start:Math.min(2025,Math.max(t.built,base)),homes:t.homes,floors:t.floors};
    setupFile();
    tab(false);
    location.hash="investigation";
  };
}
function paintLabels() {
  const W=$("scene").clientWidth,H=$("scene").clientHeight;
  const names=districtNames();
  const taken=[];
  let html="";
  const pos=picks.find(p=>p.t===selected);
  if(pos && !hiddenPanel) {
    html+=`<span class="pin" style="left:${pos.x}px;top:${pos.y}px"></span>`;
    taken.push([pos.x,pos.y]);
  }
  // Labels track a fixed block as the camera moves.
  const sites=[[-90,-40],[173,82],[357,-173],[85,345],[-105,-310],[-470,75]];
  for(const [i,[u,v]] of sites.entries()) {
    const {zoom,dx,dy,flat}=mapState;
    const z=zoom*(W<650?.82:1);
    const x=W*(W>850?.39:.49)+dx+z*(u*.894-v*.447);
    const y=H*.52+dy+z*((u*.447+v*.894)*(flat?1:.685)-24);
    if(x<55||x>W-55||y<70||y>H-65||taken.some(([a,b])=>Math.abs(a-x)<128&&Math.abs(b-y)<59)) continue;
    taken.push([x,y]);
    html+=`<span class="place" style="left:${x}px;top:${y}px">${names[i]}</span>`;
  }
  set("labels",html);
}
function draw() {
  if($("observatory").hidden) return;
  picks=drawCity($("scene"),world,mapState);
  paintLabels();
}
function redraw() {
  cancelAnimationFrame(frame);
  frame=requestAnimationFrame(draw);
}
function time() {
  const {year,base}=mapState;
  $("year").value=year;
  progress($("year"));
  $("now").textContent=year;
  $("month").textContent=year===2026?"Sep":"Dec";
  $("base").value=base;
  benchmark(); inspect(); redraw();
}
function market() {
  const city=+$("market").value;
  const earliest=city<4?1980:2010;
  const base=city<4?1995:2010;
  Object.assign(mapState,{city,year:2026,base,dx:0,dy:0});
  world=makeCity(city);
  selected=world.towers.find(t=>Math.abs(t.x)<48 && Math.abs(t.y)<72 && t.floors>6 && t.built<=base)
    ||world.towers.find(t=>Math.abs(t.x)<65 && Math.abs(t.y)<75 && t.built<=base);
  if(!file && selected) {
    defaultFile={city,id:selected.id,start:base,homes:selected.homes,floors:selected.floors,built:selected.built};
    file=defaultFile;
  }
  hiddenPanel=window.innerWidth<960;
  $("base").innerHTML=selectYears(earliest,2025);
  $("year").min=earliest;
  set("ticks",Array.from({length:7},(_,i)=>`<span>${Math.round(earliest+i*(2026-earliest)/6)}</span>`).join(""));
  legend();time();
}
function stop() {
  clearInterval(timer);timer=null;
  set("play",icon("play"));$("play").setAttribute("aria-label","Play history");
}
function setYear(y) {
  mapState.year=y;
  if(y<mapState.base) mapState.base=y;
  time();
}
function nearest(event) {
  const rect=$("scene").getBoundingClientRect();
  const x=event.clientX-rect.left,y=event.clientY-rect.top;
  let closest=null,dist=24;
  for(let i=picks.length-1;i>=0;i--) {
    const p=picks[i];
    const score=Math.hypot(p.x-x,clamp(y,p.y,p.y+p.h)-y);
    if(score<dist) {closest=p.t;dist=score}
  }
  return closest;
}
function initMap() {
  set("compareYear",selectYears(2010,2025));
  $("compareYear").onchange=compareMarkets;
  set("market",places.map(([name,cc],i)=>`<option value="${i}">${name}, ${cc}</option>`).join(""));
  $("market").onchange=()=>{stop();market()};
  set("layerlist",metrics.map(([name,id])=>`<button>${icon(id)}${name}<i></i></button>`).join(""));
  all("#layerlist button").forEach((b,i)=>b.onclick=()=>{
    mapState.layer=i;legend();inspect();redraw();$("layers").classList.remove("open");
  });
  $("options").onclick=()=>$("layers").classList.add("open");
  $("done").onclick=()=>$("layers").classList.remove("open");
  $("base").onchange=e=>{
    stop();mapState.base=+e.target.value;
    mapState.year=Math.max(mapState.year,mapState.base);time();
  };
  $("year").oninput=e=>{stop();setYear(+e.target.value)};
  $("play").onclick=()=>{
    if(timer) return stop();
    if(mapState.year===2026) setYear(mapState.base);
    set("play",icon("pause"));$("play").setAttribute("aria-label","Pause history");
    timer=setInterval(()=>{setYear(mapState.year+1);if(mapState.year>=2026)stop()},510);
  };
  const canvas=$("scene");
  const zoom=f=>{mapState.zoom=clamp(mapState.zoom*f,.78,3);redraw()};
  $("plus").onclick=()=>zoom(1.25);
  $("minus").onclick=()=>zoom(.8);
  $("center").onclick=()=>{Object.assign(mapState,{dx:0,dy:0,zoom:1.28});redraw()};
  $("tilt").onclick=e=>{mapState.flat=!mapState.flat;e.currentTarget.textContent=mapState.flat?"3D":"2D";redraw()};
  canvas.onkeydown=e=>{
    const step={ArrowLeft:-1,ArrowRight:1,ArrowDown:10,ArrowUp:-10}[e.key];
    if(!step)return;
    e.preventDefault();
    const visible=picks.filter(p=>p.x>20&&p.y>20&&p.x<canvas.clientWidth-20&&p.y<canvas.clientHeight-20);
    if(!visible.length)return;
    const index=visible.findIndex(p=>p.t===selected);
    selected=visible[(Math.max(0,index)+step+visible.length)%visible.length].t;
    hiddenPanel=false;inspect();paintLabels();
  };
  canvas.onwheel=e=>{e.preventDefault();zoom(e.deltaY>0?.92:1.08)};
  canvas.onpointerdown=e=>{
    dragging={x:e.clientX,y:e.clientY,dx:mapState.dx,dy:mapState.dy};
    canvas.setPointerCapture(e.pointerId);
    $("rollover").hidden=true;
  };
  canvas.onpointermove=e=>{
    if(dragging) {
      mapState.dx=clamp(dragging.dx+e.clientX-dragging.x,-470,470);
      mapState.dy=clamp(dragging.dy+e.clientY-dragging.y,-330,330);
      redraw();return;
    }
    const t=nearest(e),box=$("rollover");
    box.hidden=!t;
    if(!t) return;
    box.style.left=clamp(e.offsetX+12,0,canvas.clientWidth-168)+"px";
    box.style.top=Math.max(0,e.offsetY-65)+"px";
    box.innerHTML="#"+t.id+" · "+metricText(metricValue(t))+"<br>Simulated building";
  };
  canvas.onpointerleave=()=>$("rollover").hidden=true;
  canvas.onpointercancel=()=>dragging=null;
  canvas.onpointerup=e=>{
    if(dragging && Math.hypot(e.clientX-dragging.x,e.clientY-dragging.y)<5) {
      const t=nearest(e);
      if(t) {selected=t;hiddenPanel=false;inspect();paintLabels()}
    }
    dragging=null;
  };
  new ResizeObserver(redraw).observe(canvas);
  market();
}

const settings=[
  ["limit","Investor purchase limit",0,60,20," homes"],
  ["tax","Additional purchase duty",0,35,0,"%"],
  ["bid","Lowest family offer",60,99,85,"%"],
  ["premium","Investor budget above reference",0,40,10,"%"]
];
let comparison;
function twin(title,result,other) {
  const amount=result.price;
  return `<article class="card twin">
    <div class="bar"><h3>${title}</h3><span class="tag">${other?"Policy":"Baseline"}</span></div>
    <div class="model">${miniature(result.owners)}</div>
    <small>Price per home</small>
    <div class="big">${money(amount)}</div>
    ${rule("Resident buyers",result.owners+" / 100")}
    ${rule("Investor purchases",100-result.owners)}
    ${rule("Total extra duty",money(result.duty))}
  </article>`;
}
function rankView() {
  const rank=+$("rank").value;
  const x=i=>10+i*880/159, y=v=>10+(1.4-v)*170;
  const graph=comparison.map(({bids},i)=>{
    const points=bids.map((b,j)=>x(j)+","+y(b.offer)).join(" ");
    const color=i?"#61e9c0":"#b69afa";
    const b=bids[rank-1];
    return `<polyline points="${points}" fill="none" stroke="${color}" stroke-width="3" ${i?"":'stroke-dasharray="7 5"'}/>
      ${b?`<circle cx="${x(rank-1)}" cy="${y(b.offer)}" r="5" fill="${color}"/>`:""}`;
  }).join("");
  set("curve",`<svg viewBox="0 0 900 158" preserveAspectRatio="none" aria-hidden="true">
    <rect x="10" width="${x(99)-10}" height="158" fill="#65e8c009"/>
    <path stroke="#52687d" stroke-dasharray="4 4" d="M10 78H890M${x(99)} 0V158"/>
    <path stroke="#e5ebf3" d="M${x(rank-1)} 0V158"/>${graph}</svg>`);
  set("rankInfo",`<b>Bid #${rank} · ${rank>100?"Outside top 100":"Winning rank"}</b>`+
    comparison.map(({bids},i)=>{
      const bid=bids[rank-1];
      return `<span class="${i?"green":"purple"}">${i?"Policy":"Baseline"} · ${bid?(bid.resident?"Family ":"Investor ")+money(bid.offer*housingData.asking):"No bid"}</span>`;
    }).join(""));
  progress($("rank"));
}
function simulate() {
  const params={};
  for(const [id,,,,,unit] of settings) {
    params[id]=+$(id).value;
    $(id+"Out").textContent=params[id]+unit;
    progress($(id));
  }
  const before=scenario({...params,limit:60,tax:0}), after=scenario(params);
  comparison=[before,after];
  set("twins",twin("Original rules",before,false)+twin("Your rules",after,true));
  const diff=after.owners-before.owners;
  set("impact",`<div class="facts">
    ${stat("Price change",pct((after.price/before.price-1)*100),"green")}
    ${stat("Price reduction",money(before.price-after.price))}
    ${stat("More resident buyers","+"+diff)}</div>
    <p>${diff?diff+" more households buy the homes they live in. If every investor would have leased a unit, "+diff+" fewer homes enter the rental pool.":"The winning buyer mix is unchanged. Try a tighter purchase limit or a higher duty."}</p>`);
  rankView();
  replayView();
}
function replayView() {
  const adopt=+$("adopt").value, coverage=+$("coverage").value, cursor=+$("cursor").value;
  const rows=replay(adopt,coverage,...comparison);
  for(const id of ["adopt","coverage","cursor"])progress($(id));
  $("adoptOut").textContent=adopt;
  $("coverageOut").textContent=coverage+"%";
  const r=rows[cursor-1995];
  const w=Math.max(256,$("replayPlot").clientWidth);
  const x=y=>48+(w-70)*(y-1995)/31, y=n=>185-n/1000000*165;
  const paths=["observed","modeled"].map((key,i)=>{
    const line=rows.map(r=>x(r.year)+","+y(r[key])).join(" ");
    const c=i?"#5ce6bf":"#b69afa";
    return `<polyline points="${line}" stroke="${c}" stroke-width="2.3" fill="none" ${i?'stroke-dasharray="6 3"':""}/>
      <circle cx="${x(cursor)}" cy="${y(r[key])}" r="4" fill="${c}"/>`;
  });
  set("replayPlot",`<svg viewBox="0 0 ${w} 224" role="img" aria-label="Historical asking and simulated prices from 1995 to 2026">
    ${[0,250000,500000,750000,1000000].map(n=>`<path d="M48 ${y(n)}H${w-22}" stroke="#354052"/><text x="0" y="${y(n)+4}">${n/1000}k</text>`).join("")}
    <rect x="${x(adopt)}" y="20" height="165" width="${x(2026)-x(adopt)}" fill="#5ce6bf0c"/>
    <path d="M${x(adopt)} 20V185" stroke="#5ce6bf" stroke-dasharray="3 4"/>
    <path d="M${x(cursor)} 20V185" stroke="#abb9c7"/>
    ${paths.join("")}
    ${(w<500?[1995,2005,2015,2026]:[1995,2000,2005,2010,2015,2020,2026]).map(v=>`<text text-anchor="middle" x="${x(v)}" y="212">${v}</text>`).join("")}</svg>`);
  set("replayValues",stat(cursor+" asking",money(r.observed),"purple")+stat(cursor+" simulated",money(r.modeled),"green")+stat("Difference",money(r.modeled-r.observed)));
}
function initSimulation() {
  set("params",settings.map(([id,name,min,max,value],i)=>`
    ${i===2?'<div class="rule"></div><small>Shared bid assumptions</small>':""}
    <label>${name}<output id="${id}Out"></output><input type="range" min="${min}" max="${max}" value="${value}" id="${id}"></label>`).join(""));
  for(const [id] of settings) $(id).oninput=()=>{
    if(id==="limit"||id==="tax")$("preset").selectedIndex=4;
    simulate();
  };
  $("preset").onchange=()=>{
    const [limit,tax]=[[20,0],[60,20],[0,0],[60,0]][$("preset").selectedIndex];
    $("limit").value=limit;$("tax").value=tax;simulate();
  };
  $("reset").onclick=()=>{
    for(const [id,,,,value] of settings) $(id).value=value;
    $("adopt").value=2008;$("coverage").value=80;$("cursor").value=2026;
    $("rank").value=100;$("preset").selectedIndex=0;simulate();
  };
  for(const id of ["adopt","coverage","cursor"]) $(id).oninput=replayView;
  $("rank").oninput=rankView;
  $("curve").onpointermove=e=>{
    $("rank").value=1+159*clamp((e.clientX-$("curve").getBoundingClientRect().left)/$("curve").clientWidth,0,1);
    rankView();
  };
  simulate();
}
function tab(data) {
  $("casePane").hidden=data;$("dataPane").hidden=!data;
  mark($("caseTab"),!data);mark($("dataTab"),data);
}
function setupFile() {
  const {city,id,homes,floors,start}=file;
  const name=places[city][0];
  const h=clamp(floors,4,15);
  set("portrait",`<svg viewBox="0 0 280 152" aria-hidden="true">
    <defs><pattern id="grid" width="24" height="12" patternUnits="userSpaceOnUse"><path d="M0 6L12 0L24 6L12 12Z" stroke="#476784" stroke-width=".5" fill="none"/></pattern></defs>
    <rect width="280" height="152" fill="url(#grid)"/>
    <path fill="#122937" stroke="#60e9bf" d="M57 112L144 81L220 112L132 146Z"/>
    ${Array.from({length:h},(_,i)=>`<g transform="translate(134 ${131-i*94/h}) scale(1 ${12/h})" stroke="#88ead0" stroke-width=".8">
      <path d="M-48 -17L0 0L62 -20V-29L0 -9L-48 -26Z" fill="#1b3f50"/>
      <path d="M-48 -26L14 -46L62 -29L0 -9Z" fill="#31625f"/>
      <path d="M0 0V-9M-48 -20L0 -3L62 -23M-48 -23L0 -6L62 -26" fill="none"/>
    </g>`).join("")}</svg>`);
  set("identity",`<h2>${name}</h2><p>Building #${id} · ${homes} homes · ${floors} floors</p>`);
  set("events",`<label class="sub">First purchase year<select id="purchase">${selectYears(Math.max(city<4?1980:2010,file.built),2025)}</select></label><div id="log"></div>`);
  $("purchase").value=start;$("purchase").onchange=updateFile;
  updateFile();
}
function updateFile() {
  const {city}=file;
  const start=+$("purchase").value;
  const us=places[city][1]==="US", reference=city===0?housingData.asking:us?840000:490000;
  const initial=reference/(1+realChange(city,start,2026)/100);
  const value=file.policy??reference;
  const fees=+$("fees").value, ren=+$("ren").value;
  const result=ledger(value,initial,value*ren/100,fees);
  const cash=n=>money(n,us);
  progress($("fees"));progress($("ren"));
  $("renOut").textContent=ren+"%";$("feesOut").textContent=fees+"%";
  set("caseIntro",`One illustrative home · ${start} to 2026 · September 2026 ${us?"dollars":"reais"}. The purchase follows the market index. ${file.policy?"Resale uses the simulated winning price when you opened this case.":city===0?"The sale uses São Paulo’s 60 m² example.":"The sale amount is fictional."}`);
  if(file.policy) {
    $("caseIntro").insertAdjacentHTML("beforeend",'<button class="link compare" id="restore">Restore historical reference</button>');
    $("restore").onclick=()=>{file=defaultFile;updateFile()};
  }
  set("log",[[start,"Original purchase",initial],[Math.floor((start+2027)/2),"Improvements",result.improvements],[2026,"Resale",value]].map(([y,label,amount])=>
    `<div class="event"><small>${y} · ${label}</small><strong>${cash(amount)}</strong></div>`).join(""));
  const rows=[["Original purchase",initial,"#829ff8"],["Improvements",result.improvements,"#b294ee"],["Selling expenses",result.costs,"#ffb477"]];
  const loss=result.residual<0;
  if(!loss) rows.push(["Seller balance",result.residual,"#57e5bd"]);
  const total=value+Math.max(0,-result.residual);
  let y0=36,y1=6;
  const channels=rows.filter(r=>r[1]>0).map(([name,amount,color],i)=>{
    const h=amount/total*158;
    const from=y0,to=y1;y0+=h;y1+=h+20;
    return `<g fill="${color}"><path fill-opacity=".43" d="M24 ${from}C160 ${from} 168 ${to} 306 ${to}v${h}C168 ${to+h} 160 ${from+h} 24 ${from+h}Z"/>
      <rect x="306" y="${to}" width="8" height="${h}"/>
      <text x="328" y="${to+h/2+4}">${name}</text></g>`;
  }).join("");
  set("sankey",`<div class="source"><small>Resale price</small><strong>${cash(value)}</strong>${loss?`<p class="orange">+ ${cash(-result.residual)} shortfall</p>`:""}</div>
    <svg viewBox="0 0 470 230" aria-hidden="true"><rect x="16" y="36" width="8" height="${158*value/total}" fill="#95b2d7"/>
    <rect x="16" y="${36+158*value/total}" width="8" height="${158*Math.max(0,-result.residual)/total}" fill="#ff9177"/>${channels}</svg>`);
  if(loss) rows.push(["Seller shortfall",result.residual,"#ff9177"]);
  set("flowLegend",rows.map(([label,amount,c])=>rule(`<b class="dot" style="background:${c}"></b>${label}`,cash(amount))).join("")+
    '<p class="hint">Balance excludes rental income, financing and holding costs. It cannot measure speculation.</p>');
}
let activeGroup, cohortRows;
function records() {
  const area=$("cohort").value;
  cohortRows=groups.filter(r=>r[0]===area);
  if(!cohortRows.some(r=>r[1]===activeGroup))activeGroup=2008;
  const us=area!=="Belo Horizonte";
  const max=Math.max(...cohortRows.map(r=>Math.abs(r[8])));
  const row=cohortRows.find(r=>r[1]===activeGroup);
  set("cohortInfo",`Median change above or below inflation for matched ${us?"houses":"apartments"} built through 2000. Choose a first purchase year to inspect the records.`);
  set("bars",cohortRows.map(r=>`<button data-y="${r[1]}" aria-label="${r[1]}, ${pct(r[8])}" aria-pressed="${r===row}">
    <i class="${r[8]<0?"down":""}" style="height:${Math.abs(r[8])/max*46}%"></i></button>`).join(""));
  set("years",cohortRows.map((r,i)=>`<span>${i%4===0||r===row||i===cohortRows.length-1?r[1]:""}</span>`).join(""));
  set("facts",stat("Bought "+activeGroup,pct(row[8]),row[8]<0?"orange":"green")+stat("Matched homes",fmt(row[2]))+stat("Beat inflation",fmt(row[3]))+stat("Median gap",money(row[7],us)));
  set("records",cohortRows.map(r=>`<tr class="${r===row?"picked":""}"><td><button data-y="${r[1]}">${r[1]}</button></td>
    <td>${r[2]}</td><td>${r[3]}</td>${r.slice(4,7).map(n=>"<td>"+money(n,us)+"</td>").join("")}<td class="${r[8]<0?"orange":"green"}">${pct(r[8])}</td></tr>`).join(""));
  all("[data-y]").forEach(b=>b.onclick=()=>{
    const id=b.closest("#bars")?"bars":"records";
    activeGroup=+b.dataset.y;records();
    document.querySelector("#"+id+' [data-y="'+activeGroup+'"]').focus({preventScroll:true});
  });
}
function initFile() {
  $("caseTab").onclick=()=>tab(false);
  $("dataTab").onclick=()=>tab(true);
  $("toData").onclick=()=>{tab(true);window.scrollTo(0,0)};
  $("tracePolicy").onclick=()=>{
    file={...defaultFile,policy:comparison[1].price};setupFile();tab(false);
  };
  $("ren").oninput=$("fees").oninput=updateFile;
  for(const area of new Set(groups.map(r=>r[0]))) $("cohort").add(new Option(area));
  $("cohort").onchange=records;
  $("download").onclick=()=>{
    const text=["area,first_year,pairs,above_inflation,median_first,median_inflation_only,median_resale_2025,median_gap,median_real_change_pct",...cohortRows.map(r=>r.join(","))].join("\n");
    const link=document.createElement("a");
    link.href=URL.createObjectURL(new Blob([text],{type:"text/csv"}));
    link.download=$("cohort").value+"-resales-2025.csv";link.click();
    setTimeout(()=>URL.revokeObjectURL(link.href),1000);
  };
  tab(false);setupFile();records();
}
function route() {
  const views=["observatory","parallel","investigation"];
  let view=location.hash.slice(1);
  if(!views.includes(view))view=views[0];
  stop();
  for(const id of views) $(id).hidden=id!==view;
  all("nav a").forEach(a=>a.setAttribute("aria-current",a.hash==="#"+view?"page":"false"));
  if(view==="observatory")redraw();
  window.scrollTo(0,0);
}
all("[data-help]").forEach(button=>button.onclick=()=>{
  const index=["observatory","parallel","investigation"].findIndex(id=>!$(id).hidden);
  all("details").forEach((d,i)=>d.open=i===index);
  $("research").showModal();
  $("research").scrollTop=0;
});
window.addEventListener("hashchange",route);
initMap();initSimulation();initFile();route();
new ResizeObserver(replayView).observe($("replayPlot"));
