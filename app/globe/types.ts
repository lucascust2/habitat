export type Country='BR'|'US';
export type LngLat=[lng:number,lat:number];
export type Bbox=[west:number,south:number,east:number,north:number];
export type Ring=LngLat[];
export type Polygon=Ring[];
export type YearValues=Record<string,number>;

export type Segment='condo'|'coop';
export type AreaSample=[price:number,count:number,q1:number,q3:number,sizePrice?:number,sizeCount?:number];
export type ApartmentSample=[price:number,count:number];
export type AreaSamples=Record<string,AreaSample|ApartmentSample>;
type RoofSample=[mid:number,q1:number,q3:number,radius:number];

export interface AreaSource {
  id:string;
  name:string;
  at:LngLat;
  bbox:Bbox;
  polygons:Polygon[];
  samples:AreaSamples;
}

interface BaseRecord {
  id:string;
  name:string;
  country:Country;
  at:LngLat;
  values:YearValues;
  samples?:AreaSamples;
  series?:Record<string,RoofSample>;
  shortNew?:boolean;
}
export interface IndexRecord extends BaseRecord {
  kind:'country'|'metro'|'city';
  area?:string;
  prices?:YearValues;
}
export interface AreaRecord extends BaseRecord {
  kind:'area';
  bbox:Bbox;
  polygons:Polygon[];
  samples:AreaSamples;
  areaId?:string;
  segment?:Segment;
  size?:number;
}
export interface RoofRecord extends BaseRecord {
  kind:'roof';
  parent:AreaRecord;
  size:number;
  built:number;
  height?:number;
  citywide?:boolean;
  validation?:Validation;
}
export interface PlaceRecord extends BaseRecord {
  kind:'place';
  search:string;
}
export type MarketRecord=IndexRecord|AreaRecord|RoofRecord|PlaceRecord;

interface Validation {
  n:number;
  error:number;
  baseline:number;
  pairs:number;
  change:number;
  poolChange:number;
}
export interface Study {
  validation:Validation;
  roofs:Record<string,{at:LngLat;parent:string;size:number;built:number;series:Record<string,RoofSample>}>;
}

export type ProfileRow=[number:number,lng:number,lat:number,built:number,size:number,area:string,annual:number[]];
export type OutlineRow=[height:number,year:number,area:string,ring:Ring];
export type PlaceRow=[code:string,name:string,lng:number,lat:number];

export type Count=[count:number,total:number,...rest:number[]];
type Series=[from:number,to:number,change:number];
type Accuracy=[n:number,mean:number,median:number];
interface Evidence {
  supply:Record<string,number>;
  land:Record<string,[price:number,sales:number]>;
  validation:Record<'prior'|'recent'|'change',Accuracy>;
  profiles:number;
  rates:[from:number,to:number];
  rent:Series;
  construction:Series;
  earnings:Series;
  population:Record<string,number>;
  vacancy?:Record<string,Count>;
}
export interface BrazilEvidence extends Evidence {
  resales:Record<string,Record<string,Count>>;
}
interface UnitedStatesEvidence extends Evidence {
  overlap:number;
  business:Record<string,Count>;
  turnover:Record<string,{all:number;rapid:number;short:number}>;
  localResales?:Record<string,[from:Count,to:Count]>;
}
export interface EvidenceFile {
  BR:BrazilEvidence;
  US:UnitedStatesEvidence;
  apartments:Apartments;
}
export type Apartments=Record<string,Partial<Record<Segment,Record<string,ApartmentSample>>>>;

export interface Loan {
  annual:number;
  down:number;
}
export interface HomeCost {
  size:number;
  benchmark:number;
  price:number;
  payment:number;
  salary:number;
}
export interface Camera {
  center:LngLat;
  zoom:number;
  pitch:number;
  bearing:number;
}
export interface SharedView {
  record:MarketRecord;
  base:number;
  year:number;
  simulation:number|null;
  camera:Camera;
}
