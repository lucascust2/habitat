import {breakdown,type BreakdownContext} from './breakdown.ts';
import {percent} from './locale.ts';
import {t} from './i18n/index.ts';
import type {Messages} from './i18n/en.ts';
import {loans} from './model.ts';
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

function introduction(){
  const text=t.mission;
  return `<h1>${text.title}</h1>
    <p class="lead">${text.lead}</p>
    <button data-page="problem">${text.readEvidence} · ${t.nav.problem} ↗</button>
    <h2>${text.colorsTitle}</h2>
    <p>${text.colors}</p>
    <p>${text.benchmark}</p>
    <p>${text.eligibility}</p>
    <details><summary>${text.accuracyTitle}</summary>
    <p>${text.areaMedians}</p>
    <p>${text.apartments}</p>
    <p>${text.buildings}</p>
    <p>${text.errors}</p>
    <p>${text.illustrations}</p>
    <p>${text.indices}</p>
    <p class="note"><a href="https://github.com/gtvsantos/mapa-imoveis-sp">Mapa Imóveis SP · ITBI · GeoSampa</a> © Prefeitura de São Paulo, CC BY-SA 4.0 · IBGE 2022 ·
    <a href="https://data.cityofnewyork.us/d/w2pb-icbu">NYC Finance</a> · <a href="https://github.com/Ahmed-Gomaa1/NYC-Property-Sales-Data-Pipeline">2010–15</a> · <a href="https://data.cityofnewyork.us/d/64uk-42ks">PLUTO</a> · <a href="https://data.cityofnewyork.us/d/9nt8-h7nd">NYC DCP</a> · <a href="https://github.com/microsoft/GlobalMLBuildingFootprints">Microsoft ODbL</a> · <a href="https://data.bis.org/topics/RPP">BIS</a> · FipeZAP · FHFA</p></details>
    <details><summary>${text.incomeTitle}</summary><p>${text.income}</p><p>${text.loanTerms}</p><p class="note">${sources}</p></details>`;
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
      const {title,summary,detail}=t.scenarios[id];
      return `<h3 id="policy-${i+1}">${flag} ${title}</h3><p><b>${summary}</b></p><p>${detail}</p>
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
  article.innerHTML=page==='mission'?introduction():page==='breakdown'?breakdown(context):report(context);
  const next=article.querySelector<HTMLElement>('[data-page]');
  if(next)next.onclick=()=>showArticle(next.dataset.page as Page,context);
  const simulate=article.querySelector<HTMLElement>('#simulate');
  if(simulate)simulate.onclick=()=>{modal.close();context.simulate(1)};
  if(!modal.open)modal.showModal();
  modal.scrollTop=0;
  const section=document.getElementById(page);
  if(page.startsWith('policy-')&&section)modal.scrollTop=section.offsetTop-70;
}
