import maplibregl from 'maplibre-gl';

import {cityData,cityOfTile,type City} from './cities.ts';
import {loadTile} from './profiles.ts';
import {need} from './dom.ts';
import {tileCache} from './cache.ts';
import type {TileMessage,TileReply} from './tile-worker.ts';
import type {ProfileRow} from './types.ts';

let worker:Worker|undefined,sequence=0;
const sent=new Set<string>();
type Job={resolve(data:ArrayBuffer):void;reject(error:Error):void};
const jobs=new Map<number,Job>();
function start(){
  const created=new Worker(new URL('./tile-worker.ts',import.meta.url),{type:'module'});
  sent.clear();
  created.onmessage=({data:{id,data,error}}:MessageEvent<TileReply>)=>{
    const job=jobs.get(id);
    if(error!==undefined)job?.reject(new Error(error));
    else job?.resolve(data);
    jobs.delete(id);
  };
  created.onerror=e=>{
    for(const job of jobs.values())job.reject(new Error(e.message));
    jobs.clear();
    created.terminate();
    worker=undefined;
  };
  return created;
}
async function transform(buffer:ArrayBuffer,x:number,y:number,profiles:ProfileRow[],city:City){
  const {areas}=await cityData(city);
  const active=worker??=start();
  if(!sent.has(city.id)){
    sent.add(city.id);
    active.postMessage({areas:areas.map(({id,bbox,polygons})=>({id,bbox,polygons}))} satisfies TileMessage);
  }
  return new Promise<ArrayBuffer>((resolve,reject)=>{
    const id=++sequence;
    jobs.set(id,{resolve,reject});
    active.postMessage({id,buffer,x,y,profiles} satisfies TileMessage,[buffer]);
  });
}

const read=tileCache(async(url,signal)=>{
  const [,x,y]=need(url.match(/\/14\/(\d+)\/(\d+)\.pbf/),url);
  const [response,profiles]=await Promise.all([fetch(url,{signal}),loadTile(x+'-'+y,signal).catch(error=>{
    signal.throwIfAborted();
    console.warn(error);
    return [] as ProfileRow[];
  })]);
  if(!response.ok)throw new Error('Street tile unavailable '+response.status);
  const buffer=await response.arrayBuffer();
  signal.throwIfAborted();
  return transform(buffer,+x,+y,profiles,need(cityOfTile(+x,+y),url));
});

maplibregl.addProtocol('habitat',async(request,controller)=>{
  const url=request.url.slice('habitat://'.length);
  return {data:await read(url,controller.signal)};
});

export function tileRequest(url:string){
  const match=url.match(/^https:\/\/tiles\.openfreemap\.org\/planet\/[^/]+\/14\/(\d+)\/(\d+)\.pbf/);
  if(match&&cityOfTile(+match[1],+match[2]))return {url:'habitat://'+url};
  return {url};
}
