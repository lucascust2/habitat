import {breakdown,type BreakdownContext} from './breakdown.ts';
import {percent} from './locale.ts';
import {t} from './i18n/index.ts';
import type {Messages} from './i18n/en.ts';
import {loans,bands,homeCost,money,marketName} from './model.ts';
import {scenarios,type Policy} from './scenarios.ts';
import {$} from './dom.ts';
import type {MarketRecord} from './types.ts';

export type Page='mission'|'problem'|'breakdown'|`policy-${number}`;
interface ArticleContext extends BreakdownContext {
  ny:MarketRecord;
  lineChart(items:MarketRecord[],start:number,end:number):string;
  simulate(policy:number):void;
}

const sources=`<a href="https://api.bcb.gov.br/dados/serie/bcdata.sgs.20774/dados?formato=json&dataInicial=01/11/2026&dataFinal=30/11/2026">BCB 20774 · ${percent(loans.BR.annual)}</a> ·
<a href="https://www.freddiemac.com/pmms/docs/PMMS_history.csv">Freddie Mac PMMS · ${percent(loans.US.annual)}</a> ·
<a href="https://singlefamily.fanniemae.com/originating-underwriting/mortgage-products/homeready-mortgage">Fannie Mae HomeReady</a>`;

const link=(name:string,url:string)=>`<a href="${url}" target="_blank" rel="noopener noreferrer">${name}</a>`;

// One home and two buyers: the idea behind the project, without figures.
function bidding(){
  const text=t.mission;
  const person=(x:number,y:number,size=1)=>`<g transform="translate(${x} ${y}) scale(${size})"><circle cy="-30" r="9"/><path d="M-13 0v-10q0-10 13-10t13 10V0Z"/></g>`;
  const bid=(x:number,height:number,color:string)=>`<rect x="${x}" y="${116-height}" width="18" height="${height}" rx="3" fill="${color}"/>`;
  return `<figure class="scene"><svg viewBox="0 0 560 152" role="img" aria-label="${text.sceneCaption}">
    <g fill="#087764">${person(40,116)}${person(70,116)}${person(94,116,.66)}</g>${bid(122,40,'#087764')}
    <g fill="none" stroke="#25323b" stroke-width="3" stroke-linejoin="round"><path d="M232 68 280 30l48 38M242 62v54h76V62"/><path d="M270 116V88h20v28"/></g>
    ${bid(420,72,'#b24a27')}<g fill="#b24a27">${person(486,116)}<rect x="500" y="98" width="20" height="16" rx="3"/></g>
    <path d="M30 117H530" stroke="#cbd4d0" stroke-width="2"/>
    <g font-size="13" font-weight="600" text-anchor="middle"><text x="88" y="140" fill="#087764">${text.sceneLiving}</text><text x="470" y="140" fill="#b24a27">${text.sceneInvesting}</text></g>
  </svg><figcaption>${text.sceneCaption}</figcaption></figure>`;
}

function comparedWithInflation({chosen,base,year}:ArticleContext){
  const cost=homeCost(chosen,base,year);
  if(!cost)return '';
  const top=Math.max(cost.price,cost.benchmark);
  const bar=(label:string,value:number,color:string)=>
    `<div class="row">${label}<b>${money(chosen,value)}</b></div><div class="access"><i style="width:${100*value/top}%;background:${color}"></i></div>`;
  return `<figure><h3>${marketName(chosen)} · ${base}–${Math.round(year)}</h3>
    ${bar(t.home.inflationOnly,cost.benchmark,'#087764')}${bar(t.panel.price,cost.price,'#b24a27')}</figure>`;
}

