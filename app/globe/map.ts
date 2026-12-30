import maplibregl from 'maplibre-gl';
import type {StyleSpecification,ExpressionSpecification,FillExtrusionLayerSpecification,GeoJSONFeature} from 'maplibre-gl';
import type {Feature,FeatureCollection,Geometry} from 'geojson';
import {need,query} from './dom.ts';
import type {AreaRecord,Camera,IndexRecord,LngLat,MarketRecord,RoofRecord} from './types.ts';
import 'maplibre-gl/dist/maplibre-gl.css';
import {compact,whole} from './locale.ts';
import {t} from './i18n/index.ts';
import {cities,cityOf,cityAt,near} from './cities.ts';
import {Facades} from './facades.ts';
import {tileRequest} from './protocol.ts';
import land from './data/land.json';
import states from './data/states.json';
import {profileRecord,first,roofId,money,unitPrice,homeCost,colorAt,gap,inside,pct,ratio,unknown,tone,marketName,homeSize,studySites,lastYear} from './model.ts';

const collection=(features:Feature[]):FeatureCollection=>({type:'FeatureCollection',features});
const feature=(id:string,geometry:Geometry,properties:Record<string,number>={}):Feature=>({
  type:'Feature',properties:{...properties,id},geometry
});
const tint:ExpressionSpecification=['coalesce',['feature-state','tint'],unknown];
const ramp=(...[zoom,value,...rest]:number[]):ExpressionSpecification=>['interpolate',['linear'],['zoom'],zoom,value,...rest];
const tiles='https://tiles.openfreemap.org/planet';
// A building rises during the year before it was built.
const growth=(built:ExpressionSpecification):ExpressionSpecification=>
  ['max',0,['min',1,['-',['+',1,['coalesce',['feature-state','now'],lastYear]],built]]];
// A tilted camera pushes the whole globe below the middle of its pane.
const maxPitchAt=(zoom:number)=>Math.max(0,Math.min(65,(zoom-4)*22));
// Disputed and sea boundaries stay out.
const adminLine=(level:number):ExpressionSpecification=>
  ['all',['==',['get','admin_level'],level],['!=',['get','maritime'],1],['!=',['get','disputed'],1]];
const extrusion:FillExtrusionLayerSpecification['paint']={
  'fill-extrusion-color':tint,
  'fill-extrusion-vertical-gradient':true,
  'fill-extrusion-opacity':ramp(14,0,15.4,1)
};

// Neighborhood-only areas keep their color at street level.
const flat=(r:AreaRecord)=>!cityOf(r)?.buildings;
const areaShapes=(areas:AreaRecord[])=>collection(areas.map(r=>
  feature(r.id,{type:'MultiPolygon',coordinates:r.polygons},{flat:Number(flat(r))})));

