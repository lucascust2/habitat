const test = require("node:test");
const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const data = name => JSON.parse(readFileSync(join(process.env.HABITAT_DATA||join(__dirname,"globe/data"),name+".json")));
const published=name=>JSON.parse(readFileSync(join(__dirname,"globe/data",name+".json")));
const records=data("markets");
const sp=data("sp"), ny=data("ny");

test("catalog contains unique, usable market anchors and no state aliases", () => {
  assert.equal(new Set(records.map(r=>r.id)).size,records.length);
  for(const [kind,n] of [["country",2],["metro",410],["city",56]]){
    const group=records.filter(r=>r.kind===kind);
    assert.equal(group.length,n);
    for(const r of group){
      assert.ok(r.values[2026]>0);
      assert.ok(Math.abs(r.at[0])<=180 && Math.abs(r.at[1])<=90);
      assert.ok(Object.values(r.values).every(v=>v>0&&Number.isFinite(v)));
      if(kind==="city")assert.ok(r.prices[2026]>0);
    }
  }
});

test("uncovered places have unique search anchors without price data", () => {
  const places=data("places");
  assert.equal(places.length,24590);
  assert.equal(places.filter(([code])=>code.startsWith("BR")).length,5515);
  assert.equal(new Set(places.map(([code])=>code)).size,places.length);
  for(const row of places){
    const [code,name,x,y]=row;
    assert.equal(row.length,4);
    assert.match(code,/^(BR|US)\d+$/);
    assert.ok(name && Math.abs(x)<=180 && Math.abs(y)<=90);
  }
});

test("districts and neighborhoods retain valid outlines and only publishable summaries", async () => {
  const {inside}=await import("./globe/model.ts");
  for(const [areas,n,total] of [[sp,96,142282],[ny,197,134589]]){
    assert.equal(areas.length,n);
    let count=0;
    for(const c of areas){
      assert.deepEqual(Object.keys(c).sort(),["at","bbox","id","name","polygons","samples"]);
      assert.ok(inside(c.at,c));
      for(const polygon of c.polygons){
        for(const ring of polygon)assert.deepEqual(ring[0],ring.at(-1));
      }
      assert.notEqual(Object.keys(c.samples).length,1);
      for(const sample of Object.values(c.samples)){
        const [price,number,q1,q3,subset,n]=sample;
        assert.ok(sample.length===4||sample.length===6);
        assert.ok(q1<=price&&price<=q3);
        if(sample.length===6)assert.ok(subset>0&&n>=30&&n<=number);
        assert.ok(price>0 && number>=30);
        count+=number;
      }
    }
    assert.equal(count,total);
  }
});

test("the legend and percentage colors use the same thresholds", async () => {
  const {bands,tone,unknown,colorAt}=await import("./globe/model.ts");
  assert.equal(tone(null),unknown);
  assert.equal(tone(0),bands[0][1]);
  const record={values:{2006:100,2026:255}};
  assert.equal(colorAt(record,2006,2026),tone(155));
  for(const [index,[threshold,color]] of bands.entries()){
    if(index)assert.equal(tone(threshold || .01),color);
  }
});

test("observations and hypothetical prices use the same starting level", async () => {
  const {gap,valueAt,colorAt,unknown,areaRecord,inside,unitPrice}=await import("./globe/model.ts");
  const brazil=records.find(r=>r.id==="BR");
  assert.equal(gap(brazil,2005,2026).toFixed(1),"86.2");
  assert.equal(gap(brazil,1995,2026),null);
  assert.equal(colorAt(brazil,1995,2026),unknown);
  assert.equal(gap(brazil,2005,2026,0),0);
  const r=areaRecord(sp.find(c=>inside([-46.688,-23.566],c)));
  assert.equal(gap(r,2024,2026).toFixed(1),"0.1");
  assert.equal(valueAt(r,2025.5),(r.values[2025]+r.values[2026])/2);
  assert.equal(unitPrice(r,r.values[2026]),"R$8,393/m²");
  const observed=r.values[2026]/r.values[2024];
  assert.equal(gap(r,2024,2026,3,0).toFixed(2),((observed*.85-1)*100).toFixed(2));
  assert.equal(gap(r,2024,2026,3,1).toFixed(2),((observed*.90-1)*100).toFixed(2));
  assert.equal(gap(r,2024,2024,3),0);
  const whole=brazil.values[2026]/brazil.values[2005];
  assert.equal(gap(brazil,2005,2026,5,0).toFixed(2),((whole-1)/2*100).toFixed(2));
  for(let i=1;i<=5;i++)assert.ok(gap(brazil,2005,2026,i,0)<=gap(brazil,2005,2026,i,1));
  const sparse=areaRecord(ny.find(c=>c.samples[2024]&&!c.samples[2025]));
  assert.equal(valueAt(sparse,2024.5),null);
  assert.equal(gap(sparse,2024,2025,0),null);
});

