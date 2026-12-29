import maplibregl from 'maplibre-gl';

import sp from './data/sp.json';
import ny from './data/ny.json';
import {loadTile} from './profiles.ts';
import {need} from './dom.ts';
import {tileCache} from './cache.ts';
import type {TileMessage,TileReply} from './tile-worker.ts';
import type {ProfileRow} from './types.ts';

let worker:Worker|undefined,sequence=0;
type Job={resolve(data:ArrayBuffer):void;reject(error:Error):void};
const jobs=new Map<number,Job>();
function start(){
  const created=new Worker(new URL('./tile-worker.ts',import.meta.url),{type:'module'});
  created.postMessage({areas:[...sp,...ny].map(({id,bbox,polygons})=>({id,bbox,polygons}))} satisfies TileMessage);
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
function transform(buffer:ArrayBuffer,x:number,y:number,profiles:ProfileRow[]){
  const active=worker??=start();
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
  return transform(buffer,+x,+y,profiles);
});

maplibregl.addProtocol('habitat',async(request,controller)=>{
  const url=request.url.slice('habitat://'.length);
  return {data:await read(url,controller.signal)};
});

export function tileRequest(url:string){
  const match=url.match(/^https:\/\/tiles\.openfreemap\.org\/planet\/[^/]+\/14\/(\d+)\/(\d+)\.pbf/);
  if(match){
    const x=+match[1],y=+match[2];
    if((x>=6050&&x<=6090&&y>=9273&&y<=9320)||(x>=4810&&x<=4845&&y>=6140&&y<=6180)){
      return {url:'habitat://'+url};
    }
  }
  return {url};
}