function introduction(context:ArticleContext){
  const text=t.mission;
  return `<h1>${text.title}</h1>
    <p class="lead">${text.lead}</p>
    ${bidding()}
    <button data-page="problem">${text.readEvidence} · ${t.nav.problem} ↗</button>
    <h2>${text.colorsTitle}</h2>
    <div class="scale">${bands.map(([,color,label])=>`<span style="--color:${color}">${label}</span>`).join('')}</div>
    <p>${text.colors}</p>
    <p>${text.benchmark}</p>
    ${comparedWithInflation(context)}
    <p>${text.eligibility}</p>
    <h2>${text.accuracyTitle}</h2>
    <p>${text.areaMedians}</p>
    <p>${text.otherCities}</p>
    <p>${text.apartments}</p>
    <p>${text.buildings}</p>
    <p>${text.errors}</p>
    <p>${text.illustrations}</p>
    <p>${text.indices}</p>
    <p class="note"><a href="https://github.com/gtvsantos/mapa-imoveis-sp">Mapa Imóveis SP · ITBI · GeoSampa</a> © Prefeitura de São Paulo, CC BY-SA 4.0 · IBGE 2022 ·
    <a href="https://data.cityofnewyork.us/d/w2pb-icbu">NYC Finance</a> · <a href="https://github.com/Ahmed-Gomaa1/NYC-Property-Sales-Data-Pipeline">2010–15</a> · <a href="https://data.cityofnewyork.us/d/64uk-42ks">PLUTO</a> · <a href="https://data.cityofnewyork.us/d/9nt8-h7nd">NYC DCP</a> · <a href="https://github.com/microsoft/GlobalMLBuildingFootprints">Microsoft ODbL</a> · <a href="https://fazenda.prefeitura.rio/itbi-valores-medios-por-m2-de-transacoes-imobiliarias-por-trecho-de-logradouro">ITBI Rio</a> · <a href="https://dados.pbh.gov.br/dataset/itbi-relatorios">ITBI PBH (CC BY)</a> · <a href="https://dados.recife.pe.gov.br/dataset/imposto-sobre-transmissao-de-bens-imoveis-itbi">ITBI Recife (ODbL)</a> · <a href="https://dados.fortaleza.ce.gov.br/dataset/dados_abertos_itbi_transacoes_imobiliarias">ITBI Fortaleza (CC BY)</a> ·
    <a href="https://data.bis.org/topics/RPP">BIS</a> · FipeZAP · FHFA</p>
    <h2>${text.incomeTitle}</h2><p>${text.income}</p><p>${text.loanTerms}</p><p class="note">${sources}</p>`;
}

function report({lineChart,sp,ny}:ArticleContext){
  const text=t.problem;
  const {saoPaulo,usShort}=t.places;
  const access:[share:number,label:string,max?:number][]=[
    [13,saoPaulo+' · 2025'],[21,saoPaulo+' · −30%'],[35,usShort+' · 2025',39],[51,usShort+' · −30%',55]];
  return `<h1>${text.title}</h1>
    <p class="lead">${text.lead}</p>
    <figure><h3>${text.accessTitle}</h3>
    ${access.map(([n,label,max])=>`<div class="row">${label}<b>${n}${max?'–'+max:''}%</b></div><div class="access"><i style="width:${n}%"></i><i style="width:${(max||n)-n}%"></i></div>`).join('')}
    <figcaption>${text.accessCaption}
    <a href="https://ftp.ibge.gov.br/Trabalho_e_Rendimento/Pesquisa_Nacional_por_Amostra_de_Domicilios_continua/Anual/Microdados/Visita/Visita_1/">IBGE PNAD</a> · <a href="https://www.census.gov/data/tables/time-series/demo/income-poverty/cps-hinc/hinc-01.html">US Census CPS</a></figcaption></figure>
    <h2 id="policy-0">${text.generationTitle}</h2>
    <p>${text.generation}</p>
    <figure><h3>${text.trendTitle}</h3>
    <div class="series"><b>${saoPaulo}</b><b>${t.places.newYork}</b></div><div id="trend">${lineChart([sp,ny],1995,2026)}</div>
    <figcaption>1995 = 100 · <a href="https://www.fipe.org.br/pt-br/indices/fipezap/">FipeZAP / IPCA</a> · <a href="https://www.fhfa.gov/data/hpi/datasets">FHFA / CPI-U</a>.
    ${text.trendCaption}</figcaption></figure>
    <p>${text.gap}</p>
    <h2>${text.investorsTitle}</h2>
    <p>${text.investors} <a href="https://www.redfin.com/news/investor-report-q1-2026/">Redfin</a></p>
    <p>${text.resales}</p>
    ${policySection()}`;
}