test("dated outlines are projected into the correct regional study", () => {
  for(const [name,n,region,lon,lat] of [["pinheiros",3299,"sp-",-46.688,-23.566],["brooklyn",4372,"ny-",-73.98,40.67]]){
    const rows=data(name);
    assert.equal(rows.length,n);
    for(const [height,year,area,ring] of rows){
      assert.ok(height>=0&&year<=2026);
      assert.ok(!area||area.startsWith(region));
      assert.ok(ring.every(([x,y])=>Math.abs(x-lon)<.03&&Math.abs(y-lat)<.03));
    }
  }
});

test("shared map links accept valid public views and reject invalid parameters", async () => {
  const {parseView}=await import("./globe/model.ts");
  const catalog=new Map(records.map(r=>[r.id,r]));
  const hash="#market=BR&to=2026&view=-47,-23,11,0,0&scenario=0";
  assert.equal(parseView(hash,catalog).record.id,"BR");
  assert.equal(parseView(hash,catalog).simulation,0);
  assert.equal(parseView(hash,catalog).base,2001);
  for(const invalid of [hash.replace("BR","xx"),hash.replace("to=2026","to=1980"),hash.replace("-47","900"),hash.replace("scenario=0","scenario=93")]){
    assert.equal(parseView(invalid,catalog),null);
  }
});

function sizeTest(r,start,end){
  const a=r.samples?.[start],b=r.samples?.[end];
  if(!a?.[4]||!b?.[4]||start===end)return null;
  const rate=100*(b[4]/a[4]-1);
  return {rate,reversed:(b[0]-a[0])*rate<0,start:a[5],end:b[5]};
}

test("both local studies reproduce the article's size comparisons",async()=>{
  const {areaRecord,gap}=await import("./globe/model.ts");
  for(const [group,start,paired,restricted,flips] of [[sp,2023,85,79,17],[ny,2016,111,94,3]]){
    const areas=group.map(areaRecord);
    assert.equal(areas.filter(r=>gap(r,start,2026)!==null).length,paired);
    const checks=areas.map(r=>sizeTest(r,start,2026)).filter(Boolean);
    assert.equal(checks.length,restricted);
    assert.equal(checks.filter(s=>s.reversed).length,flips);
    assert.ok(areas.every(r=>sizeTest(r,start,start)===null));
  }
  const area=areaRecord(sp.find(c=>c.id==="sp-355030862"));
  assert.equal(gap(area,2023,2026).toFixed(1),"0.5");
  assert.equal(sizeTest(area,2023,2026).rate.toFixed(1),"-6.8");
  assert.equal(gap(areaRecord(ny.find(c=>c.id==="ny-BK0602")),2016,2026).toFixed(1),"11.9");
});

test("only Brazilian and US markets appear in the atlas and search",async()=>{
  const {findMarkets,areaRecord}=await import("./globe/model.ts");
  const catalog=[...records,...sp.map(areaRecord),...ny.map(areaRecord)];
  assert.deepEqual([...new Set(catalog.map(r=>r.country))].sort(),["BR","US"]);
  assert.deepEqual(data("land").features.map(f=>f.properties.id).sort(),["BR","US"]);
  for(const [query,id] of [["Brasil","BR"],["USA","US"],["Estados Unidos","US"],["sao paulo","br-São Paulo"],["ny-BK0602","ny-BK0602"]]){
    assert.equal(findMarkets(catalog,query)[0].id,id);
  }
});