function style(markets:IndexRecord[],areas:AreaRecord[]):StyleSpecification{
  return {
    glyphs:'https://tiles.openfreemap.org/fonts/{fontstack}/{range}.pbf',
    version:8,projection:{type:'globe'},
    sky:{'atmosphere-blend':['interpolate',['linear'],['zoom'],0,1,4,.8,7,0],
      'sky-color':'#091421','horizon-color':'#447aa5','sky-horizon-blend':.55,
      'horizon-fog-blend':.35,'fog-color':'#162d42','fog-ground-blend':.04},
    sources:{
      land:{type:'geojson',data:land,promoteId:'id',maxzoom:6},
      states:{type:'geojson',data:states,promoteId:'id',maxzoom:6},
      markers:{type:'geojson',data:collection(markets.map(r=>feature(r.id,{type:'Point',coordinates:r.at},{start:first(r)||9999}))),promoteId:'id'},
      areas:{type:'geojson',data:areaShapes(areas),promoteId:'id',maxzoom:13},
      street:{type:'vector',url:tiles,promoteId:{building:'area'}}
    },
    layers:[
      // Far out, the background is the land of countries without data.
      {id:'ground',type:'background',paint:{'background-color':['interpolate',['linear'],['zoom'],5,'#27384f',8,'#0e263d']}},
      // Countries stay clickable while their states carry the color.
      {id:'countries',type:'fill',source:'land',paint:{'fill-opacity':0}},
      {id:'state-fill',type:'fill',source:'states',paint:{
        'fill-color':tint,'fill-opacity':ramp(2,.77,4,.65,6,.35,9,.04)}},
      {id:'borders',type:'line',source:'land',maxzoom:9,paint:{'line-color':'#081625','line-width':.9}},
      {id:'selected',type:'line',source:'land',maxzoom:8,paint:{
        'line-color':'#edfffc','line-width':1.7,'line-opacity':['case',['boolean',['feature-state','chosen'],false],1,0]}},
      {id:'parks',type:'fill',source:'street','source-layer':'landcover',minzoom:7,paint:{'fill-color':'#173b3e','fill-opacity':.75}},
      {id:'water',type:'fill',source:'street','source-layer':'water',paint:{'fill-color':'#0a1c32'}},
      {id:'states',type:'line',source:'street','source-layer':'boundary',minzoom:2,maxzoom:11,filter:adminLine(4),
        paint:{'line-color':'#8fa6bd','line-width':ramp(2,.4,5,.8,9,1.2),'line-opacity':.55}},
      {id:'nations',type:'line',source:'street','source-layer':'boundary',maxzoom:11,filter:adminLine(2),
        paint:{'line-color':'#b4c6d8','line-width':ramp(1,.6,5,1.3,9,1.8),'line-opacity':.7}},
      {id:'region-names',type:'symbol',source:'street','source-layer':'place',minzoom:2.5,maxzoom:6,
        filter:['match',['get','class'],['country','state'],true,false],
        layout:{'text-field':['get','name'],'text-font':['Noto Sans Regular'],'text-size':11,'text-padding':12},
        paint:{'text-color':'#c3d0de','text-halo-color':'#102239','text-halo-width':1.2}},
      {id:'roads',type:'line',source:'street','source-layer':'transportation',minzoom:8,paint:{
        'line-width':ramp(8,.4,13,1.4,17,8,20,28),'line-color':'#536578','line-opacity':.63}},
      {id:'area-fill',type:'fill',source:'areas',minzoom:8,maxzoom:14,paint:{'fill-color':tint,'fill-opacity':ramp(8,0,10,.87,13,.66,15,.25,17,.09)}},
      {id:'area-flat',type:'fill',source:'areas',minzoom:14,filter:['==',['get','flat'],1],
        paint:{'fill-color':tint,'fill-opacity':.45}},
      {id:'boundaries',type:'line',source:'areas',minzoom:8.5,paint:{
        'line-color':'#081523','line-width':ramp(9,.75,12,1.6,15,3)}},
      {id:'area-focus',type:'line',source:'areas',minzoom:9,paint:{'line-color':'#ffffff','line-width':ramp(9,1.6,12,2.5,15,4),
        'line-opacity':['case',['boolean',['feature-state','chosen'],false],1,
          ['boolean',['feature-state','hover'],false],.55,0]}},
      {id:'street-names',type:'symbol',source:'street','source-layer':'transportation_name',minzoom:13,
        layout:{'symbol-placement':'line','text-field':['get','name'],'text-font':['Noto Sans Regular'],
          'text-size':12,'symbol-spacing':430,'text-padding':14},
        paint:{'text-color':'#e5edf6','text-halo-color':'#071729','text-halo-width':1.6}},
      {id:'buildings',type:'fill-extrusion',source:'street','source-layer':'building',minzoom:14,
        filter:['!=',['get','hide_3d'],true],paint:{...extrusion,
          'fill-extrusion-height':['*',['coalesce',['get','render_height'],4],growth(['coalesce',['get','built'],0])],
          'fill-extrusion-base':['coalesce',['get','render_min_height'],0]}},
      {id:'places',type:'symbol',source:'street','source-layer':'place',minzoom:6,maxzoom:15,
        layout:{'text-field':['get','name'],'text-font':['Noto Sans Regular'],'text-size':12,'text-padding':22},
        paint:{'text-color':'#e6ebf1','text-halo-color':'#102239','text-halo-width':1.5}},
      {id:'markets',type:'circle',source:'markers',minzoom:1.7,paint:{
        'circle-color':'#02060c','circle-radius':ramp(2,1.2,4,2,9,3,12,3.5),
        'circle-opacity':ramp(1.7,0,2,1,11,1,13,0)}}
    ]
  };
}

