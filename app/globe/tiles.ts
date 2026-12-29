import {VectorTile, classifyRings} from '@mapbox/vector-tile';
import {fromVectorTileJs,type VectorTileFeatureLike,type VectorTileLayerLike} from '@maplibre/vt-pbf';
import Pbf from 'pbf';
import {inside,roofId,studySites} from './model.ts';
import type {AreaSource,ProfileRow} from './types.ts';
import type Point from '@mapbox/point-geometry';

export type Outline=Pick<AreaSource,'id'|'bbox'|'polygons'>;
type XY={x:number;y:number};

function contains(ring:XY[],x:number,y:number){
  let hit=false;
  for(let i=0,j=ring.length-1;i<ring.length;j=i++){
    const a=ring[i],b=ring[j];
    if((a.y>y)!==(b.y>y)&&x<(b.x-a.x)*(y-a.y)/(b.y-a.y)+a.x)hit=!hit;
  }
  return hit;
}

// Keep only one-to-one matches. Skip outlines crossing a tile boundary,
// where another point could be present in the neighboring file.
export function matchFootprints<S extends {poly:XY[][]},P extends XY>(shapes:S[],points:P[],extent:number){
  const grid=new Map<number,P[]>(),counts=new Map<P,number>(),links=new Map<S,P>();
  const cell=(n:number)=>Math.floor(n*64/extent);
  for(const p of points){
    const k=cell(p.x)+64*cell(p.y);
    const bucket=grid.get(k);
    if(bucket)bucket.push(p);
    else grid.set(k,[p]);
  }
  for(const shape of shapes){
    const [outer,...holes]=shape.poly;
    let l=extent,r=0,t=extent,b=0;
    for(const {x,y} of outer){
      l=Math.min(l,x);r=Math.max(r,x);t=Math.min(t,y);b=Math.max(b,y);
    }
    if(l<=0||t<=0||r>=extent||b>=extent)continue;
    const matches:P[]=[];
    for(let i=cell(l);i<=cell(r);i++)for(let j=cell(t);j<=cell(b);j++){
      for(const p of grid.get(i+64*j)||[]){
        if(contains(outer,p.x,p.y)&&!holes.some(h=>contains(h,p.x,p.y))){
          counts.set(p,(counts.get(p)||0)+1);
          matches.push(p);
        }
      }
    }
    if(matches.length===1)links.set(shape,matches[0]);
  }
  for(const [shape,p] of links)if((counts.get(p)??0)>1)links.delete(shape);
  return links;
}

export function processTile(buffer:ArrayBuffer,x:number,y:number,areas:Outline[],profiles:ProfileRow[]=[]):ArrayBuffer {
  const tile=new VectorTile(new Pbf(buffer)),layer=tile.layers.building;
  if(!layer)return buffer;
  const {extent}=layer;
  type Properties=Record<string,string|number|boolean>;
  type Group={properties:Properties;geometry:Point[][]};
  const shapes:{poly:Point[][];group:Group}[]=[],groups:Group[]=[];
  const output:VectorTileFeatureLike[]=[];
  const longitude=(a:number)=>a/16384*360-180;
  const latitude=(b:number)=>Math.atan(Math.sinh(Math.PI*(1-2*b/16384)))*180/Math.PI;
  const byId=new Map(areas.map(a=>[a.id,a]));
  const points=profiles.map(row=>({
    x:((row[1]+180)*16384/360-x)*extent,
    y:((1-Math.asinh(Math.tan(row[2]*Math.PI/180))/Math.PI)*8192-y)*extent,row
  }));
  for(let n=0;n<layer.length;n++){
    const f=layer.feature(n),group:Group={properties:f.properties,geometry:[]};
    groups.push(group);
    for(const poly of classifyRings(f.loadGeometry())){
      const outer=poly[0];
      const center=outer.reduce((p,q)=>[p[0]+q.x,p[1]+q.y],[0,0]);
      const lon=longitude(x+center[0]/outer.length/extent);
      const lat=latitude(y+center[1]/outer.length/extent);
      if(Object.values(studySites).some(({at:[u,v],width,height})=>Math.abs(lon-u)<width&&Math.abs(lat-v)<height))continue;
      if(f.properties.hide_3d||!points.length)group.geometry.push(...poly);
      else shapes.push({poly,group});
    }
  }
  const matched=matchFootprints(shapes,points,extent);
  const add=(geometry:Point[][],properties:Properties)=>output.push({id:undefined,extent,type:3,properties,loadGeometry:()=>geometry});
  for(const shape of shapes){
    const row=matched.get(shape)?.row,area=row&&byId.get(row[5]);
    if(!row||!area||!inside([row[1],row[2]],area)){
      shape.group.geometry.push(...shape.poly);
      continue;
    }
    add(shape.poly,{...shape.group.properties,area:roofId(x+'-'+y,row[0]),
      built:row[3],profile:JSON.stringify(row)});
  }
  for(const {geometry,properties} of groups)if(geometry.length)add(geometry,{...properties,area:'unknown'});
  const layers:Record<string,VectorTileLayerLike>={...tile.layers,building:{name:'building',version:layer.version,extent,
    length:output.length,feature:i=>output[i]}};
  return new Uint8Array(fromVectorTileJs({layers})).buffer;
}
