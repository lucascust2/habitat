import {lang,locale,type Lang} from './locale.ts';
import {t} from './i18n/index.ts';
import {$,query} from './dom.ts';

export function setup(){
  document.documentElement.lang=locale;
  const text:Record<string,string>={
    '#mission':t.nav.mission,'#read':t.nav.problem,'#langCode':lang.toUpperCase(),
    '#overview h1':t.home.question,'#overview p':t.home.explanation,
    '#benchmarkLabel':t.home.inflationOnly,
    '#salary span':t.home.monthlyIncome,'#intro h2':t.home.whatIf,'#settings h2':t.home.whatIf,
    '#intro p':t.home.whatIfIntro,
    '#what span':t.home.simulate,
    '#back span':t.home.backToMap,
    '#learn':t.home.learnMore,
    '#afterLabel':t.panel.after,'#beforeLabel':t.panel.before,
    '#before .caption':t.panel.before,
    '#after .caption':t.panel.simulation,
    '#priceRange h3':t.panel.price,
    '#priceRange .row:first-of-type span':t.panel.before,
    '#priceRange .row:last-of-type span':t.panel.after,
    '#legend .row>span':t.map.legendNoData,
    '#fallback':t.map.unavailable
  };
  for(const [selector,value] of Object.entries(text))query(selector).textContent=value;
  const labels:Record<string,string>={
    '#language':t.nav.language,'#year':t.map.year,'#policy':t.home.whatIf,
    '#crumbs':t.map.location,'#play':t.map.play,
    '#search':t.map.search,
    '#share':t.nav.share,'#plus':t.map.zoomIn,'#minus':t.map.zoomOut,
    '#north':t.map.northUp,'#tilt':t.map.perspective,
    'dialog form button':t.nav.close,'#credits summary':t.map.credits
  };
  for(const [selector,value] of Object.entries(labels))for(const el of document.querySelectorAll<HTMLElement>(selector)){
    el.setAttribute('aria-label',value);
    if(el instanceof HTMLInputElement&&el.id==='search')el.placeholder=value;
    else if(el.id!=='play')el.title=value;
  }
  query('#languages [value="'+lang+'"]').setAttribute('aria-current','true');
}

export function headerMenus(changeLanguage:(language:Lang)=>void,shareURL:()=>URL){
  const languages=$('languages'),social=$('social');
  for(const button of languages.querySelectorAll('button')){
    button.onclick=()=>{
      languages.hidePopover();
      if(button.value!==lang)changeLanguage(button.value as Lang);
    };
  }
  for(const menu of [languages,social]){
    menu.onkeydown=e=>{
      if(!['ArrowUp','ArrowDown','Home','End'].includes(e.key))return;
      e.preventDefault();
      const items=[...menu.querySelectorAll<HTMLElement>('button:not([hidden]),a')];
      const next=items.findIndex(item=>item===document.activeElement)+(e.key==='ArrowUp'?-1:1);
      items[e.key==='Home'?0:e.key==='End'?items.length-1:(next+items.length)%items.length].focus();
    };
    menu.ontoggle=e=>{
      if(e.newState==='open')query('[aria-current],button:not([hidden])',menu).focus({preventScroll:true});
    };
    menu.addEventListener('click',e=>{if(e.target instanceof Element&&e.target.closest('a'))menu.hidePopover()});
  }
  const copy=$('copyLink'),manual=$('manualLink',HTMLInputElement);
  const status=query('span',copy);
  const label=t.nav.copyLink;
  manual.setAttribute('aria-label',label);
  let url:URL;
  social.onbeforetoggle=e=>{
    if(e.newState!=='open')return;
    url=shareURL();
    const link=encodeURIComponent(url.href);
    const targets=['https://wa.me/?text=','https://twitter.com/intent/tweet?url=',
      'https://www.linkedin.com/sharing/share-offsite/?url=','https://www.facebook.com/sharer/sharer.php?u='];
    social.querySelectorAll<HTMLAnchorElement>('a').forEach((a,i)=>a.href=targets[i]+link);
    manual.hidden=true;
    copy.hidden=false;
    copy.classList.remove('copied');
    status.textContent=label;
  };
  copy.onclick=async()=>{
    try{
      await navigator.clipboard.writeText(url.href);
      copy.classList.add('copied');
      status.textContent=t.nav.copied;
    }catch{
      copy.hidden=true;
      manual.hidden=false;
      manual.value=url.href;
      manual.select();
    }
  };
}
