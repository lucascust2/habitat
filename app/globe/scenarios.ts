type ScenarioId='inflation'|'netherlands'|'china'|'singapore'|'land'|'usCredit';
type Effect='level'|'gain';
type Citation=[name:string,url:string];
interface Scenario {
  id:ScenarioId;
  flag:string;
}
interface Reference extends Scenario {
  id:'inflation';
  kind?:undefined;
  references?:undefined;
}
export interface Policy extends Scenario {
  id:Exclude<ScenarioId,'inflation'>;
  kind:Effect;
  low:number;
  high:number;
  references:[Citation,...Citation[]];
}

const policy=(id:Policy['id'],flag:string,kind:Effect,low:number,high:number,...references:Policy['references']):Policy=>
  ({id,flag,kind,low,high,references});

// low and high give the smallest and largest price after the policy.
// "level" shifts the price itself; "gain" removes a share of the rise above inflation.
export const scenarios:[Reference,...Policy[]]=[
  {id:'inflation',flag:'📏'},
  policy('netherlands','🇳🇱','level',.952,1.014,
    ['RIGO / Kadaster 2026','https://zoek.officielebekendmakingen.nl/blg-1263822.pdf'],['Francke et al. 2025','https://www.eur.nl/media/129413']),
  policy('china','🇨🇳','level',.76,1,
    ['Sun et al. 2017','https://doi.org/10.1007/s11146-016-9586-8'],['Somerville et al. 2020','https://doi.org/10.2139/ssrn.3257195'],['Deng et al. 2022','https://doi.org/10.1093/rfs/hhab091']),
  policy('singapore','🇸🇬','level',.85,.90,
    ['Deng, Gyourko & Li 2019','https://ideas.repec.org/a/eee/jhouse/v45y2019ic1.html'],['IRAS','https://www.iras.gov.sg/quick-links/tax-rates/stamp-duty'],['Phang 2009','https://files.eaber.org/2009-phang-affordable-homeownership-policy-implications-for-housing-markets.pdf']),
  policy('land','🌐','gain',.08,.24,
    ['Knoll, Schularick & Steger 2017','https://doi.org/10.1257/aer.20150501'],['Høj, Jørgensen & Schou','https://dors.dk/files/media/publikationer/arbejdspapirer/2017/02_arbejdspapir_land_tax.pdf']),
  policy('usCredit','🇺🇸','gain',.5,2/3,
    ['Favara & Imbs 2015','https://jeanimbs.com/papers2_files/Favara_Imbs_May2014.pdf'],['IMF WP/19/66','https://www.imf.org/-/media/files/publications/wp/2019/wpiea2019066.pdf'])
];

// Level effects phase in over the first year, the horizon the studies measure.
export function bounds(index:number,relative:number,elapsed:number):[low:number,high:number]{
  const scenario=scenarios[index];
  if(!scenario.kind)return [1,1];
  const {kind,low,high}=scenario;
  const apply=(k:number)=>kind==='level'?relative*(1+(k-1)*Math.min(1,elapsed)):
    relative-(1-k)*Math.max(0,relative-1);
  return [apply(low),apply(high)];
}
