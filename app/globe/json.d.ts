declare module '*/data/markets.json' {
  const rows:import('./types.ts').IndexRecord[];
  export default rows;
}
declare module '*/data/sp.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/ny.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/rio.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/bh.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/recife.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/fortaleza.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/chicago.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/philadelphia.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/washington.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/milwaukee.json' {
  const rows:import('./types.ts').AreaSource[];
  export default rows;
}
declare module '*/data/history.json' {
  const samples:Record<string,import('./types.ts').AreaSamples>;
  export default samples;
}
declare module '*/data/evidence.json' {
  const evidence:import('./types.ts').EvidenceFile;
  export default evidence;
}
declare module '*/data/pinheiros-study.json' {
  const study:import('./types.ts').Study;
  export default study;
}
declare module '*/data/brooklyn-study.json' {
  const study:import('./types.ts').Study;
  export default study;
}
declare module '*/data/pinheiros.json' {
  const rows:import('./types.ts').OutlineRow[];
  export default rows;
}
declare module '*/data/brooklyn.json' {
  const rows:import('./types.ts').OutlineRow[];
  export default rows;
}
declare module '*/data/places.json' {
  const rows:import('./types.ts').PlaceRow[];
  export default rows;
}
declare module '*/data/tiles.json' {
  const manifest:Record<string,number>;
  export default manifest;
}
declare module '*/data/states.json' {
  const states:import('geojson').FeatureCollection<import('geojson').Polygon|import('geojson').MultiPolygon,{id:string;name:string;country:string}>;
  export default states;
}
declare module '*/data/land.json' {
  const land:import('geojson').FeatureCollection;
  export default land;
}