test("two maps can share a tile even when one cancels or transfers its buffer",async()=>{
  const {tileCache}=await import("./globe/cache.ts");
  const requests=[];
  const read=tileCache(async(url,signal)=>{
    requests.push(url);
    await new Promise(resolve=>setTimeout(resolve,2));
    signal.throwIfAborted();
    return new Uint8Array([5,7]).buffer;
  },2);
  const a=new AbortController(), b=new AbortController();
  const canceled=read("a",a.signal);
  const live=read("a",b.signal);
  a.abort();
  await assert.rejects(canceled,{name:"AbortError"});
  const first=await live;
  structuredClone(first,{transfer:[first]});
  assert.equal((await read("a",b.signal)).byteLength,2);
  await read("b",b.signal);
  await read("a",b.signal);
  assert.deepEqual(requests,["a","b","a"]);
});

test("the common baseline covers both countries and all listed markets",async()=>{
  const {findMarkets,gap}=await import("./globe/model.ts");
  for(const r of records)assert.ok(Number.isFinite(gap(r,2022,2026)));
  assert.equal(findMarkets(records,"SP")[0].name,"São Paulo");
  assert.equal(findMarkets(records,"Nova York")[0].name,"New York, NY");
  assert.equal(findMarkets(records,"SF")[0].at[0],-122.419293);
  assert.equal(findMarkets(records,"Florida")[0].name.slice(-2),"FL");
});

test("point selection respects islands, holes and real neighborhood outlines",async()=>{
  const {inside,areaRecord,gap,parseView}=await import("./globe/model.ts");
  const square=(a,b)=>[[a,a],[a,b],[b,b],[b,a],[a,a]];
  const area={bbox:[0,0,9,9],polygons:[[square(0,5),square(2,4)],[square(7,9)]]};
  assert(inside([1,1],area));
  assert(inside([8,8],area));
  assert(!inside([3,3],area));
  assert(!inside([6,6],area));
  assert.equal(sp.find(r=>inside([-46.688,-23.566],r)).name,"Pinheiros");
  const park=areaRecord(ny.find(r=>inside([-73.9795,40.6715],r)));
  assert.equal(park.name,"Park Slope");
  assert.equal(gap(park,2016,2020),null);
  const empty=areaRecord(ny.find(r=>r.name==="Williamsburg"));
  const view=parseView('#market='+empty.id+'&to=2026&view=-73.96,40.71,11,0,0',new Map([[empty.id,empty]]));
  assert.equal(view.record,empty);
  assert.equal(gap(empty,2016,2026,0),null);
});

test("home examples apply the 30% payment limit with country-specific loan terms", async () => {
  const {homeCost,areaRecord,mortgage}=await import("./globe/model.ts");
  const r=areaRecord(sp.find(c=>c.id==="sp-355030862"));
  const full=homeCost(r,2023,2026);
  assert.equal(Math.round(full.price),503590);
  assert.equal(Math.round(full.benchmark),501304);
  assert.equal(full.salary*.30,full.payment);
  assert.equal(Math.round(mortgage("BR",897246).salary),27273);
  assert.equal(Math.round(mortgage("US",5607200).salary),123187);
  const city=records.find(r=>r.name==="São Paulo");
  assert.equal(Math.round(homeCost(city,1980,2026).price),723300);
  assert.equal(homeCost(city,1980,1980).price,homeCost(city,1980,2026).benchmark);
  assert.equal(homeCost(r,2023,2026,0).price,full.benchmark);
  assert.ok(Math.abs(homeCost(r,2023,2026,2,1).price-full.price)<1e-6);
  assert.ok(Math.abs(homeCost(r,2023,2026,2,0).payment/full.payment-.76)<1e-8);
  assert.equal(homeCost(areaRecord(ny.find(c=>c.id==="ny-BK0602")),2016,2020),null);
  assert.equal(homeCost(records[0],2022,2026),null);
});

