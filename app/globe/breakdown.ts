import {amount,one,percent} from './locale.ts';
import {t} from './i18n/index.ts';
import {costScenario,money,marketName,priceParts,pct,unitPrice} from './model.ts';
import {need} from './dom.ts';
import {cityOf} from './cities.ts';
import type {Count,EvidenceFile,MarketRecord} from './types.ts';

export interface BreakdownContext {
  chosen:MarketRecord;
  base:number;
  year:number;
  evidence:EvidenceFile;
  sp:MarketRecord;
}
type CityEvidence=EvidenceFile['BR']|EvidenceFile['US'];

const entry=(label:string,value:string|number,note='')=>`<div class="evidence-row"><div>${label}${note?`<small>${note}</small>`:''}</div><b>${value}</b></div>`;
const share=([n,total]:Count)=>percent(100*n/total);
const pair=(a:Count,b:Count)=>share(a)+' → '+share(b);
const counts=([n,total]:Count)=>amount(n)+' / '+amount(total);
const sources=(br:boolean)=>br?
  '<a href="https://github.com/gtvsantos/mapa-imoveis-sp">ITBI / IPTU · Mapa Imóveis SP</a> · <a href="https://www.fipe.org.br/pt-br/indices/fipezap/">FipeZAP</a> · <a href="https://sidra.ibge.gov.br/tabela/2296">SINAPI</a> · <a href="https://sidra.ibge.gov.br/tabela/4660">PNAD</a> · <a href="https://sidra.ibge.gov.br/tabela/1310">IBGE 2010</a> · <a href="https://sidra.ibge.gov.br/tabela/4711">2022</a> · BCB 20774':
  '<a href="https://data.cityofnewyork.us/d/w2pb-icbu">DOF</a> · <a href="https://data.cityofnewyork.us/d/kyz5-72x5">NYC DCP</a> · <a href="https://data.cityofnewyork.us/d/bnx9-e6tj">ACRIS</a> · <a href="https://data.bls.gov/timeseries/CUURS12ASEHA">BLS CPI</a> · <a href="https://data.bls.gov/timeseries/WPUIP231100">PPI</a> · <a href="https://data.bls.gov/timeseries/SMU36935610500000003">CES</a> · <a href="https://www.freddiemac.com/pmms">PMMS</a> · <a href="https://www.census.gov/programs-surveys/decennial-census/about/rdo/summary-files.html">US Census</a>';

function marketContext(r:MarketRecord,data:CityEvidence){
  const text=t.breakdown;
  const br=r.country==='BR',city=br?t.places.saoPaulo:t.places.newYork;
  const district=r.kind==='roof'?r.parent:r,id=(district.kind==='area'&&district.areaId)||district.id;
  const indicator=(name:string,[a,b,delta]:CityEvidence['rent'],scope:string)=>entry(name,pct(delta),scope+' · '+a+'–'+b);
  const [a,b]=[data.land[2016][0],data.land[2026][0]];
  const price=(n:number)=>unitPrice({country:r.country},n);
  const {population,vacancy}=data;
  const localSupply=data.supply[id];
  const census=br?2022:2020;
  return `<h2>${text.contextTitle(city)}</h2>
    <p>${text.overlap}</p>
    ${entry(text.land,pct((b/a-1)*100),city+' · 2016–2026 · '+price(a)+' → '+price(b))}
    ${indicator(text.rent,data.rent,br?text.cityListings:text.metroRent)}
    ${indicator(br?text.constructionCost:text.constructionInputs,data.construction,br?text.spState:text.usMaterials)}
    ${indicator(text.earnings,data.earnings,br?text.brEarnings:text.usEarnings)}
    ${entry(text.mortgageRate,data.rates.map(percent).join(' → '),text.nationalAugust+' 2016–2026')}
    ${localSupply==null?'':entry(br?text.unitsBuilt:text.netHomes,amount(localSupply),district.name+' · 2016–2025')}
    ${entry(text.population,pct(100*(population[census]/population[2010]-1)),city+' · 2010–'+census)}
    ${vacancy?entry(text.vacantHomes,pair(vacancy[2010],vacancy[census]),city+' · 2010–'+census):''}
    <p class="note">${br?text.brNote:text.usNote}
    ${text.contextCaveat}</p>
    ${assumptions(r,data)}
    ${activity(data,id,district.name)}
    <p class="note">${sources(br)}</p>`;
}