const decisions:[city:'saoPaulo'|'newYork'|'atlanta',rows:[id:keyof Messages['decisions'],url:string][]][]=[
  ['saoPaulo',[
    ['brMortgageLaws','https://www.planalto.gov.br/ccivil_03/leis/l9514.htm'],
    ['brProgressiveTax','https://www.planalto.gov.br/ccivil_03/constituicao/emendas/emc/emc29.htm'],
    ['brSubsidy','https://www.planalto.gov.br/ccivil_03/_ato2007-2010/2009/lei/l11977.htm'],
    ['spZoning','https://doi.org/10.1257/pol.20230542']]],
  ['newYork',[
    ['nyAssessmentCap','https://www.furmancenter.org/soc-report/state-of-the-city-2025/appendix/'],
    ['nyRezoning','https://www.furmancenter.org/publication/how-have-recent-rezonings-affected-the-citys-ability-to-grow/']]],
  ['atlanta',[
    ['atlBeltline','https://beltline.org/learn/progress-planning/research-reports/funding/tax-allocation-district/'],
    ['atlHomestead','https://fultonassessor.org/wp-content/uploads/sites/16/2023/10/2023-Homestead-Exemption-Guide-Updated-10.26.23.pdf']]]
];

function policySection(){
  const text=t.policies;
  const policies=scenarios.filter((s):s is Policy=>s.kind!==undefined);
  return `<h2>${text.title}</h2>
    <p>${text.method}</p>
    ${policies.map(({id,flag,references},i)=>{
      const {title,country,summary,detail}=t.scenarios[id];
      return `<h3 id="policy-${i+1}">${title} (${country}) ${flag}</h3><p><b>${summary}</b></p><p>${detail}</p>
    <p class="note">${text.references}: ${references.map(([name,url])=>link(name,url)).join(' · ')}</p>`;
    }).join('')}
    <h2>${text.responsibilityTitle}</h2>
    <p>${text.responsibility}</p>
    ${decisions.map(([city,rows])=>`<h3>${t.places[city]}</h3><ul>${rows.map(([id,url])=>`<li>${t.decisions[id]} ${link('↗',url)}</li>`).join('')}</ul>`).join('')}
    <h3>${text.localTitle}</h3>
    <p>${text.local}
    <a href="https://prefeitura.sp.gov.br/web/licenciamento/w/desenvolvimento_urbano/funcao_social_da_propriedade/172133">CEPEUC</a> · <a href="https://data.cityofnewyork.us/d/abkk-hidd">NYC OSE</a></p>
    <p>${text.usRestriction}
    <a href="https://www.govinfo.gov/content/pkg/PLAW-119publ101/pdf/PLAW-119publ101.pdf">§1001</a></p>
    <p>${text.nextTest}</p>
    <button id="simulate">${text.simulateFirst}</button>`;
}

export function showArticle(page:Page,context:ArticleContext){
  const modal=$('story',HTMLDialogElement),article=$('article');
  $('articleTitle').textContent='Habitat / '+(page==='mission'?t.nav.mission:page==='breakdown'?t.breakdown.title:t.nav.problem);
  article.innerHTML=page==='mission'?introduction(context):page==='breakdown'?breakdown(context):report(context);
  const next=article.querySelector<HTMLElement>('[data-page]');
  if(next)next.onclick=()=>showArticle(next.dataset.page as Page,context);
  const simulate=article.querySelector<HTMLElement>('#simulate');
  if(simulate)simulate.onclick=()=>{modal.close();context.simulate(1)};
  if(!modal.open)modal.showModal();
  modal.scrollTop=0;
  const section=document.getElementById(page);
  if(page.startsWith('policy-')&&section)modal.scrollTop=section.offsetTop-70;
}
