import {one,amount} from './locale.ts';
import {t} from './i18n/index.ts';
import {setup,headerMenus} from './interface.ts';
import {showArticle} from './articles.ts';
import {scenarios} from './scenarios.ts';
import {Atlas} from './map.ts';
import evidence from './data/evidence.json';
import {loadProfile} from './profiles.ts';
import {publishable,housingTypes,homeCost,money,buildingRecords,parseView,bands,tone,key,first,timelineStart,gap,localRecord,nearestRoof,inside,findMarkets,marketName as nameOf,pct,ratio,homeSize,studySites,lastYear} from './model.ts';
import rawMarkets from './data/markets.json';
import {cities as localCities,cityData,cityOf,cityAt,cityOfLink,type City,type CityData,type CityId} from './cities.ts';
import {icons} from './icons.ts';
import {$,need,query} from './dom.ts';
import type {Page} from './articles.ts';
import type {Catalog,AtlasEvents,AtlasState} from './map.ts';
import type {AreaRecord,Camera,LngLat,MarketRecord,PlaceRecord,Segment,RoofRecord} from './types.ts';

setup();
const icon=(name:string)=>`<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${icons[name]}</svg>`;
document.querySelectorAll<HTMLElement>('[data-icon]').forEach(n=>n.outerHTML=icon(need(n.dataset.icon,'icon name')));
const reduce=matchMedia('(prefers-reduced-motion: reduce)');
const records=rawMarkets.map(publishable);
const types=new Map<string,AreaRecord[]>();
const areas:AreaRecord[]=[];
const countries=records.filter(r=>r.kind==='country');
const cities=records.filter(r=>r.kind!=='country');
const all:MarketRecord[]=[...records];
const byId=new Map<string,MarketRecord>(all.map(r=>[r.id,r]));
const roofs:RoofRecord[]=[];
const isRoof=()=>chosen.kind==='roof';
const isLocal=()=>isRoof()||chosen.kind==='area';
const dimensions=(r:MarketRecord,size:number)=>amount(size)+' '+(r.country==='BR'?'m²':t.homes.squareFeet);
const sp=need(byId.get('br-São Paulo'),'São Paulo'), ny=need(cities.find(r=>r.name==='New York, NY'),'New York');
const catalog:Catalog={all,countries,cities,areas,byId,roofs};
const brazil=need(byId.get('BR'),'BR'),unitedStates=need(byId.get('US'),'US');
const localMarkets=localCities.map(c=>need(byId.get(c.market),c.market));
let pinheiros:AreaRecord|undefined,parkSlope:AreaRecord|undefined;
let homeSP:RoofRecord,homeNY:RoofRecord|undefined;
function addCity(city:City,{areas:rows,history,study}:CityData){
  const added=rows.map(r=>housingTypes(localRecord(r,history),evidence.apartments));
  for(const choices of added){
    types.set(need(choices[0].areaId??choices[0].id,'area'),choices);
    areas.push(choices[0]);
    all.push(choices[0]);
    for(const r of choices)byId.set(r.id,r);
  }
  if(study){
    const built=buildingRecords(study.name,study.study,byId).map(publishable);
    roofs.push(...built);
    for(const r of built)byId.set(r.id,r);
    const {at}=studySites[study.name];
    const site=need(areas.find(r=>inside(at,r)),study.name);
    const home=nearestRoof(roofs,site,at);
    if(city.id==='sp'){pinheiros=site;homeSP=home}
    else{parkSlope=site;homeNY=home}
  }
  for(const view of [left,right]){
    view?.areasChanged();
    view?.dates();
  }
}
const opening=new Map<CityId,Promise<void>>();
const opened=new Set<CityId>();
function openCity(city:City){
  let pending=opening.get(city.id);
  if(!pending){
    opening.set(city.id,pending=cityData(city).then(data=>{
      addCity(city,data);
      opened.add(city.id);
    }));
    pending.catch(error=>{
      opening.delete(city.id);
      events.error(error);
    });
  }
  return pending;
}
const allOpened=()=>opened.size===localCities.length;
const openAll=()=>Promise.all(localCities.map(openCity));
let chosen:MarketRecord=brazil,year=lastYear,base=first(brazil),comparison=false,policy=0;
let left:Atlas|null=null,right:Atlas|null=null,syncing=false,animation=0,playing=false;
let noticeTimer:ReturnType<typeof setTimeout>|undefined;
function placeType(r:MarketRecord){
  if(r.kind!=='area')return r.kind==='country'?t.places.country:r.kind==='metro'?t.places.metro:t.places.city;
  const city=need(cityOf(r),r.id);
  return (city.id==='sp'?t.places.district:t.places.neighborhood)+' · '+nameOf(need(byId.get(city.market),city.market)).split(', ')[0];
}
const camera=(m:Atlas['map']):Camera=>({center:m.getCenter().toArray(),bearing:m.getBearing(),pitch:m.getPitch(),zoom:m.getZoom()});
const state=(simulation:number|null):AtlasState=>({chosen,base,year,simulation,comparing:comparison});
const span=([a,b]:string[])=>a===b?a:t.panel.range(a,b);
const range=(a:number,b:number)=>Array.from({length:b-a+1},(_,i)=>a+i);
const options=(years:number[])=>years.map(y=>'<option>'+y+'</option>').join('');
$('bands').innerHTML=bands.map(([,color,label])=>`<span style="--color:${color}">${label}</span>`).join('');
for(const [index,{id,flag}] of scenarios.entries()){
  const button=document.createElement('button');
  const label=button.appendChild(document.createElement('span'));
  label.textContent=t.scenarios[id].title;
  if(id!=='inflation'){
    const country=t.scenarios[id].country,mark=button.appendChild(document.createElement('i'));
    mark.textContent=flag;
    mark.dataset.country=country;
    mark.setAttribute('role','img');
    mark.setAttribute('aria-label',country);
  }
  button.onclick=()=>{stop();policy=index;update()};
  $('policy').append(button);
}