test("building estimates match the intended footprint and use aggregate comparables", async () => {
  const {areaRecord,buildingRecords,homeCost,first,inside}=await import("./globe/model.ts");
  const byId=new Map([...sp,...ny].map(areaRecord).map(r=>[r.id,r]));
  for(const [name,count,error] of [["pinheiros",154,16.7],["brooklyn",1789,15.8]]){
    const footprints=data(name);
    const study=JSON.parse(readFileSync(join(__dirname,"globe/data",name+"-study.json")));
    const roofs=buildingRecords(name,study,byId);
    assert.equal(roofs.length,count);
    assert.equal(study.validation.error,error);
    assert.ok(study.validation.pairs>=10&&study.validation.change>0);
    for(const r of roofs){
      const [,date,area,ring]=footprints[Number(r.id.split("-").at(-1))];
      assert.equal(area,r.parent.id);
      assert.ok(inside(r.at,{bbox:r.parent.bbox,polygons:[[ring]]}));
      assert.ok(first(r)>=Math.max(r.built,date));
      assert.ok(Object.keys(r.series).length>=2);
      for(const [year,[mid,q1,q3,radius]] of Object.entries(r.series)){
        assert.ok(q1>0&&q1<=mid&&mid<=q3&&radius<=2500);
        assert.equal(Math.round(homeCost(r,first(r),+year).price),mid*r.size);
      }
    }
  }
});

test("long local histories use consistent sources and default to roofs with complete coverage",async()=>{
  const {localRecord,nearestRoof,buildingRecords,gap,first}=await import("./globe/model.ts");
  const history=JSON.parse(readFileSync(join(__dirname,"globe/data/history.json")));
  const areas=[...sp,...ny].map(r=>localRecord(r,history));
  const byId=new Map(areas.map(r=>[r.id,r]));
  for(const [name,id,at,start,n,records,paired,restricted,rate,available] of [
    ["pinheiros","sp-355030862",[-46.688,-23.566],2006,88,630951,79,68,"153.5",125],
    ["brooklyn","ny-BK0602",[-73.9795,40.6715],2010,128,187624,91,76,"73.6",1783]
  ]){
    const area=byId.get(id);
    const group=areas.filter(r=>r.country===area.country&&first(r));
    assert.equal(group.length,n);
    const samples=group.flatMap(r=>Object.values(r.samples));
    assert.ok(samples.every(([price,count,q1,q3])=>count>=30&&q1<=price&&price<=q3));
    assert.equal(samples.reduce((sum,row)=>sum+row[1],0),records);
    assert.equal(group.filter(r=>r.values[start]&&r.values[2026]).length,paired);
    const checks=group.map(r=>sizeTest(r,start,2026)).filter(Boolean);
    assert.equal(checks.length,restricted);
    assert.ok(checks.every(c=>!c.reversed));
    const study=JSON.parse(readFileSync(join(__dirname,"globe/data",name+"-study.json")));
    const roofs=buildingRecords(name,study,byId);
    assert.equal(roofs.filter(r=>r.values[start]&&r.values[2026]).length,available);
    const roof=nearestRoof(roofs,area,at);
    assert.equal(first(roof),start);
    assert.equal(Object.keys(roof.values).length,2027-start);
    assert.equal(gap(roof,start,2026).toFixed(1),rate);
  }
  assert.equal(gap(byId.get("sp-355030862"),2006,2026).toFixed(1),"145.3");
  assert.equal(gap(byId.get("sp-355030862"),2023,2026).toFixed(1),"-1.8");
  assert.ok(areas.filter(r=>r.id.startsWith("ny-SI")).every(r=>!first(r)||first(r)>=2016));
});

