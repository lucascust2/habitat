// Architectural details are illustrative. The native extrusion still owns the
// footprint, height, price color, depth and hit testing. One instance per wall.
import type {Map as AtlasMap,CustomLayerInterface,CustomRenderMethodInput,MapGeoJSONFeature} from 'maplibre-gl';
import type {LngLat,OutlineRow} from './types.ts';
import {need} from './dom.ts';
import {lastYear} from './model.ts';

interface Walls {
  ox:number;
  oy:number;
  scale:number;
  west:number;
  east:number;
  north:number;
  south:number;
  walls:Float32Array;
  roofs:Float32Array;
}
interface Buffer {
  vao:WebGLVertexArrayObject;
  buffer:WebGLBuffer;
  count:number;
}
interface Block {
  data:Walls;
  source?:string;
  center?:ReturnType<AtlasMap['getCenter']>;
  started?:number|null;
  walls?:Buffer|null;
  roofs?:Buffer|null;
}
type Bounds={contains(at:LngLat):boolean};

const radians=Math.PI/180;
const mercator=([x,y]:number[])=>[(x+180)/360,.5-Math.asinh(Math.tan(y*radians))/(2*Math.PI)];
const stride=8;

export function block(origin:number[]){
  const [ox,oy]=mercator(origin);
  const scale=2*Math.PI*6371008.8*Math.cos(origin[1]*radians);
  const walls:number[]=[],roofs:number[]=[];
  let west=Infinity,east=-Infinity,north=-Infinity,south=Infinity;
  function add(coords:number[][],base:number,height:number,year=0,courtyard=false,fixtures=true){
    if(coords.length<3||height<=base)return;
    const points=coords.map(coord=>{
      west=Math.min(west,coord[0]);
      east=Math.max(east,coord[0]);
      north=Math.max(north,coord[1]);
      south=Math.min(south,coord[1]);
      const [x,y]=mercator(coord);
      return [(x-ox)*scale,(y-oy)*scale];
    });
    let area=0,cx=0,cy=0,longest=0,axis:number[]=[0,0];
    for(let i=0;i<points.length;i++){
      const [x,y]=points[i],[u,v]=points[(i+1)%points.length];
      const cross=x*v-y*u;
      area+=cross;
      cx+=(x+u)*cross;
      cy+=(y+v)*cross;
      const length=Math.hypot(u-x,v-y);
      if(length>longest){axis=[(u-x)/length,(v-y)/length];longest=length}
    }
    if(Math.abs(area)<2)return;
    cx/=3*area;
    cy/=3*area;
    // Mercator Y grows south. Keep the interior to the right of every edge.
    if((area<0)!==courtyard)points.reverse();
    const seed=Math.abs(Math.round((ox+cx/scale)*1e7+(oy+cy/scale)*1.7e7))%997;
    let clearance=Infinity,inside=false;
    for(let i=0;i<points.length;i++){
      const [x,y]=points[i],[u,v]=points[(i+1)%points.length];
      const dx=u-x,dy=v-y,d2=dx*dx+dy*dy;
      if(d2<.01)continue;
      walls.push(x,y,u,v,base,height,year,seed);
      if((y>cy)!==(v>cy)&&cx<x+dx*(cy-y)/dy)inside=!inside;
      const t=Math.max(0,Math.min(1,((cx-x)*dx+(cy-y)*dy)/d2));
      clearance=Math.min(clearance,Math.hypot(cx-x-t*dx,cy-y-t*dy));
    }
    // Place a small service enclosure only where it fits within the outline.
    if(!fixtures||!inside||courtyard||height<6||clearance<2.1||seed%5===0)return;
    if(clearance<4&&seed%3!==1)return;
    const size=Math.min(clearance*.7,2.65+seed%6*.54);
    roofs.push(cx,cy,axis[0]*size,axis[1]*size,height,Math.min(2.6,size*.7),year,seed);
  }
  return {add,finish:():Walls=>({ox,oy,scale,west,east,north,south,walls:new Float32Array(walls),roofs:new Float32Array(roofs)})};
}

// Translate in double precision before sending local metre coordinates to WebGL.
export function localMatrix(matrix:ArrayLike<number>,{ox,oy,scale}:Pick<Walls,'ox'|'oy'|'scale'>){
  const out=new Float32Array(16);
  for(let i=0;i<12;i++)out[i]=matrix[i]/scale;
  for(let i=0;i<4;i++)out[12+i]=matrix[i]*ox+matrix[4+i]*oy+matrix[12+i];
  return out;
}

