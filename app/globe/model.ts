import {amount,one} from './locale.ts';
import {t} from './i18n/index.ts';
import {need} from './dom.ts';
import {scenarios,bounds} from './scenarios.ts';
import {cityOf} from './cities.ts';
import type {Apartments,ApartmentSample,AreaRecord,AreaSample,AreaSamples,AreaSource,Bbox,BrazilEvidence,Country,HomeCost,
  LngLat,Loan,MarketRecord,Polygon,ProfileRow,Ring,RoofRecord,Segment,SharedView,Study,YearValues} from './types.ts';

export const lastYear=2026;
export const firstYear:Record<Country,number>={BR:2006,US:2010};
export const studySites:Record<'pinheiros'|'brooklyn',{at:LngLat;width:number;height:number}>={
  pinheiros:{at:[-46.688,-23.566],width:.0098,height:.0091},
  brooklyn:{at:[-73.9795,40.6715],width:.0074,height:.0056}
};

type Series={values:YearValues};
type Located={at:LngLat};

export const bands:[min:number,color:string,label:string][] = [
  [-Infinity,'#32c68d','≤ 0%'], [0,'#a4cd68','0–30%'], [30,'#f1c45e','30–60%'],
  [60,'#ff8946','60–80%'], [80,'#f45138','80–120%'], [120,'#d12c30','120–150%'],
  [150,'#92152a','150%+']
];
export const unknown = '#384b61';
export function tone(rate:number|null|undefined) {
  if (rate==null || !Number.isFinite(rate)) return unknown;
  return need(bands.findLast(([min])=>min===-Infinity || (rate>0 && rate>=min)),'band')[1];
}
function mixColor(start:string,end:string,t:number) {
  if (start===end || t===0) return start;
  const rgb = [1,3,5].map(i=>{
    const a=parseInt(start.slice(i,i+2),16), b=parseInt(end.slice(i,i+2),16);
    return Math.round(a+(b-a)*t);
  });
  return 'rgb('+rgb.join(',')+')';
}
export const pct = (n:number|null|undefined) => n==null?t.panel.noData:(n>=.05?'+':n<=-.05?'−':'')+one(Math.abs(n))+'%';
export const key = (s:string)=>s.normalize('NFD').replace(/[\u0300-\u036f]/g,'').toLowerCase();
const starts=new WeakMap<Series,number>();
export function first(r:Series){
  let start=starts.get(r);
  if(start===undefined)starts.set(r,start=Number(Object.keys(r.values)[0]));
  return start;
}
// Empty neighborhoods still need a timeline for exploring nearby places.
export const timelineStart=(r:MarketRecord)=>first(r)||(cityOf(r)?.from??firstYear[r.country]);
export function valueAt(record:Series,year:number) {
  const a=record.values[Math.floor(year)], b=record.values[Math.ceil(year)];
  if (!a || !b) return null;
  return a+(b-a)*(year-Math.floor(year));
}
// side 0 is the low end of the policy range, 1 the high end, none the midpoint.
export function ratio(record:Series,base:number,year:number,simulation:number|null=null,side?:0|1) {
  const start=record.values[base], end=valueAt(record,year);
  if (!start || !end) return null;
  if (simulation===null) return end/start;
  const range=bounds(simulation,end/start,year-base);
  return side===undefined?(range[0]+range[1])/2:range[side];
}
export function gap(record:Series,base:number,year:number,simulation:number|null=null,side?:0|1) {
  const factor=ratio(record,base,year,simulation,side);
  return factor===null?null:(factor-1)*100;
}
export function colorAt(record:Series,base:number,year:number,simulation:number|null=null) {
  const lo=Math.floor(year);
  const c=tone(gap(record,base,lo,simulation));
  return lo===year?c:mixColor(c,tone(gap(record,base,lo+1,simulation)),year-lo);
}
function inRing(x:number,y:number,ring:Ring) {
  let hit=false;
  for(let i=0,j=ring.length-1;i<ring.length;j=i++){
    const [u,v]=ring[i], [s,t]=ring[j];
    if ((v>y)!==(t>y) && x<(s-u)*(y-v)/(t-v)+u) hit=!hit;
  }
  return hit;
}
export function inside([x,y]:LngLat,area:{bbox:Bbox;polygons:Polygon[]}) {
  const [west,south,east,north]=area.bbox;
  if(x<west||x>east||y<south||y>north)return false;
  return area.polygons.some(rings=>{
    if(!inRing(x,y,rings[0]))return false;
    for(let i=1;i<rings.length;i++)if(inRing(x,y,rings[i]))return false;
    return true;
  });
}

const firstColumn=(rows:Record<string,readonly [number,...unknown[]]|AreaSample|ApartmentSample>):YearValues=>
  Object.fromEntries(Object.entries(rows).map(([y,[v]])=>[y,v]));
export function areaRecord<T extends AreaSource>(area:T):T&AreaRecord {
  const values=firstColumn(area.samples);
  return {...area,kind:'area',country:cityOf({id:area.id,kind:'area'})?.country??'BR',values};
}