function activity(data:CityEvidence,id:string,name:string){
  const text=t.breakdown;
  const row=(label:string,a:Count,b:Count)=>entry(label,pair(a,b),counts(a)+' → '+counts(b));
  const heading=`<h2>${text.activityTitle}</h2>`;
  if('resales' in data){
    const city=data.resales.SP,local=data.resales[id];
    return heading+`<p>${text.brActivity}</p>
    ${row(text.rapidResales+' · '+t.places.saoPaulo,city[2016],city[2026])}
    ${local?.[2016]&&local[2026]?row(name,local[2016],local[2026]):''}
    <p>${text.brActivityLimit}</p>`;
  }
  const a=data.business[2016],b=data.business[2026];
  const flips=(y:number):Count=>[data.turnover[y].rapid,data.turnover[y].all];
  return heading+`<p>${text.usActivity}</p>
    ${row(text.llcBuyer,a,b)}
    ${row(text.repeatLlc,[a[2],a[1]],[b[2],b[1]])}
    ${row(text.rapidResales,flips(2016),flips(2026))}
    ${data.localResales?.[id]?row(text.rapidResales+' · '+name,...data.localResales[id]):''}
    <p class="note">${text.usActivityNote}</p>`;
}

export function breakdown({chosen:r,base,year,evidence,sp}:BreakdownContext){
  const text=t.breakdown;
  const parts=need(priceParts(r,base,year),r.id);
  const local=cityOf(r);
  const city=local?.buildings&&(r.kind==='roof'||r.kind==='area'||r===sp);
  const cash=(n:number)=>money(r,n);
  const signed=(n:number)=>(n>0?'+':n<0?'−':'')+cash(Math.abs(n));
  const {price,benchmark,change,area,other}=parts;
  const bar=(label:string,value:number,color:string)=>`<div class="price-bar">${entry(label,cash(value))}<i style="background:${color};width:${100*value/Math.max(price,benchmark)}%"></i></div>`;
  const stats=evidence[r.country].validation;
  const error=r.kind!=='roof'?undefined:r.citywide?stats.change[2]:r.validation?.change;
  return `<p class="note">${[r.kind==='roof'?r.parent.name:null,marketName(r),base+'–'+year].filter(Boolean).join(' · ')}</p>
    <h1>${text.gapTitle}</h1>
    ${bar(text.startingPrice,benchmark,'#087764')}
    ${bar((r.kind==='roof'?text.estimatedPrice:t.panel.price)+' · '+year,price,change>0?'#b24a27':'#087764')}
    ${entry(text.realDifference,signed(change))}
    ${area===null||other===null||r.kind!=='roof'?'':`<h3>${text.ifFollowed(r.parent.name)}</h3>
    ${entry(text.localChange,signed(area))}
    ${entry(text.localDifference,signed(other))}
    <p class="note">${text.localNote}</p>`}
    ${entry(text.investorShare,text.unknown)}
    <p>${text.inflationNote}</p>
    ${r.kind==='area'&&local&&!local.buildings?`<p class="note">${t.values[local.value]}${local.apartmentProxy?' · '+t.values.apartmentProxy:''}</p>`:''}
    ${error?`<p class="note">${text.errorNote(one(error))}</p>`:''}
    ${city?marketContext(r,evidence[r.country]):''}
    <button data-page="policy-1">${text.policiesLink} ↗</button>`;
}

function assumptions(r:MarketRecord,data:CityEvidence){
  const low=costScenario(r,data,.2),high=costScenario(r,data,.5);
  if(!low||!high)return '';
  const row=(field:keyof typeof low,label:string)=>`<tr><th scope="row">${label}</th>${[low,high].map(s=>`<td>${money(r,s[field])}</td>`).join('')}</tr>`;
  const text=t.breakdown;
  return `<details id="cost-model">
    <summary>${text.assumptionsTitle}</summary>
    <p>${text.assumptions}</p>
    <table><thead><tr><th>${text.landShare}</th><th>20%</th><th>50%</th></tr></thead>
    <tbody>${row('benchmark',text.benchmarkRow)}
    ${row('land',text.landRow)}
    ${row('structure',text.constructionRow)}
    ${row('other',text.balanceRow)}
    ${row('price',text.estimateRow)}</tbody></table>
    <p class="note">${text.assumptionsNote}</p>
    </details>`;
}