// Passes draw projected shadows, glazing, roof rims and service enclosures.
// Wall instances store [start, end] and [base, height, year, seed].
// Fixtures store [centre, half-axis] and [roof height, rise, year, seed].
const vertex=`#version 300 es
layout(location=0) in vec4 edge;
layout(location=1) in vec4 info;
uniform mat4 matrix;
uniform float year;
uniform highp int pass;
out vec2 uv;
flat out vec4 style;
void main(){
  float growth=clamp(year-info.z+1.,0.,1.);
  if(growth==0.){gl_Position=vec4(2.,2.,2.,1.);return;}
  int face=gl_VertexID/6;
  int k=gl_VertexID%6;
  vec2 corner=vec2(k==1||k==3||k==4,k==2||k==4||k==5);
  vec2 ab=edge.zw-edge.xy;
  vec2 inward=normalize(vec2(-ab.y,ab.x));
  float h=info.y*growth;
  vec3 pos=vec3(edge.xy+ab*corner.x,mix(info.x,h,corner.y));
  float seed=info.w;
  float floors=max(1.,round((info.y-info.x)/3.15));
  float cols=max(1.,round(length(ab)/(2.5+mod(seed,4.)*.43)));
  uv=corner*vec2(cols,floors);
  style=vec4(seed,cols,floors,growth);
  if(pass==0){
    vec2 shadowDir=vec2(.54,.34);
    if(dot(inward,shadowDir)>0.||info.x>0.){gl_Position=vec4(2.,2.,2.,1.);return;}
    pos.xy+=shadowDir*pos.z;
    pos.z=0.;
  }else if(pass==1){
    if(length(ab)<1.8||h-info.x<2.5){gl_Position=vec4(2.,2.,2.,1.);return;}
  }else if(pass==2){
    pos.xy+=inward*corner.y*.86;
    pos.z=h+.07;
    uv=corner;
  }else{
    // A shallow roof box, aligned with the longest edge of the building.
    vec2 a=edge.zw,b=vec2(-a.y,a.x)*.72;
    vec2 p=corner*2.-1.;
    vec2 offset=face==0?a*p.x-b:face==1?b*p.x+a:face==2?-a*p.x+b:face==3?-b*p.x-a:a*p.x+b*p.y;
    float rise=info.y*(face==4?1.:corner.y);
    if(face==5){offset=a*p.x+b*p.y+vec2(.54,.34)*info.y;rise=.08;}
    pos=vec3(edge.xy+offset,(info.x+rise)*growth);
    uv=corner;
    style.y=float(face);
    style.z=face==4?1.:.58+dot(normalize(offset),vec2(-.15,-.1));
  }
  gl_Position=matrix*vec4(pos,1.);
  // Bring the detail just ahead of the matching native surface.
  if(pass!=0)gl_Position.z-=.014;
}`;

const fragment=`#version 300 es
precision highp float;
in vec2 uv;
flat in vec4 style;
uniform highp int pass;
uniform float fade;
out vec4 pixel;
float randomCell(vec2 p){
  vec3 q=fract(vec3(p.xyx)*vec3(.1031,.1030,.0973));
  q+=dot(q,q.yzx+33.33);
  return fract((q.x+q.y)*q.z);
}
void main(){
  float alpha=fade*style.w;
  vec3 ink=vec3(.035,.078,.135);
  vec3 color=ink;
  if(pass==0){
    alpha*=.40;
  }else if(pass==1){
    vec2 width=fwidth(uv);
    vec2 p=fract(uv);
    float seed=style.x;
    float variant=mod(seed,3.);
    float gap=variant==0. ? .06 : variant==1. ? .16 : .23;
    vec2 pane=abs(p-vec2(.5,.53))-vec2(.5-gap,variant==2. ? .32 : .27);
    vec2 border=1.-smoothstep(-width*.5,width*.5,pane);
    float glass=border.x*border.y;
    float noise=randomCell(floor(uv)+seed);
    float mullion=1.-smoothstep(.018,.018+width.x*.5,abs(p.x-.5));
    float reveal=1.-smoothstep(.025,.025+width.y*.5,abs(p.y-.95));
    float reflection=smoothstep(.18,.84,p.y);
    color=mix(ink,vec3(.44,.66,.78),reflection*(.15+noise*.58));
    if(noise>.972)color=mix(vec3(.64,.47,.31),vec3(.76,.69,.55),reflection);
    float detail=1.-smoothstep(.32,.85,max(width.x,width.y));
    alpha*=detail*mix(.09+.20*reveal,noise>.972 ? .52 : .69,glass*(1.-.7*mullion));
  }else if(pass==2){
    float rim=1.-smoothstep(.42,.74,uv.y);
    color=mix(ink,vec3(.91,.97,1.),rim);
    alpha*=.43;
  }else{
    float trim=step(.43,max(abs(uv.x-.5),abs(uv.y-.5)));
    color=mix(vec3(.56,.66,.73),vec3(.84,.9,.93),trim)*style.z;
    if(style.y==4.&&mod(style.x,2.)==0.){
      float vent=smoothstep(.18,.22,length((fract(uv*vec2(2.,1.))-.5)*vec2(1.,1.35)));
      color=mix(ink,color,vent);
    }
    if(style.y==5.){color=ink;alpha*=.52;}
    else alpha*=.93;
  }
  pixel=vec4(color*alpha,alpha);
}`;