function notify(message:string,delay=4500){
  clearTimeout(noticeTimer);
  $('notice').textContent=message;
  $('notice').hidden=false;
  noticeTimer=setTimeout(()=>$('notice').hidden=true,delay);
}
let errorShown=false;
let settledZoom=0;
const events:AtlasEvents={
  syncing:()=>syncing,
  error(error){
    console.warn(error);
    if(!errorShown)notify(t.map.partialLoad);
    errorShown=true;
  },
  move(view){
    if(syncing)return;
    const other=view===left?right:left;
    $('tilt').textContent=view.map.getPitch()>15?'2D':'3D';
    query<SVGElement>('svg',$('north')).style.transform='rotate('+(-view.map.getBearing())+'deg)';
    if(other){
      syncing=true;
      try{other.map.jumpTo(camera(view.map))}finally{syncing=false}
    }
  },
  end(view,arrival){
    if(syncing)return;
    const other=view===left?right:left;
    other?.paint();
    other?.dates();
    const m=view.map,pos=m.getCenter();
    openNear(m.getZoom(),[pos.lng,pos.lat]);
    // Resizing and panning also end a move, without bringing the user any closer.
    const zoomedIn=settledZoom<14&&m.getZoom()>=14;
    settledZoom=m.getZoom();
    if(chosen.kind==='roof'&&m.getZoom()<14)select(chosen.parent,true);
    else if(!arrival&&zoomedIn&&(chosen===pinheiros||chosen===parkSlope)){
      const roof=nearestRoof(roofs,chosen,[pos.lng,pos.lat]);
      if(roof&&m.getBounds().contains(roof.at))select(roof,true);
    }
  },
  choose(record,stay){
    if(stay&&chosen.kind==='roof'&&record===chosen.parent&&left&&left.map.getZoom()>=14)return;
    // From a city overview, a neighborhood click goes down to its buildings.
    const enter=record.kind==='area'&&left!==null&&left.map.getZoom()<(cityOf(record)?.buildings?14:12);
    if(record.kind==='roof'){
      select(record,true);
      orbit(record);
      return;
    }
    if(record===chosen)focus(record);
    else{
      select(record,stay||enter);
      if(enter)focus(record);
    }
  },
  blank(zoom){
    notify(zoom>=14?t.map.noEstimate:t.panel.noData);
  }
};

