import type {AreaSamples,AreaSource,Bbox,Country,LngLat,Study} from './types.ts';

export type CityId='sp'|'ny'|'rio'|'bh'|'recife'|'fortaleza'|'chicago'|'philadelphia'|'washington'|'milwaukee';
export type ValueType='declared'|'appraisal'|'taxBase'|'houses';
export interface CityData {
  areas:AreaSource[];
  history:Record<string,AreaSamples>;
  study?:{name:'pinheiros'|'brooklyn';study:Study};
}
export interface City {
  id:CityId;
  market:string;
  country:Country;
  from:number;
  value:ValueType;
  apartmentProxy?:boolean;
  // Cities without joined footprints stop at neighborhoods.
  buildings:boolean;
  tiles?:[west:number,east:number,north:number,south:number];
  bounds:Bbox;
  search:string;
  load():Promise<CityData>;
}

const rows=(file:Promise<{default:AreaSource[]}>)=>file.then(({default:areas}):CityData=>({areas,history:{}}));

export const cities:City[]=[
  {id:'sp',market:'br-São Paulo',country:'BR',from:2006,value:'declared',buildings:true,
    tiles:[6050,6090,9273,9320],bounds:[-46.83,-24.01,-46.37,-23.36],search:'sao paulo sp',
    load:()=>Promise.all([import('./data/sp.json'),import('./data/history.json'),import('./data/pinheiros-study.json')])
      .then(([areas,history,study])=>({areas:areas.default,history:history.default,study:{name:'pinheiros',study:study.default}}))},
  {id:'ny',market:'us-New York-Jersey City-White Plains, NY-NJ (MSAD)',country:'US',from:2010,value:'declared',buildings:true,
    tiles:[4810,4845,6140,6180],bounds:[-74.26,40.5,-73.7,40.92],search:'nyc new york ny',
    load:()=>Promise.all([import('./data/ny.json'),import('./data/history.json'),import('./data/brooklyn-study.json')])
      .then(([areas,history,study])=>({areas:areas.default,history:history.default,study:{name:'brooklyn',study:study.default}}))},
  {id:'rio',market:'br-Rio de Janeiro',country:'BR',from:2011,value:'declared',buildings:false,
    bounds:[-43.8,-23.08,-43.1,-22.75],search:'rio de janeiro rj',load:()=>rows(import('./data/rio.json'))},
  {id:'bh',market:'br-Belo Horizonte',country:'BR',from:2008,value:'declared',buildings:false,
    bounds:[-44.06,-20.06,-43.86,-19.78],search:'belo horizonte bh mg',load:()=>rows(import('./data/bh.json'))},
  {id:'recife',market:'br-Recife',country:'BR',from:2015,value:'appraisal',buildings:false,
    bounds:[-35.02,-8.16,-34.86,-7.93],search:'recife pe',load:()=>rows(import('./data/recife.json'))},
  {id:'fortaleza',market:'br-Fortaleza',country:'BR',from:2016,value:'taxBase',apartmentProxy:true,buildings:false,
    bounds:[-38.64,-3.89,-38.4,-3.69],search:'fortaleza ce',load:()=>rows(import('./data/fortaleza.json'))},
  {id:'chicago',market:'us-Chicago-Naperville-Schaumburg, IL (MSAD)',country:'US',from:2000,value:'houses',buildings:false,
    bounds:[-87.94,41.64,-87.52,42.03],search:'chicago il',load:()=>rows(import('./data/chicago.json'))},
  {id:'philadelphia',market:'us-Philadelphia, PA (MSAD)',country:'US',from:2000,value:'houses',buildings:false,
    bounds:[-75.29,39.86,-74.95,40.14],search:'philadelphia pa',load:()=>rows(import('./data/philadelphia.json'))},
  {id:'washington',market:'us-Washington, DC-MD (MSAD)',country:'US',from:2000,value:'houses',buildings:false,
    bounds:[-77.12,38.79,-76.9,39],search:'washington dc',load:()=>rows(import('./data/washington.json'))},
  {id:'milwaukee',market:'us-Milwaukee-Waukesha, WI',country:'US',from:2009,value:'houses',buildings:false,
    bounds:[-88.08,42.92,-87.86,43.2],search:'milwaukee wi',load:()=>rows(import('./data/milwaukee.json'))}
];

const loaded=new Map<CityId,Promise<CityData>>();
export function cityData(city:City){
  let data=loaded.get(city.id);
  if(!data){
    loaded.set(city.id,data=city.load());
    data.catch(()=>loaded.delete(city.id));
  }
  return data;
}

const prefix=(id:string)=>cities.find(c=>id.startsWith(c.id+'-'));
export function cityOf(r:{id:string;kind:string;parent?:{id:string}}):City|undefined{
  if(r.kind==='area')return prefix(r.id);
  if(r.kind==='roof')return r.parent&&prefix(r.parent.id);
  return cities.find(c=>c.market===r.id);
}
export const near=([x,y]:LngLat,{bounds:[west,south,east,north]}:City,margin=0)=>
  x>=west-margin&&x<=east+margin&&y>=south-margin&&y<=north+margin;
export const cityAt=(at:LngLat,margin=0)=>cities.find(c=>near(at,c,margin));
export const cityOfTile=(x:number,y:number)=>cities.find(({tiles})=>tiles&&x>=tiles[0]&&x<=tiles[1]&&y>=tiles[2]&&y<=tiles[3]);
export function cityOfLink(market:string){
  if(market.startsWith('roof-pinheiros-'))return cities.find(c=>c.id==='sp');
  if(market.startsWith('roof-brooklyn-'))return cities.find(c=>c.id==='ny');
  const tile=/^roof-(\d{4})-(\d{4})-/.exec(market);
  return tile?cityOfTile(Number(tile[1]),Number(tile[2])):prefix(market);
}