function program(gl:WebGL2RenderingContext){
  const result=gl.createProgram();
  for(const [type,source] of [[gl.VERTEX_SHADER,vertex],[gl.FRAGMENT_SHADER,fragment]] as const){
    const shader=need(gl.createShader(type),'shader');
    gl.shaderSource(shader,source);
    gl.compileShader(shader);
    gl.attachShader(result,shader);
    gl.deleteShader(shader);
    if(!gl.getShaderParameter(shader,gl.COMPILE_STATUS)){
      const error=gl.getShaderInfoLog(shader);
      gl.deleteProgram(result);
      throw new Error(error??'Shader failed');
    }
  }
  gl.linkProgram(result);
  if(!gl.getProgramParameter(result,gl.LINK_STATUS)){
    const error=gl.getProgramInfoLog(result);
    gl.deleteProgram(result);
    throw new Error(error??'Shader failed');
  }
  return result;
}

function upload(gl:WebGL2RenderingContext,data:Float32Array):Buffer{
  const vao=need(gl.createVertexArray(),'vertex array'),buffer=need(gl.createBuffer(),'buffer');
  gl.bindVertexArray(vao);
  gl.bindBuffer(gl.ARRAY_BUFFER,buffer);
  gl.bufferData(gl.ARRAY_BUFFER,data,gl.STATIC_DRAW);
  for(let i=0;i<2;i++){
    gl.vertexAttribPointer(i,4,gl.FLOAT,false,stride*4,i*16);
    gl.enableVertexAttribArray(i);
    gl.vertexAttribDivisor(i,1);
  }
  gl.bindVertexArray(null);
  return {vao,buffer,count:data.length/stride};
}

// Partition the dated samples so a close camera does not draw the whole district.
const samples=new WeakMap<OutlineRow[],Walls[]>();
function sampleBlocks(rows:OutlineRow[],center:LngLat){
  const groups=new Map<string,ReturnType<typeof block>>();
  for(const [height,year,,ring] of rows){
    const [x,y]=ring[0];
    const key=Math.floor(x*350)+','+Math.floor(y*350);
    let group=groups.get(key);
    if(!group)groups.set(key,group=block(center));
    group.add(ring,0,Math.max(3,height),year);
  }
  return [...groups.values()].map(group=>group.finish());
}

type StreetFeature=Pick<MapGeoJSONFeature,'properties'|'geometry'>;
export function addStreetFeature(batch:ReturnType<typeof block>,feature:StreetFeature,bounds:Bounds){
  const {render_height:height=4,render_min_height:base=0}=feature.properties;
  const geometry=feature.geometry;
  const polygons=(geometry.type==='Polygon'?[geometry.coordinates]:
    geometry.type==='MultiPolygon'?geometry.coordinates:[]) as LngLat[][][];
  for(const rings of polygons){
    // OpenMapTiles can group thousands of distant outlines in a single feature.
    if(!rings[0]?.length||!bounds.contains(rings[0][0]))continue;
    for(const [i,ring] of rings.entries())batch.add(ring,base,height,feature.properties.built||0,i>0,rings.length===1);
  }
}