test("facades keep the footprint and construction year across zoom and rotation",async()=>{
  const {block,localMatrix}=await import("./globe/facades.ts");
  const origin=[-46.688,-23.566];
  const ring=[origin,[-46.6878,-23.566],[-46.6878,-23.5658],[-46.688,-23.5658]];
  const a=block(origin),b=block(origin);
  a.add(ring,0,43,1997);
  b.add([...ring].reverse(),0,43,1997);
  const data=a.finish(),reversed=b.finish();
  assert.equal(data.walls.length,4*8);
  assert.deepEqual(data.walls,reversed.walls);
  for(let offset=0;offset<data.walls.length;offset+=8){
    assert.deepEqual(Array.from(data.walls.slice(offset+4,offset+7)),[0,43,1997]);
    assert.equal(data.walls[offset+2],data.walls[(offset+8)%32]);
    assert.equal(data.walls[offset+3],data.walls[(offset+9)%32]);
  }
  const matrix=localMatrix([1,0,0,0,0,1,0,0,0,0,1,0,-data.ox,-data.oy,0,1],data);
  assert.equal(matrix[12],0);
  assert.equal(matrix[13],0);
  assert.ok(Math.abs(matrix[10]*data.scale-1)<1e-6);
  assert.ok(data.walls.every(Number.isFinite));
});

test("street detail respects courtyards, elevated floors and grouped outlines outside the view",async()=>{
  const {addStreetFeature,block}=await import("./globe/facades.ts");
  const bounds={contains:([x])=>x<.01};
  const ring=(a,b)=>[[a,a],[a,b],[b,b],[b,a],[a,a]];
  const batch=block([0,0]);
  addStreetFeature(batch,{
    properties:{render_min_height:6,render_height:24},
    geometry:{type:"MultiPolygon",coordinates:[
      [ring(0,.001),ring(.0003,.0007)],[ring(.2,.3)]
    ]}
  },bounds);
  const {walls,roofs}=batch.finish();
  assert.equal(walls.length,8*8);
  assert.equal(roofs.length,0);
  assert.deepEqual(Array.from(walls.slice(4,7)),[6,24,0]);
  const solid=block([0,0]);
  for(let i=0;i<10;i++)solid.add(ring(0,.001+i*.0001),0,18,1987);
  const fixtures=solid.finish().roofs;
  assert.ok(fixtures.length>0);
  assert.equal(fixtures[4],18);
  assert.equal(fixtures[6],1987);
});

test("the public history gate requires ten elapsed years except for genuinely newer buildings",async()=>{
  const {publishable,first,gap,homeCost}=await import("./globe/model.ts");
  const short={id:"example",kind:"roof",country:"BR",values:{2025:100,2026:150},size:60};
  for(const r of [short,{...short,built:2016},{...short,built:2026},{...short,built:2027},
    {...short,built:2024,kind:"area"},{...short,built:2024,values:{2026:150}},
    {...short,built:2024,values:{2025:0,2026:150}}]){
    const missing=publishable(r);
    assert.ok(!first(missing));
    assert.equal(gap(missing,2025,2026),null);
    assert.equal(homeCost(missing,2025,2026,1),null);
  }
  assert.equal(first(publishable({...short,values:{2016:100,2026:150}})),2016);
  assert.equal(publishable({...short,built:2017}).shortNew,true);
  assert.equal(records.map(publishable).filter(r=>r.kind==="city"&&first(r)).length,25);
});

test("a footprint match excludes courtyards, split edges and both directions of ambiguity",async()=>{
  const {matchFootprints}=await import("./globe/tiles.ts");
  const box=(a,b)=>[{x:a,y:a},{x:a,y:b},{x:b,y:b},{x:b,y:a},{x:a,y:a}];
  const house={poly:[box(1,30),box(10,20)]},point={x:4,y:4};
  assert.equal(matchFootprints([house],[point,{x:14,y:14}],64).get(house),point);
  assert.equal(matchFootprints([house],[point,{x:22,y:22}],64).size,0);
  assert.equal(matchFootprints([house,{poly:[box(3,6)]}],[point],64).size,0);
  assert.equal(matchFootprints([{poly:[box(0,10)]}],[point],64).size,0);
});