const outlines:Record<keyof typeof studySites,()=>Promise<typeof import('./data/pinheiros.json')>>={
  pinheiros:()=>import('./data/pinheiros.json'),
  brooklyn:()=>import('./data/brooklyn.json')
};

const stateShapes=states.features.map(({geometry,properties})=>{
  const polygons=(geometry.type==='Polygon'?[geometry.coordinates]:geometry.coordinates) as AreaRecord['polygons'];
  const points=polygons.flatMap(rings=>rings[0]);
  const lng=points.map(p=>p[0]),lat=points.map(p=>p[1]);
  const bbox:AreaRecord['bbox']=[Math.min(...lng),Math.min(...lat),Math.max(...lng),Math.max(...lat)];
  return {...properties,polygons,bbox};
});

// A state has no series of its own: it shows the middle of its cities.
function median(values:number[]){
  const sorted=[...values].sort((a,b)=>a-b),half=sorted.length>>1;
  return sorted.length%2?sorted[half]:(sorted[half-1]+sorted[half])/2;
}

const priority=(r:MarketRecord)=>Number(r.kind==='country');
// Only cities with neighborhoods and buildings to open are pointed out on the map.
const mapped=(catalog:Catalog)=>catalog.cities.filter(r=>cityOf(r));

export interface Catalog {
  all:MarketRecord[];
  countries:IndexRecord[];
  cities:IndexRecord[];
  areas:AreaRecord[];
  byId:Map<string,MarketRecord>;
  roofs:RoofRecord[];
}
export interface AtlasEvents {
  syncing():boolean;
  error(error:unknown):void;
  move(view:Atlas):void;
  end(view:Atlas,arrival:boolean):void;
  choose(record:MarketRecord,stay?:boolean):void;
  blank(zoom:number):void;
}
export interface AtlasState {
  chosen:MarketRecord;
  base:number;
  year:number;
  simulation:number|null;
  comparing:boolean;
}

// MapLibre accepts any elevation source here, but types it as its Terrain class.
interface ElevatedTransform {
  locationToScreenPoint(at:maplibregl.LngLat,terrain?:{getElevationForLngLat(at:maplibregl.LngLat,transform:unknown):number;getElevationForLngLatZoom(at:maplibregl.LngLat,zoom:number):number}):{x:number;y:number};
}