export class Facades implements CustomLayerInterface {
  id='architecture';
  type='custom' as const;
  renderingMode='3d' as const;
  blocks=new Map<string,Block>();
  year=lastYear;
  declare map:AtlasMap;
  declare gl:WebGL2RenderingContext;
  program:WebGLProgram|null=null;
  locations:Partial<Record<'matrix'|'year'|'pass'|'fade',WebGLUniformLocation|null>>={};
  task=0;
  dirty=false;
  onAdd(map:AtlasMap,gl:WebGLRenderingContext|WebGL2RenderingContext){
    this.map=map;
    if(!(gl instanceof WebGL2RenderingContext)){
      console.warn('Using standard building surfaces');
      return;
    }
    this.gl=gl;
    map.on('move',this.invalidate);
    map.on('idle',this.refresh);
    this.invalidate();
    try{
      this.program=program(this.gl);
      for(const name of ['matrix','year','pass','fade'] as const)this.locations[name]=gl.getUniformLocation(this.program,name);
    }catch(error){
      this.program=null;
      console.warn('Using standard building surfaces',error);
    }
  }
  addSample(name:string,rows:OutlineRow[],center:LngLat){
    if(!samples.has(rows))samples.set(rows,sampleBlocks(rows,center));
    need(samples.get(rows),name).forEach((data,index)=>this.blocks.set(name+index,{data,source:name}));
    this.map.triggerRepaint();
  }
  invalidate=()=>{
    cancelAnimationFrame(this.task);
    this.dirty=true;
  };
  // Reuse visible vector buildings. Work in small slices after movement settles.
  refresh=()=>{
    if(!this.dirty||!this.program)return;
    this.dirty=false;
    const map=this.map;
    const old=this.blocks.get('street');
    if(map.getZoom()<=15.25){
      if(old)this.release(old);
      this.blocks.delete('street');
      return;
    }
    const bounds=map.getBounds();
    const center=map.getCenter();
    const batch=block(center.toArray());
    const entering=!old?.center||!old.data.walls.length||!bounds.contains(old.center);
    // A shared area id can hide individual polygons in a rendered-feature query.
    const features=map.querySourceFeatures('street',{
      sourceLayer:'building',filter:['!=',['get','hide_3d'],true]
    });
    bounds.extend([bounds.getWest()-.002,bounds.getSouth()-.002]);
    bounds.extend([bounds.getEast()+.002,bounds.getNorth()+.002]);
    let i=0;
    const build=()=>{
      const until=performance.now()+5;
      while(i<features.length){
        addStreetFeature(batch,features[i++],bounds);
        if(performance.now()>until){
          this.task=requestAnimationFrame(build);
          return;
        }
      }
      if(old)this.release(old);
      const animate=entering&&!matchMedia('(prefers-reduced-motion: reduce)').matches;
      this.blocks.set('street',{data:batch.finish(),center,started:animate?performance.now():null});
      map.triggerRepaint();
    };
    this.task=requestAnimationFrame(build);
  };
  render(_:WebGLRenderingContext|WebGL2RenderingContext,{defaultProjectionData}:CustomRenderMethodInput){
    const gl=this.gl;
    const zoom=this.map.getZoom();
    if(zoom<=15.25||!this.program)return;
    const bounds=this.map.getBounds();
    const visible:(Block&{walls:Buffer;roofs:Buffer;matrix:Float32Array;opacity:number})[]=[];
    for(const entry of this.blocks.values()){
      const {data}=entry;
      if(!data.walls.length||data.east<bounds.getWest()-.001||data.west>bounds.getEast()+.001||
        data.north<bounds.getSouth()-.001||data.south>bounds.getNorth()+.001)continue;
      if(!entry.walls||!entry.roofs){
        if(entry.source&&!this.map.isSourceLoaded(entry.source))continue;
        entry.walls=upload(gl,data.walls);
        entry.roofs=upload(gl,data.roofs);
      }
      const opacity=entry.started==null?1:Math.min(1,(performance.now()-entry.started)/240);
      if(opacity<1)this.map.triggerRepaint();
      visible.push(Object.assign(entry,{walls:entry.walls,roofs:entry.roofs,
        matrix:localMatrix(defaultProjectionData.mainMatrix,data),opacity}));
    }
    if(!visible.length)return;
    gl.useProgram(this.program);
    gl.uniform1f(this.locations.year??null,this.year);
    gl.enable(gl.BLEND);
    gl.blendFunc(gl.ONE,gl.ONE_MINUS_SRC_ALPHA);
    for(let pass=0;pass<4;pass++){
      if(pass===3&&zoom<=15.7)break;
      gl.depthMask(pass===3);
      gl.uniform1i(this.locations.pass??null,pass);
      const fade=Math.min(1,zoom-(pass===3?15.7:15.25));
      for(const entry of visible){
        const batch=pass===3?entry.roofs:entry.walls;
        if(!batch.count)continue;
        gl.uniform1f(this.locations.fade??null,fade*entry.opacity);
        gl.uniformMatrix4fv(this.locations.matrix??null,false,entry.matrix);
        gl.bindVertexArray(batch.vao);
        gl.drawArraysInstanced(gl.TRIANGLES,0,pass===3?36:6,batch.count);
      }
    }
    gl.depthMask(true);
    gl.bindVertexArray(null);
  }
  release(entry:Block){
    for(const batch of [entry.walls,entry.roofs])if(batch){
      this.gl.deleteBuffer(batch.buffer);
      this.gl.deleteVertexArray(batch.vao);
    }
  }
  onRemove(map:AtlasMap){
    const gl=this.gl;
    map.off('move',this.invalidate);
    map.off('idle',this.refresh);
    cancelAnimationFrame(this.task);
    for(const entry of this.blocks.values()){
      this.release(entry);
      entry.walls=entry.roofs=null;
    }
    gl?.deleteProgram(this.program);
  }
}