test("public NYC apartment medians keep their own scale, periods and sales thresholds",async()=>{
  const {housingTypes,localRecord,first,homeCost,priceParts}=await import("./globe/model.ts");
  const {apartments,US,BR}=published("evidence");
  const history=published("history");
  const groups=ny.map(a=>housingTypes(localRecord(a,history),apartments));
  assert.equal(groups.filter(g=>first(g[0])).length,170);
  assert.equal(groups.filter(g=>g[0].values[2026]).length,166);
  const flats=groups.flat().filter(r=>r.segment);
  assert.equal(flats.length,136);
  for(const r of flats){
    assert.ok(2026-first(r)>=10);
    assert.ok(Object.values(r.samples).every(([value,n])=>value>0&&n>=30));
    assert.equal(Math.round(homeCost(r,first(r),2026).price),Math.round(r.values[2026]));
  }
  const parent=localRecord(sp.find(a=>a.name==="Pinheiros"),history);
  const r={country:"BR",kind:"roof",parent,values:{2006:2809,2026:7121},size:126};
  const {area,other,benchmark,price}=priceParts(r,2006,2026);
  assert.equal(benchmark+area+other,price);
  assert.equal(price-benchmark,543312);
  assert.equal(priceParts({...r,parent:flats[0]},2006,2026).area,null);
  assert.deepEqual(US.business[2026],[3227,16816,325,54]);
  assert.deepEqual(BR.resales.SP[2026],[730,32230,1004]);
  assert.equal(US.vacancy[2020][0],248187);
});

test("all compressed tiles contain only derived, dated profiles",async()=>{
  const {gunzipSync}=require("node:zlib");
  const ids=new Set(),manifest=published("tiles");
  const areas=new Set([...ny,...sp].map(a=>a.id));
  for(const [tile,n] of Object.entries(manifest)){
    const rows=JSON.parse(gunzipSync(readFileSync(join(__dirname,"globe/public/city/"+tile+".bin"))));
    assert.equal(rows.length,n);
    for(const row of rows){
      const [id,x,y,built,size,area,values]=row;
      assert.ok(row.length===7&&Number.isInteger(id)&&!ids.has(id)&&areas.has(area));
      ids.add(id);
      assert.ok(Number.isFinite(x)&&Number.isFinite(y)&&Number.isInteger(built)&&size>0);
      const start=2027-values.length+values.findIndex(v=>v>0);
      assert.ok(values.at(-1)>0&&built<=start&&start<2026&&(start<=2016||built>2016));
    }
  }
  assert.equal(ids.size,349126);
});

test("illustrative cost splits reconcile to the same price without assigning investor effects",async()=>{
  const {costScenario}=await import("./globe/model.ts");
  const {BR}=published("evidence");
  const r={country:"BR",kind:"roof",size:60,values:{2016:5000,2026:6000}};
  for(const share of [.2,.5]){
    const p=costScenario(r,BR,share);
    assert.equal(p.benchmark+p.land+p.structure+p.other,360000);
    assert.equal(Object.hasOwn(p,"investor"),false);
  }
  assert.equal(costScenario({...r,values:{2025:12,2026:13}},BR,.2),null);
});

test("neighborhood-only cities publish medians under the same thresholds",()=>{
  const {cities,cityOf,cityOfLink}=require("./globe/cities.ts");
  const {publishable,areaRecord}=require("./globe/model.ts");
  const eligible={rio:88,bh:116,recife:27,fortaleza:13,chicago:67,philadelphia:9,washington:28,milwaukee:15};
  for(const city of cities.filter(c=>!c.buildings)){
    const rows=data(city.id);
    let published=0;
    for(const row of rows){
      assert.ok(row.id.startsWith(city.id+"-"));
      for(const [year,sample] of Object.entries(row.samples)){
        assert.ok(+year>=city.from&&+year<=2026);
        assert.ok(sample[1]>=30);
      }
      const record=publishable(areaRecord(row));
      assert.equal(record.country,city.country);
      assert.equal(cityOf(record),city);
      assert.equal(cityOfLink(row.id),city);
      const years=Object.keys(record.values).map(Number);
      if(years.length){
        published++;
        assert.ok(years.at(-1)-years[0]>=10);
      }
    }
    assert.equal(published,eligible[city.id],city.id);
  }
  assert.ok(!cities.some(c=>c.market==="br-Porto Alegre"));
});
