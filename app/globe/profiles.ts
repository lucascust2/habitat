import manifest from './data/tiles.json';
import {profileRecord} from './model.ts';
import type {MarketRecord,ProfileRow} from './types.ts';

export async function loadTile(tile:string,signal?:AbortSignal):Promise<ProfileRow[]>{
  if(!Object.hasOwn(manifest,tile))return [];
  const response=await fetch('./city/'+tile+'.bin',{signal});
  if(!response.ok)throw new Error('Missing building estimates '+tile);
  if(!response.body)throw new Error('Missing building estimates '+tile);
  const stream=response.body.pipeThrough(new DecompressionStream('gzip'));
  const rows:ProfileRow[]=await new Response(stream).json();
  if(rows.length!==manifest[tile])throw new Error('Incomplete building estimates '+tile);
  return rows;
}

export async function loadProfile(id:string,byId:Map<string,MarketRecord>){
  const match=/^roof-(\d{4}-\d{4})-(\d+)$/.exec(id);
  if(!match)return null;
  const rows=await loadTile(match[1]);
  const row=rows.find(r=>r[0]===Number(match[2]));
  return row?profileRecord(match[1],row,byId):null;
}
