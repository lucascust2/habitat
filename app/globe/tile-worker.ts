import {processTile,type Outline} from './tiles.ts';
import type {ProfileRow} from './types.ts';

export type TileMessage={areas:Outline[]}|{id:number;buffer:ArrayBuffer;x:number;y:number;profiles:ProfileRow[];areas?:undefined};
export type TileReply={id:number;data:ArrayBuffer;error?:undefined}|{id:number;error:string;data?:undefined};

let areas:Outline[]=[];
self.onmessage=({data:message}:MessageEvent<TileMessage>)=>{
  if(message.areas!==undefined){areas=[...areas,...message.areas];return}
  const {id,buffer,x,y,profiles}=message;
  try {
    const data=processTile(buffer,x,y,areas,profiles);
    self.postMessage({id,data} satisfies TileReply,{transfer:[data]});
  } catch (error) {
    self.postMessage({id,error:String(error)} satisfies TileReply);
  }
};