export function unitPrice(record:{country:Country;segment?:Segment},value:number){
  if(record.segment)return money(record,value);
  return money(record,value)+'/'+(record.country==='US'?t.homes.squareFoot:'m²');
}

// Only public catalog references and camera coordinates belong in a shared link.
export function parseView(hash:string,byId:Map<string,MarketRecord>):SharedView|null {
  const p=new URLSearchParams(hash.slice(1));
  const record=byId.get(p.get('market')??'');
  if (!record) return null;
  const base=timelineStart(record),year=Number(p.get('to'));
  if(!Number.isInteger(year)||year<base||year>lastYear)return null;
  const simulation=p.has('scenario')?Number(p.get('scenario')):null;
  if(simulation!==null&&!scenarios[simulation])return null;
  const pos=(p.get('view')||'').split(',').map(Number);
  const limits=[[-180,180],[-85,85],[.1,18.5],[0,65],[-180,180]];
  if(pos.length!==limits.length||!pos.every((n,i)=>n>=limits[i][0]&&n<=limits[i][1]))return null;
  const [lng,lat,zoom,pitch,bearing]=pos;
  return {record,base,year,simulation:first(record)?simulation:null,camera:{center:[lng,lat],zoom,pitch,bearing}};
}

export function marketName(r:{id:string;kind:string;name:string}){
  if(r.id==='US')return t.places.unitedStates;
  if(r.id==='BR')return t.places.brazil;
  if(r.kind==='roof')return t.places.building(r.id.slice(r.id.lastIndexOf('-')+1));
  return r.name;
}

const aliases:Record<string,string>={sp:'sao paulo',rj:'rio de janeiro',bh:'belo horizonte',sf:'san francisco',la:'los angeles',nyc:'new york'};
const states=Object.fromEntries(('AL Alabama|AK Alaska|AZ Arizona|AR Arkansas|CA California|CO Colorado|CT Connecticut|DE Delaware|DC District of Columbia|FL Florida|GA Georgia|HI Hawaii|ID Idaho|IL Illinois|IN Indiana|IA Iowa|KS Kansas|KY Kentucky|LA Louisiana|ME Maine|MD Maryland|MA Massachusetts|MI Michigan|MN Minnesota|MS Mississippi|MO Missouri|MT Montana|NE Nebraska|NV Nevada|NH New Hampshire|NJ New Jersey|NM New Mexico|NY New York|NC North Carolina|ND North Dakota|OH Ohio|OK Oklahoma|OR Oregon|PA Pennsylvania|RI Rhode Island|SC South Carolina|SD South Dakota|TN Tennessee|TX Texas|UT Utah|VT Vermont|VA Virginia|WA Washington|WV West Virginia|WI Wisconsin|WY Wyoming')
  .split('|').map(s=>[s.slice(0,2),key(s.slice(3))]));
export function findMarkets(records:MarketRecord[],query:string){
  const raw=key(query.trim()).replace(/\b(?:nova|nueva) york\b/g,'new york');
  const q=Object.hasOwn(aliases,raw)?aliases[raw]:raw;
  const terms=q.split(/\s+/);
  const score=(r:MarketRecord)=>{
    const name=key(marketName(r));
    const alias=r.id==='US'?'usa us estados unidos united states america eua':r.id==='BR'?'brasil brazil br':'';
    const location=r.kind==='area'?cityOf(r)?.search??'':'';
    const state=r.kind==='metro'?states[r.name.slice(-2)]:'';
    const text=[name,key(('area' in r&&r.area)||''),key(r.id),location,alias,state].join(' ');
    if(!terms.every(word=>text.includes(word)))return -1;
    return (name===q||alias.split(' ').includes(q)?100:name.startsWith(q)?60:state===q?30:10)+
      (r.kind==='area'?0:20)+(r.values[lastYear]?1:0);
  };
  return records.map(r=>[r,score(r)] as const).filter(([,s])=>s>=0)
    .sort((a,b)=>b[1]-a[1]||a[0].name.localeCompare(b[0].name)).map(([r])=>r);
}

// Fixed November 2026 reference rates for the whole timeline. Principal and interest only.
export const loans:Record<Country,Loan>={
  BR:{annual:10.85,down:20},
  US:{annual:7.21,down:3}
};
export function mortgage(country:Country,price:number){
  const {down,annual}=loans[country];
  const monthly=country==='BR'?(1+annual/100)**(1/12)-1:annual/1200;
  const principal=price*(1-down/100);
  const payment=country==='BR'?principal*(1/360+monthly):principal*monthly/(1-(1+monthly)**-360);
  return {payment,salary:payment/.30};
}
export function homeCost(record:MarketRecord,base:number,year:number,simulation:number|null=null,side?:0|1):HomeCost|null{
  const relative=ratio(record,base,year,simulation,side);
  if(!relative||!['roof','area','city'].includes(record.kind))return null;
  const size=homeSize(record);
  // City entries use the latest listing level and the real index, including pre-Real years.
  const anchor=record.kind==='city'?need(record.prices,record.id)[lastYear]/record.values[lastYear]:1;
  if(!anchor)return null;
  const benchmark=record.values[base]*size*anchor;
  const price=simulation===null?need(valueAt(record,year),record.id)*size*anchor:benchmark*relative;
  return {size,benchmark,price,...mortgage(record.country,price)};
}
export const homeSize=(r:MarketRecord)=>('size' in r&&r.size)||(r.country==='BR'?60:2000);
export const money=(r:{country:Country},n:number,format=amount)=>(r.country==='BR'?'R$':'$')+format(n);
export const roofId=(name:string,index:string|number)=>'roof-'+name+'-'+index;
function areaById(byId:Map<string,MarketRecord>,id:string){
  const area=byId.get(id);
  return area?.kind==='area'?area:null;
}
export function buildingRecords(name:string,study:Study,byId:Map<string,MarketRecord>){
  return Object.entries(study.roofs).map(([i,row]):RoofRecord=>{
    const parent=need(areaById(byId,row.parent),row.parent);
    const values=firstColumn(row.series);
    return {...row,id:roofId(name,i),parent,kind:'roof',country:parent.country,name:parent.name,
      validation:study.validation,values};
  });
}