function openNear(zoom:number,at:LngLat){
  const city=zoom>=8?cityAt(at,.4):undefined;
  if(city)openCity(city);
}
function fly(center:LngLat,zoom:number,pitch=0,bearing=0){
  if(!left)return;
  const m=left.map;
  m.stop();
  const far=Math.abs(m.getCenter().lat-center[1])>18||Math.abs(m.getCenter().lng-center[0])>20;
  const dest={center,zoom,pitch,bearing,duration:reduce.matches?0:Math.min(1550,520+115*Math.abs(zoom-m.getZoom()))};
  // Flights started by the app keep the selection they were started for.
  const data={arrival:true};
  if(far){
    m.jumpTo(dest,data);
    if(!reduce.matches)for(const view of [left,right])view?.node.animate([{opacity:.15},{opacity:1}],{duration:420});
  }else if(Math.abs(m.getZoom()-zoom)>3)m.flyTo(dest,data);
  else m.easeTo(dest,data);
}
// Closes in on a building, turns part of the way around it and stops.
function orbit(roof:RoofRecord){
  if(!left)return;
  const m=left.map,bearing=m.getBearing(),zoom=17.4;
  const turn=(e:object)=>{
    if(!('arrival' in e))return;
    m.off('moveend',turn);
    // A gesture or another flight that cut this one short keeps the camera.
    if(chosen===roof&&Math.abs(m.getZoom()-zoom)<.05&&!reduce.matches)
      m.easeTo({bearing:bearing+45,duration:9000,easing:t=>1-(1-t)**2},{arrival:true});
  };
  // Listen only after the flight starts: starting it ends any turn in progress.
  fly(roof.at,zoom,shortPane()?roofPitch:58,bearing);
  m.on('moveend',turn);
}
// A steep angle can put the entire roof above a short split-screen pane.
const shortPane=()=>left!==null&&left.node.clientHeight<180;
const roofPitch=20;
function fitRoofOnResize(view:Atlas){
  let previousPitch:number|null=null;
  new ResizeObserver(()=>{
    const m=view.map;
    if(shortPane()&&isRoof()&&m.getPitch()>roofPitch){
      previousPitch=m.getPitch();
      m.setPitch(roofPitch);
    }else if(!shortPane()&&previousPitch!=null){
      if(isRoof()&&m.getPitch()===roofPitch)m.setPitch(previousPitch);
      previousPitch=null;
    }
  }).observe(view.node);
}
function target(r:MarketRecord,node:HTMLElement):[center:LngLat,zoom:number,pitch?:number,bearing?:number]{
  if(r.kind==='country'){
    const br=r.id==='BR';
    const fit=Math.min(node.clientWidth/(br?52:68),node.clientHeight/(br?54:46));
    return [br?[-54,-15]:[-97,38],Math.max(1.8,Math.min(4,Math.log2(fit*360/512)))];
  }
  if(r.kind==='roof')return [r.at,16.5,shortPane()?roofPitch:51,-12];
  if(r.kind==='area')return cityOf(r)?.buildings?[r.at,15,50]:[r.at,13.4,0];
  return [r.at,10.7,14];
}
function focus(r:MarketRecord){if(left)fly(...target(r,left.node))}
function breadcrumbs(){
  const links:MarketRecord[]=[];
  if(chosen.kind!=='country')links.push(chosen.country==='BR'?brazil:unitedStates);
  const local=isLocal()?cityOf(chosen):undefined;
  if(local)links.push(need(byId.get(local.market),local.market));
  if(chosen.kind==='roof')links.push(chosen.parent);
  $('crumbs').replaceChildren();
  for(const r of links){
    const button=document.createElement('button');
    button.textContent=nameOf(r);
    button.onclick=()=>select(r);
    $('crumbs').append(button);
  }
  $('crumbs').hidden=!links.length;
}
function select(record:MarketRecord,stay=false){
  stop();
  $('notice').hidden=true;
  chosen=record;
  const city=cityOf(record);
  if(city)openCity(city);
  if(comparison&&!first(record))compare(false);
  base=timelineStart(record);
  const latest=+(Object.keys(record.values).at(-1)??0);
  if(year<base||(latest&&!record.values[year]))year=latest||lastYear;
  update();
  closeSearch();
  $('search').blur();
  if(!stay)focus(record);
}
function openSP(){year=lastYear;select(homeSP)}