export class Atlas {
  node:HTMLElement;
  catalog:Catalog;
  events:AtlasEvents;
  map:maplibregl.Map;
  pins=new Map<string,HTMLButtonElement>();
  ready=false;
  history=new Set<string>();
  roofs=new Map<string,Map<string,number>>();
  local=new Map<string,RoofRecord>();
  dirty=true;
  cache=new Map<string,string|number>();
  observer:ResizeObserver;
  forwardWheel:(event:WheelEvent)=>void;
  state?:AtlasState;
  details?:Facades;
  plan:{key:string}|null=null;
  hovered:AreaRecord|null=null;
  members:{id:string;name:string;cities:IndexRecord[]}[];
  constructor(node:HTMLElement,catalog:Catalog,events:AtlasEvents,initial:Camera){
    this.node=node;
    this.catalog=catalog;
    this.events=events;
    this.members=stateShapes.map(state=>({id:state.id,name:state.name,
      cities:catalog.cities.filter(r=>r.country===state.country&&first(r)&&inside(r.at,state))}));
    this.map=new maplibregl.Map({
      container:query<HTMLElement>('.map',node),style:style(mapped(catalog),catalog.areas),
      ...initial,maxZoom:18.5,minZoom:.1,maxPitch:65,
      transformCameraUpdate:({zoom,pitch})=>({pitch:Math.min(pitch,maxPitchAt(zoom))}),
      transformRequest:tileRequest,attributionControl:false,renderWorldCopies:false,
      canvasContextAttributes:{antialias:true},fadeDuration:200,refreshExpiredTiles:true
    });
    const m=this.map;
    // Price tags sit above the canvas. Keep wheel gestures on the same map.
    this.forwardWheel=e=>{
      e.preventDefault();
      m.getCanvas().dispatchEvent(new WheelEvent('wheel',e));
    };
    query('.pins',node).addEventListener('wheel',this.forwardWheel,{passive:false});
    this.observer=new ResizeObserver(()=>m.resize());
    m.on('sourcedata',e=>{
      if('sourceId' in e&&e.sourceId==='street'&&e.sourceDataType==='content')this.dirty=true;
    });
    m.on('idle',()=>{
      this.plan=null;
      if(this.dirty&&this.ready&&this.state){
        this.dirty=false;
        this.collect();
        this.paint();
      }else this.labels();
    });
    this.observer.observe(node);
    m.on('error',e=>events.error(e.error));
    m.on('style.load',()=>{
      this.ready=true;
      this.cache.clear();
      this.details??=new Facades();
      this.details.year=this.state?.year??lastYear;
      m.addLayer(this.details,'places');
      this.areasChanged();
      this.dates();
    });
    // A long jump can finish before the renderer switches between globe and Mercator.
    m.on('projectiontransition',()=>{
      this.plan=null;
      this.labels();
    });
    m.on('move',()=>{
      this.plan=null;
      this.labels();
      events.move(this);
    });
    m.on('moveend',e=>{
      this.dirty=true;
      this.flatten();
      if(events.syncing())return;
      this.paint();
      this.dates();
      events.end(this,'arrival' in e);
    });
    m.on('mousemove',e=>{
      if(!this.ready||m.isMoving())return;
      const point=e.lngLat.toArray();
      const match=(m.getZoom()>=9&&catalog.areas.find(r=>inside(point,r)))||null;
      m.getCanvas().style.cursor=match?'pointer':'';
      this.hover(match);
      m.getCanvas().title=match?marketName(match):this.stateTitle(e.point);
    });
    const leave=()=>{this.hover(null);m.getCanvas().title=''};
    m.on('mouseout',leave);
    m.on('movestart',leave);
    m.on('click',e=>{
      const z=m.getZoom();
      const point=e.lngLat.toArray();
      const area=z>=9&&catalog.areas.find(c=>inside(point,c));
      // The city dots are small, so give them a margin around the pointer.
      const near:[[number,number],[number,number]]=[[e.point.x-6,e.point.y-6],[e.point.x+6,e.point.y+6]];
      const marker=z<13?[...(z>=1.7?m.queryRenderedFeatures(near,{layers:['markets']}):[]),
        ...(z<9?m.queryRenderedFeatures(e.point,{layers:['countries']}):[])]
        .find(f=>catalog.byId.has(f.properties.id)):undefined;
      const match=marker&&catalog.byId.get(marker.properties.id);
      const local=cityAt(point);
      const streets=z>=14&&(local?.buildings??true);
      if(streets){
        const layers=[...this.history,'buildings'].filter(id=>m.getLayer(id));
        const hit=layers.length&&m.queryRenderedFeatures(e.point,{layers})[0];
        if(hit){
          const roof=hit.properties.profile?this.fromFeature(hit.properties):catalog.byId.get(hit.properties.id);
          if(roof?.kind==='roof')return events.choose(roof,true);
          return events.blank(z);
        }
      }
      if(area)events.choose(area,true);
      else if(match)events.choose(match,z>8);
      else events.blank(streets?z:0);
    });
    m.on('webglcontextlost',()=>{
      this.ready=false;
      events.error(new Error('Graphics context lost'));
    });
  }
  areasChanged(){
    if(!this.ready)return;
    need(this.map.getSource<maplibregl.GeoJSONSource>('areas'),'areas').setData(areaShapes(this.catalog.areas));
    this.cache.clear();
    this.plan=null;
    this.dirty=true;
    this.flatten();
    this.paint();
  }
  flatten(){
    if(!this.ready)return;
    const visibility=cityAt(this.map.getCenter().toArray())?.buildings===false?'none':'visible';
    if(this.changed('streetBuildings',visibility))this.map.setLayoutProperty('buildings','visibility',visibility);
  }
  stateTitle(point:maplibregl.Point){
    if(!this.state||this.map.getZoom()>=9)return '';
    const id=this.map.queryRenderedFeatures(point,{layers:['state-fill']})[0]?.properties.id;
    const state=this.members.find(s=>s.id===id);
    if(!state)return '';
    const {value,cities}=this.stateGap(state.cities);
    return cities?t.map.state(state.name,pct(value),cities):state.name+' · '+t.panel.noData;
  }
  stateGap(cities:IndexRecord[]){
    const {year,simulation}=need(this.state,'map state');
    const values=cities.map(r=>gap(r,first(r),year,simulation)).filter(v=>v!==null);
    return {value:values.length?median(values):null,cities:values.length};
  }
  hover(area:AreaRecord|null){
    if(this.hovered===area)return;
    if(this.hovered)this.map.setFeatureState({source:'areas',id:this.hovered.id},{hover:false});
    if(area)this.map.setFeatureState({source:'areas',id:area.id},{hover:true});
    this.hovered=area;
  }
  // True when the value differs from what was last sent to the renderer.
  changed(key:string,value:string|number){
    if(this.cache.get(key)===value)return false;
    this.cache.set(key,value);
    return true;
  }
  fromFeature({area,profile,render_height}:GeoJSONFeature['properties']){
    const chosen=need(this.state,'map state').chosen;
    const r=chosen.id===area?chosen:this.local.get(area)||
      profileRecord(area.split('-').slice(1,3).join('-'),JSON.parse(profile),this.catalog.byId);
    if(r?.kind==='roof')r.height=render_height||4;
    return r;
  }
  collect(){
    const visible=new Map<string,RoofRecord>(),m=this.map;
    if(m.getZoom()>=14){
      const bounds=m.getBounds();
      for(const f of m.querySourceFeatures('street',{sourceLayer:'building',filter:['has','profile']})){
        if(visible.has(f.properties.area))continue;
        const r=this.fromFeature(f.properties);
        if(r?.kind==='roof'&&bounds.contains(r.at))visible.set(r.id,r);
      }
    }
    for(const id of this.local.keys())if(!visible.has(id)){
      this.cache.delete(id);
      m.removeFeatureState({source:'street',sourceLayer:'building',id});
    }
    this.local=visible;
  }
  async dates(){
    const m=this.map;
    if(!this.ready||m.getZoom()<12)return;
    const {lng,lat}=m.getCenter();
    for(const [name,load] of Object.entries(outlines)){
      const {at}=studySites[name as keyof typeof studySites];
      if(!this.catalog.roofs.some(r=>r.id.startsWith('roof-'+name+'-'))||this.history.has(name)||Math.abs(lng-at[0])>.12||Math.abs(lat-at[1])>.12)continue;
      this.history.add(name);
      try{
        const {default:rows}=await load();
        if(!this.ready){this.history.delete(name);return}
        const ids=new Map<string,number>();
        const data=collection(rows.map(([height,year,area,coords],i)=>{
          const key=roofId(name,i);
          const id=this.catalog.byId.has(key)?key:area||'unknown';
          const item=id===key?this.catalog.byId.get(id):undefined;
          if(item?.kind==='roof')item.height=Math.max(3,height);
          ids.set(id,year);
          return feature(id,{type:'Polygon',coordinates:[[...coords,coords[0]]]},{height,year});
        }));
        this.plan=null;
        this.roofs.set(name,ids);
        m.addSource(name,{type:'geojson',data,promoteId:'id',maxzoom:16});
        m.addLayer({id:name,type:'fill-extrusion',source:name,minzoom:14,paint:{
          ...extrusion,'fill-extrusion-height':['*',['max',3,['get','height']],growth(['get','year'])]}},'architecture');
        need(this.details,'building details').addSample(name,rows,at);
        this.cache.clear();
        this.paint();
      }catch(e){
        this.history.delete(name);
        this.events.error(e);
      }
    }
  }
  paint(){
    if(!this.ready||!this.state)return;
    const {year,simulation,chosen}=this.state;
    const zoom=this.map.getZoom();
    const center=this.map.getCenter();
    if(this.changed('markerYear',Math.floor(year)))this.map.setFilter('markets',['<=',['get','start'],Math.floor(year)]);
    const local=zoom>=12&&!Number.isInteger(year);
    const records=local?this.catalog.areas:this.catalog.all;
    for(const r of records){
      if(local&&(Math.abs(r.at[0]-center.lng)>.32||Math.abs(r.at[1]-center.lat)>.32))continue;
      const selected=r.id===((chosen.kind==='area'&&chosen.areaId)||chosen.id);
      const city=r.kind==='area'?cityOf(r):undefined;
      const aggregate=city&&first(r)&&chosen.id===city.market&&year<city.from;
      const shown=aggregate||selected?chosen:r;
      const tint=colorAt(shown,first(shown),year,simulation);
      if(!this.changed(r.id,tint+selected))continue;
      const source=r.kind==='country'?'land':r.kind==='area'?'areas':'markers';
      this.map.setFeatureState({source,id:r.id},{tint,chosen:selected});
    }
    for(const state of this.members){
      const color=tone(this.stateGap(state.cities).value);
      if(this.changed(state.id,color))this.map.setFeatureState({source:'states',id:state.id},{tint:color});
    }
    for(const [id,r] of this.local){
      const tint=colorAt(r,first(r),year,simulation);
      const now=year>=r.built?lastYear:year<=r.built-1?0:year;
      if(this.changed(id,tint+now))this.map.setFeatureState({source:'street',sourceLayer:'building',id},{tint,now});
    }
    for(const name of this.history){
      if(!this.map.getLayer(name)||this.map.getZoom()<13)continue;
      if(this.changed(name,Math.ceil(year)))this.map.setFilter(name,['<=',['get','year'],Math.ceil(year)]);
      for(const [id,built] of need(this.roofs.get(name),name)){
        const item=this.catalog.byId.get(id);
        const roof=item?.kind==='roof';
        const tint=roof?colorAt(item,first(item),year,simulation):unknown;
        const now=roof&&built!==Math.ceil(year)?lastYear:year;
        if(this.changed(name+id,tint+now))this.map.setFeatureState({source:name,id},{tint,now});
      }
    }
    this.labels();
  }
  labels(){
    if(!this.ready||!this.state)return;
    const {base,year,simulation,chosen}=this.state;
    const m=this.map,z=m.getZoom(),center=m.getCenter();
    const w=this.node.clientWidth,h=this.node.clientHeight;
    const small=w<580;
    const at=center.toArray();
    const areas=z>=9&&cities.some(c=>near(at,c,.3));
    const streets=z>=14&&(cityAt(at)?.buildings??true);
    const planKey=[w,h,chosen.id,base,Math.floor(year),Math.ceil(year),this.catalog.areas.length].join('/');
    if(this.plan?.key===planKey){
      for(const [id,el] of this.pins)this.write(el,id===chosen.id?chosen:need(this.local.get(id)||this.catalog.byId.get(id),id));
      return;
    }
    this.plan={key:planKey};
    const buildings=chosen.kind==='roof';
    const districts=chosen.kind==='area'&&chosen.areaId?this.catalog.areas.map(a=>a.id===chosen.areaId?chosen:a):this.catalog.areas;
    const candidates:MarketRecord[]=streets?[...this.catalog.roofs,...this.local.values()]:areas?(buildings?districts:
      (chosen.kind==='area'?districts:[chosen,...districts])):z>=2?[...mapped(this.catalog),...this.catalog.countries]:this.catalog.countries;
    const positions:{x:number;y:number}[]=[],visible=new Set<string>();
    const limit=small?5:10;
    const distance=(r:MarketRecord)=>(r.at[0]-center.lng)**2+(r.at[1]-center.lat)**2;
    const radius=1400/2**Math.min(15,z)+.03;
    const list=candidates.filter(r=>{
      if(z<6)return true;
      if(!('bbox' in r))return distance(r)<radius**2;
      const [west,south,east,north]=r.bbox;
      return west<=center.lng+radius&&east>=center.lng-radius&&south<=center.lat+radius&&north>=center.lat-radius;
    });
    // Fixed ordering keeps the same labels in both panes while panning.
    list.sort((a,b)=>Number(b.id===chosen.id)-Number(a.id===chosen.id)||priority(b)-priority(a)||distance(a)-distance(b));
    for(const r of list){
      if(positions.length>=limit)break;
      const change=gap(r,first(r),year,simulation);
      if(change==null&&(r!==chosen||r.kind==='roof'))continue;
      const [lng,lat]=r.at, rad=Math.PI/180;
      if(z<5&&Math.sin(lat*rad)*Math.sin(center.lat*rad)+Math.cos(lat*rad)*Math.cos(center.lat*rad)*Math.cos((lng-center.lng)*rad)<.29)continue;
      // Keep a price tag over the visible part of each neighborhood.
      let anchor=r.at;
      if(r.kind==='area'&&z>13.5){
        for(const weight of [1,.85,.65,.45,.25]){
          const candidate:LngLat=[lng+(center.lng-lng)*weight,lat+(center.lat-lat)*weight];
          if(inside(candidate,r)){anchor=candidate;break}
        }
      }
      // MapLibre's regular project() anchors at street level.
      const height=r.kind==='roof'?r.height:undefined;
      const transform:Partial<ElevatedTransform>=m.transform;
      const terrain={getElevationForLngLat:()=>height??0,getElevationForLngLatZoom:()=>height??0};
      const {x,y}=height&&transform.locationToScreenPoint?
        transform.locationToScreenPoint(maplibregl.LngLat.convert(anchor),terrain):
        m.project(anchor);
      const dx=w<=600?74:86;
      const below=r===chosen&&y<(this.state.comparing?84:60);
      if(x<dx||x>w-dx||y<(r===chosen?0:small?84:90)||y>h-24)continue;
      if(this.node.id==='before'&&x<505&&y>h-112&&h>350&&r!==chosen)continue;
      if(r!==chosen&&x>w-dx-55&&Math.abs(y-h/2)<120)continue;
      if(positions.some(p=>Math.abs(x-p.x)<dx*2+10&&Math.abs(y-p.y)<74))continue;
      positions.push({x,y});
      visible.add(r.id);
      let el=this.pins.get(r.id);
      if(!el){
        el=document.createElement('button');
        el.className='tag';
        el.innerHTML='<strong></strong><span></span><b></b><small></small>';
        el.onclick=()=>this.events.choose(r);
        query('.pins',this.node).append(el);
        this.pins.set(r.id,el);
      }
      el.classList.toggle('below',below);
      el.style.transform='translate3d('+x+'px,'+y+'px,0) translate(-50%,'+(below?'0':'-100%')+')';
      this.write(el,r);
    }
    for(const [id,el] of this.pins)if(!visible.has(id)){el.remove();this.pins.delete(id)}
  }
  write(el:HTMLButtonElement,r:MarketRecord){
    const {base,year,simulation,chosen}=need(this.state,'map state');
    const range=simulation!==null&&simulation>0?([0,1] as const).map(side=>gap(r,first(r),year,simulation,side)):null;
    const change=range?.[0]!=null&&range[1]!=null&&range[0]!==range[1]?t.panel.range(whole(range[0]),whole(range[1])+'%'):pct(gap(r,first(r),year,simulation));
    const name=marketName(r);
    const showName=r.kind==='area'&&(this.map.getZoom()<14||flat(r));
    const heading=[showName?name:'',r.kind==='roof'&&r.shortNew?t.panel.builtShort(r.built):'',first(r)&&first(r)!==base?first(r)+'–'+Math.round(year):''].filter(Boolean).join(' · ');
    const header=query('strong',el),priceNode=query('span',el),changeNode=query('b',el);
    if(header.hidden===Boolean(heading))header.hidden=!heading;
    if(header.textContent!==heading)header.textContent=heading;
    const start=first(r);
    const value=ratio(r,start,year,simulation);
    const total=(side?:0|1)=>homeSize(r)*r.values[start]*need(ratio(r,start,year,simulation,side),r.id);
    const price=r.kind==='roof'?(!value?'':range?money(r,total(0),compact)+'–'+compact(total(1)):money(r,total())):
      r.kind==='area'?(value?unitPrice(r,r.values[start]*value):showName?'':name):
      r.kind==='metro'?r.name.split(', ')[0]:r.id==='US'&&this.node.clientWidth<580?t.places.usShort:name;
    el.style.setProperty('--tone',colorAt(r,first(r),year,simulation));
    el.classList.toggle('selected',r.id===chosen.id);
    const income=query('small',el),needed=this.income(r);
    if(income.hidden===Boolean(needed))income.hidden=!needed;
    if(income.textContent!==needed)income.textContent=needed;
    if(priceNode.textContent!==price)priceNode.textContent=price;
    if(changeNode.textContent!==change)changeNode.textContent=change;
    const source=r.kind==='area'?cityOf(r)?.value:undefined;
    el.title=name+' · '+change+(source&&source!=='declared'?' · '+t.values[source]:'');
    el.setAttribute('aria-label',name+' · '+price+' · '+change);
  }
  // Income to buy the selected home with the minimum down payment.
  income(r:MarketRecord){
    const {base,year,simulation,chosen,comparing}=need(this.state,'map state');
    if(!comparing||r.id!==chosen.id)return '';
    const sides=simulation===null?[homeCost(r,base,year)]:([0,1] as const).map(side=>homeCost(r,base,year,simulation,side));
    const [low,high=low]=sides;
    if(!low||!high)return '';
    const value=low.salary===high.salary?money(r,low.salary):money(r,low.salary,compact)+'–'+compact(high.salary);
    return t.panel.incomeNeeded(value);
  }
  set(state:AtlasState){
    const old=this.state;
    this.state=state;
    if(this.details)this.details.year=state.year;
    if(!old||state.chosen!==old.chosen||state.year!==old.year||state.base!==old.base||state.simulation!==old.simulation||state.comparing!==old.comparing)this.paint();
  }
  destroy(){
    this.ready=false;
    this.observer.disconnect();
    query('.pins',this.node).removeEventListener('wheel',this.forwardWheel);
    this.map.remove();
    query('.pins',this.node).replaceChildren();
  }
}