// The São Paulo archive spans the entire comparison. NYC adds earlier years only.
export function localRecord(area:AreaSource,history:Record<string,AreaSamples>){
  const prior=history[area.id];
  return areaRecord({...area,samples:area.id.startsWith('sp-')?prior:{...prior,...area.samples}});
}

export function nearestRoof(roofs:RoofRecord[],area:MarketRecord,[x,y]:LngLat){
  const start=first(area);
  const distance=(r:Located)=>(r.at[0]-x)**2+(r.at[1]-y)**2;
  return roofs.filter(r=>r.parent===area&&first(r)===start&&Object.keys(r.values).length===lastYear+1-start)
    .sort((a,b)=>distance(a)-distance(b))[0];
}

// Gate the full history once. Replaying the early years of an eligible
// series must not make the rest of its chart disappear.
export function publishable<T extends MarketRecord>(record:T):T{
  const years=Object.keys(record.values).map(Number).filter(y=>Number.isInteger(y)&&y<=lastYear&&Number.isFinite(record.values[y])&&record.values[y]>0);
  const start=years[0],end=years[years.length-1];
  if(years.length!==Object.keys(record.values).length)record={...record,values:Object.fromEntries(years.map(y=>[y,record.values[y]]))};
  if(end-start>=10)return record;
  if(record.kind==='roof'&&Number.isInteger(record.built)&&record.built>2016&&
     record.built<=start&&start<end&&end<=lastYear)return {...record,shortNew:true};
  return {...record,values:{},samples:{},series:{}};
}

export function housingTypes(area:AreaRecord,apartments:Apartments):AreaRecord[]{
  const house=publishable(area);
  const choices=first(house)?[house]:[];
  for(const [segment,samples] of Object.entries(apartments[area.id]||{}) as [Segment,Record<string,ApartmentSample>][]){
    const flat=publishable(areaRecord({...area,segment,samples,size:1}));
    if(first(flat))choices.push(flat);
  }
  choices.sort((a,b)=>Number(!!b.values[lastYear])-Number(!!a.values[lastYear]));
  return choices.length?choices.map((r,i)=>({...r,areaId:area.id,id:i?area.id+'-'+(r.segment||'house'):area.id})):[house];
}

export function profileRecord(tile:string,row:ProfileRow,byId:Map<string,MarketRecord>){
  const [number,x,y,built,size,area,annual]=row;
  const parent=areaById(byId,area);
  if(!parent)return null;
  const start=firstYear[parent.country];
  const values:YearValues={};
  annual.forEach((v,i)=>{if(v>0&&i+start>=built)values[i+start]=v});
  return publishable<RoofRecord>({id:roofId(tile,number),at:[x,y],kind:'roof',citywide:true,
    country:parent.country,parent,name:parent.name,size,built,values});
}

// A descriptive comparison. Moving with the area is a reference case,
// never an attribution to land, improvements or investor demand.
export function priceParts(record:MarketRecord,base:number,year:number){
  const cost=homeCost(record,base,year);
  if(!cost)return null;
  const price=Math.round(cost.price),benchmark=Math.round(cost.benchmark);
  const local=record.kind==='roof'?record.parent:null;
  const trend=local&&!local.segment&&year-base>=10?ratio(local,base,year):null;
  const change=price-benchmark;
  const area=trend?Math.round(benchmark*trend)-benchmark:null;
  return {price,benchmark,change,area,other:area===null?null:change-area};
}

// A sensitivity exercise for the common decade. The land share is assumed.
export function costScenario(record:MarketRecord,context:Pick<BrazilEvidence,'land'|'construction'>,share:number){
  if(record.kind!=='roof'||!record.values[2016]||!record.values[2026])return null;
  const parts=priceParts(record,2016,2026);
  if(!parts)return null;
  const {benchmark,price,change}=parts;
  const land=Math.round(benchmark*share*(context.land[2026][0]/context.land[2016][0]-1));
  const structure=Math.round(benchmark*(1-share)*context.construction[2]/100);
  return {benchmark,land,structure,other:change-land-structure,price};
}