function lineChart(items:MarketRecord[],start:number,end:number,cursor=false){
  const points=items.map(r=>range(start,end).map(y=>ratio(r,start,y)));
  const values=points.flat().filter(x=>x!=null);
  const low=Math.min(...values,1),high=Math.max(...values,1);
  const x=(i:number)=>42+i*270/Math.max(1,end-start),y=(n:number)=>84-(n-low)*72/(high-low||1);
  const ticks=[...new Set([low,1,high])].filter(n=>n===1||Math.abs(y(n)-y(1))>14);
  const guides=ticks.map(n=>`<text x="35" y="${y(n)+4}" text-anchor="end">${amount(n*100)}</text>
    <path d="M42 ${y(n)}H312" stroke="#91a6b7" stroke-dasharray="4 4" opacity="${n===1?.75:.3}"/>`).join('');
  const paths=points.map((series,j)=>{
    let d='';
    series.forEach((n,i)=>{if(n!=null)d+=(!i||!series[i-1]?'M':'L')+x(i)+' '+y(n)});
    const color=j?'#ad4c24':'currentColor';
    const dots=series.map((n,i)=>n===null?'':`<circle cx="${x(i)}" cy="${y(n)}" r="${series.length>12?1.6:3}" fill="${color}"><title>${start+i} · ${one(100*n)}</title></circle>`);
    return `<path d="${d}" fill="none" stroke="${color}" stroke-linejoin="round" stroke-width="2.7"/>${dots.join('')}`;
  });
  return `<svg viewBox="0 0 322 113" role="img" aria-label="${t.map.chartLabel(start,end)}">
    ${guides}${paths.join('')}${cursor?'<path id="cursor" d="M0 5V89" stroke="currentColor" opacity=".6" stroke-dasharray="2 3"/>':''}<text x="42" y="108">${start}</text><text x="312" y="108" text-anchor="end">${end}</text></svg>`;
}
function numbers(){
  const end=Math.round(year);
  const rate=gap(chosen,base,year);
  const cost=homeCost(chosen,base,year);
  const local=cityOf(chosen);
  const regional=local?.market===chosen.id&&year<local.from;
  query('span',$('variation')).textContent=regional?t.panel.marketIndexSince:t.panel.realChangeSince;
  const cash=(n:number)=>money(chosen,n);
  $('breakdown').hidden=!cost;
  $('prices').hidden=$('salary').hidden=!cost;
  $('priceLabel').textContent=t.panel.priceIn(end);
  $('total').textContent=cost?cash(cost.price):'';
  $('benchmark').textContent=cost?cash(cost.benchmark):'';
  query('b',$('salary')).textContent=cost?cash(cost.salary):'';
  $('rate').textContent=rate==null?t.panel.noData:one(Math.abs(rate))+'%';
  $('metric').style.setProperty('--tone',tone(rate));
  $('period').textContent=rate==null?'':Math.abs(rate)<.05?t.panel.inLineWithInflation:
    rate>0?t.panel.aboveInflation:t.panel.belowInflation;
  if(comparison){
    const index=ratio(chosen,base,year);
    const sides=([0,1] as const).map(side=>({index:ratio(chosen,base,year,policy,side),cost:homeCost(chosen,base,year,policy,side)}));
    // The price tags carry these figures; the panel only stands in for a missing map.
    $('outcome').hidden=!index||left!==null;
    query('h3',$('outcome')).textContent=cost?t.home.monthlyIncome:t.panel.incomeIndex;
    $('original').textContent=cost?cash(cost.salary):index?one(100*index):'';
    $('alternative').textContent=span(sides.map(s=>s.cost?cash(s.cost.salary):s.index?one(100*s.index):''));
    $('priceRange').hidden=!cost;
    if(cost){
      $('priceBefore').textContent=cash(cost.price);
      $('priceAfter').textContent=span(sides.map(s=>s.cost?cash(s.cost.price):''));
    }
  }
  document.getElementById('cursor')?.setAttribute('transform','translate('+(42+270*(year-base)/Math.max(1,lastYear-base))+' 0)');
  $('year',HTMLSelectElement).value=String(end);
  for(const b of $('ticks').children)b.setAttribute('aria-pressed',String(Number(b.textContent)===end));
  $('ticks').style.setProperty('--progress',100*(year-base)/Math.max(1,lastYear-base)+'%');
  left?.set(state(null));
  right?.set(state(policy));
}
function update(){
  breadcrumbs();
  $('place').textContent=nameOf(chosen);
  const available=Boolean(first(chosen));
  const size=homeSize(chosen);
  $('property').classList.toggle('building',isRoof()&&available);
  const choices=(chosen.kind==='area'&&chosen.areaId?types.get(chosen.areaId):undefined)??[];
  const segment=(r:{segment?:Segment})=>t.homes[r.segment??'house'];
  $('segments').replaceChildren();
  $('segments').hidden=choices.length<2;
  if(choices.length>1)for(const r of choices){
    const button=document.createElement('button');
    button.textContent=segment(r);
    button.setAttribute('aria-pressed',String(r===chosen));
    button.onclick=()=>select(r,true);
    $('segments').append(button);
  }
  const construction=chosen.kind==='roof'&&chosen.shortNew?' · '+t.panel.builtIn(chosen.built):'';
  $('example').textContent=!available?t.panel.noHistory:chosen.kind==='area'&&chosen.segment?segment(chosen)+' · '+t.panel.medianSale:
    isRoof()?dimensions(chosen,size)+construction:chosen.kind==='area'||chosen.kind==='city'?
    t.panel.example+' · '+dimensions(chosen,size):t.panel.indexOnly;
  $('total').title=isRoof()?t.panel.basedOnNearbySales:'';
  const valued=chosen.kind==='area'?cityOf(chosen):undefined;
  $('valueType').hidden=!valued||valued.buildings;
  $('valueType').textContent=!valued||valued.buildings?'':t.values[valued.value]+(valued.apartmentProxy?' · '+t.values.apartmentProxy:'');
  $('variation').hidden=!available;
  $('base').textContent=available?String(base):'';
  $('chart').hidden=!available;
  $('year').innerHTML=options(range(base,lastYear));
  const ticks=range(base,lastYear);
  const skip=Math.ceil(ticks.length/($('timeline').clientWidth<560?5:9));
  $('ticks').innerHTML=ticks.map((y,i)=>i%skip===0&&lastYear-y>=skip*.7||y===lastYear?
    `<button style="left:${100*i/Math.max(1,lastYear-base)}%">${y}</button>`:'').join('');
  $('chart').innerHTML=available?lineChart([chosen],base,lastYear,true):'';
  query('h2',$('settings')).textContent=t.home.whatIfSince(base);
  $('play').setAttribute('aria-disabled',String(comparison));
  $('play').title=comparison?t.map.playLocked:'';
  const scenario=scenarios[policy],source=$('source',HTMLAnchorElement);
  $('rule').textContent=available?t.scenarios[scenario.id].summary:t.panel.noData;
  const citation=scenario.references?.[0];
  source.hidden=!available||!citation;
  source.href=citation?.[1]??'';
  source.textContent=(citation?.[0]??'')+' ↗';
  [...$('policy').children].forEach((el,i)=>el.setAttribute('aria-pressed',String(i===policy)));
  $('what',HTMLButtonElement).disabled=!available;
  $('play',HTMLButtonElement).disabled=$('year',HTMLSelectElement).disabled=!available;
  $('ticks').hidden=!available;
  numbers();
}
function stop(){
  cancelAnimationFrame(animation);
  playing=false;
  year=Math.round(year);
  $('play').innerHTML=icon('play');
  $('play').setAttribute('aria-label',t.map.play);
}
function animate(to:number,play=false){
  stop();
  playing=play;
  if(play){
    if(year>=lastYear)year=base;
    $('play').innerHTML=icon('pause');
    $('play').setAttribute('aria-label',t.map.pause);
    numbers();
  }
  const start=performance.now(),from=year;
  const duration=play?(to-from)*(base>=2023?2250:930):reduce.matches?0:Math.min(1400,420+90*Math.abs(to-year));
  let last=0;
  function frame(now:number){
    const progress=duration?Math.max(0,Math.min(1,(now-start)/duration)):1;
    if(progress>=1){year=to;stop();update();return}
    animation=requestAnimationFrame(frame);
    if(now-last<15)return;
    last=now;
    const next=from+(to-from)*(play?progress:progress*progress*(3-2*progress));
    const value=reduce.matches?Math.floor(next):next;
    if(year!==value||now-start<35){year=value;numbers()}
  }
  animation=requestAnimationFrame(frame);
}
function compare(enabled:boolean){
  if(comparison===enabled)return;
  stop();
  const switchView=()=>{
    if(comparison===enabled)return;
    comparison=enabled;
    $('layout').classList.toggle('compare',enabled);
    $('overview').hidden=$('intro').hidden=enabled;
    $('settings').hidden=$('back').hidden=!enabled;
    $('after').hidden=!enabled||!left;
    query('aside').scrollTop=0;
    if(enabled&&left&&!right){
      const pos=camera(left.map);
      left.map.stop();
      left.map.resize();
      try{
        right=new Atlas($('after'),catalog,events,pos);
      }catch(error){
        $('after').hidden=true;
        left.map.resize();
        events.error(error);
      }
    }else{
      right?.destroy();right=null;
      left?.map.resize();
    }
    update();
    (enabled?query<HTMLElement>(':nth-child('+(policy+1)+')',$('policy')):$('what')).focus({preventScroll:true});
  };
  if(!document.startViewTransition||reduce.matches)return switchView();
  // A second navigation can supersede the animation after the DOM has changed.
  const transition=document.startViewTransition(switchView);
  transition.ready.catch(error=>{
    if(error.name!=='AbortError')throw error;
  });
}
let placeRequest:Promise<void>|undefined;
let places:PlaceRecord[]|undefined;
function loadPlaces(){
  return placeRequest??=import('./data/places.json').then(({default:rows})=>{
    places=rows.map(([code,name,x,y])=>{
      const r:PlaceRecord={id:'place-'+code,name,country:code.startsWith('BR')?'BR':'US',kind:'place',at:[x,y],values:{},search:key(name)};
      byId.set(r.id,r);
      return r;
    });
    if(!$('results').hidden&&document.activeElement===$('search'))search();
  }).catch(events.error);
}
function closeSearch(){
  $('results').hidden=true;
  $('search').setAttribute('aria-expanded','false');
}
function search(){
  const q=$('search',HTMLInputElement).value.trim();
  const featured=[brazil,sp,pinheiros,...localMarkets.filter(r=>r!==sp&&r.country==='BR'),unitedStates,ny,parkSlope,...localMarkets.filter(r=>r!==ny&&r.country==='US')].filter(r=>r!==undefined);
  const list=q?findMarkets(all,q):chosen.kind==='country'?
    cities.filter(r=>r.country===chosen.id).sort((a,b)=>a.name.localeCompare(b.name)):featured;
  $('results').replaceChildren();
  $('results').scrollTop=0;
  if(!places)loadPlaces();
  if(!allOpened())openAll().then(()=>{
    if(!$('results').hidden&&document.activeElement===$('search'))search();
  }).catch(events.error);
  if(q.length>1&&places){
    const name=key(q);
    const extra=places.filter(r=>r.search.startsWith(name)).slice(0,24);
    list.push(...extra);
  }
  const matches=list.map(r=>({r,change:gap(r,first(r),lastYear)}));
  let separated=false;
  for(const {r,change} of matches.sort((a,b)=>Number(a.change===null)-Number(b.change===null))){
    if(change===null&&!separated){
      const divider=document.createElement('small');
      divider.textContent=t.panel.noData;
      $('results').append(divider);
      separated=true;
    }
    const b=document.createElement('button');
    b.innerHTML='<span></span><small></small><b></b>';
    query('span',b).textContent=nameOf(r);
    query('small',b).textContent=placeType(r);
    if(change!==null){
      query('b',b).textContent=pct(change);
      b.style.setProperty('--tone',tone(change));
    }
    b.onclick=()=>{
      $('search',HTMLInputElement).value='';
      year=lastYear;
      select(r===pinheiros?homeSP:r===parkSlope&&homeNY?homeNY:r);
    };
    $('results').append(b);
  }
  if(!list.length)$('results').textContent=t.map.noMatches;
  $('results').hidden=false;
  $('search').setAttribute('aria-expanded','true');
}
$('search').onfocus=$('search').oninput=search;
$('searchBox').onkeydown=e=>{
  const buttons=[...$('results').querySelectorAll('button')];
  const i=buttons.findIndex(button=>button===document.activeElement);
  if(e.key==='Enter'&&i<0){
    e.preventDefault();
    if(allOpened())buttons[0]?.click();
    else openAll().then(()=>{
      search();
      $('results').querySelector('button')?.click();
    }).catch(events.error);
  }
  if(['ArrowDown','ArrowUp'].includes(e.key)){
    e.preventDefault();
    const next=e.key==='ArrowDown'?i+1:i<0?buttons.length-1:i-1;
    if(next<0||next===buttons.length)$('search').focus();
    else buttons[next]?.focus();
  }
};
$('search').onclick=()=>{if($('results').hidden)search()};
const leftSearch=(e:Event)=>{if(!(e.target instanceof Node&&$('searchBox').contains(e.target)))closeSearch()};
document.addEventListener('focusin',leftSearch);
document.addEventListener('pointerdown',leftSearch);
document.addEventListener('keydown',e=>{
  if(document.querySelector('dialog[open],:popover-open'))return;
  if(e.key==='/'&&document.activeElement!==$('search')){e.preventDefault();$('search').focus()}
  if(e.key==='Escape'){
    if(!$('results').hidden){closeSearch();$('search').blur()}
    else if(comparison)compare(false);
  }
});
$('brand').onclick=openSP;
$('tilt').onclick=()=>{
  if(!left)return;
  const m=left.map;
  fly(m.getCenter().toArray(),Math.max(m.getZoom(),m.getZoom()<8?4:15.4),m.getPitch()>15?0:54,m.getBearing());
};
$('north').onclick=()=>left?.map.resetNorth();
$('plus').onclick=()=>left?.map.zoomIn();
$('minus').onclick=()=>left?.map.zoomOut();
$('play').onclick=()=>{if(comparison)return;if(playing){stop();update()}else animate(lastYear,true)};
$('ticks').onclick=e=>{if(e.target instanceof HTMLButtonElement)animate(Number(e.target.textContent))};
$('year').onchange=()=>animate(Number($('year',HTMLSelectElement).value));
$('what').onclick=()=>compare(true);
$('back').onclick=()=>compare(false);
function article(section:Page){
  stop();
  numbers();
  showArticle(section,{sp,ny,lineChart,chosen,base,year,evidence,simulate:index=>{
    if(!first(chosen))return notify(t.panel.noData);
    policy=index;
    if(comparison)update();
    else compare(true);
  }});
}
$('breakdown').textContent=t.breakdown.title+' ↗';
$('breakdown').onclick=()=>article('breakdown');
$('mission').onclick=()=>article('mission');
$('read').onclick=()=>article('problem');
$('learn').onclick=()=>article(`policy-${policy}`);
function currentURL(){
  const m=left?.map,pos=m?.getCenter().wrap();
  const view=(m&&pos?[pos.lng,pos.lat,m.getZoom(),m.getPitch(),m.getBearing()]:[...chosen.at,10,0,0]).map(n=>n.toFixed(5)).join(',');
  const params=new URLSearchParams({market:chosen.id,to:String(Math.round(year)),view});
  if(comparison)params.set('scenario',String(policy));
  const url=new URL(location.href);
  url.hash=params.toString();
  return url;
}
headerMenus(language=>{
  const url=currentURL();
  url.searchParams.set('lang',language);
  location.assign(url.href);
},()=>{
  stop();
  numbers();
  const url=currentURL();
  history.replaceState(null,'',url);
  return url;
});
async function start(){
  const id=new URLSearchParams(location.hash.slice(1)).get('market');
  if(id?.startsWith('place-'))await loadPlaces();
  const linked=id?cityOfLink(id):undefined;
  await Promise.all([localCities[0],...linked?[linked]:[]].map(openCity));
  chosen=homeSP;
  base=first(homeSP);
  if(id?.startsWith('roof-')&&!byId.has(id)){
    const roof=await loadProfile(id,byId).catch((error:unknown)=>{events.error(error);return null});
    if(roof)byId.set(id,roof);
    else notify(t.panel.noData);
  }
  const shared=parseView(location.hash,byId);
  if(shared){
    chosen=shared.record;
    base=shared.base;
    year=shared.year;
  }
  try{
    left=new Atlas($('before'),catalog,events,shared?.camera||{center:homeSP.at,zoom:16.5,pitch:51,bearing:-12});
    fitRoofOnResize(left);
    events.move(left);
    openNear(left.map.getZoom(),left.map.getCenter().toArray());
  }catch(error){
    console.warn(error);
    $('fallback').hidden=false;
    $('tools').hidden=true;
  }
  if(shared?.simulation!=null){
    policy=shared.simulation;
    compare(true);
  }
  update();
  new ResizeObserver(()=>{if(!playing)update()}).observe($('timeline'));
}
start();
