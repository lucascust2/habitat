const test = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");

const read = name => readFileSync(join(__dirname, name+".js"), "utf8");
const api = vm.runInNewContext([
  ...["concepts/snapshot","habitat/model","parallel/pinheiros","parallel/brooklyn","parallel/scene"].map(read),
  read("parallel/app").replace(/start\(\);\s*$/, ""),
  "({cities,scenes,compute,sampleFor,examplePrice,gapBand,reference,growth,blendPrice,bands})"
].join("\n"));

test("map has usable outlines with no parcel keys, addresses or sales attached", () => {
  for (const [i,data] of api.cities.entries()) {
    assert.equal(data.buildings.length,[3299,4372][i]);
    assert.equal(data.count,[223,54][i]);
    for (const record of data.buildings) {
      assert.equal(record.length,5);
      const [h,y,source,ring,residential]=record;
      assert.ok(Number.isFinite(h) && h>=0 && Number.isInteger(y) && y<=2026);
      assert.ok([0,1,2,3].includes(source) && [0,1].includes(residential));
      assert.ok(ring.length>=6 && ring.length%2===0 && ring.every(Number.isFinite));
    }
  }
});

test("roof prices follow a consistent benchmark independent of building age and height", () => {
  for (const [city,scene] of api.scenes.entries()) {
    const b=scene.buildings.find(b=>b.residential);
    const state={city,year:2026,anchor:1995};
    const sample=api.sampleFor(b,state);
    assert.ok(sample.price>0 && sample.base>0);
    assert.equal(sample.base,api.examplePrice(b,city,1995));
    assert.equal(sample.rate,100*(sample.price/sample.base-1));
    assert.deepEqual(api.sampleFor({...b,h:0,year:2010},state),sample);
    assert.equal(api.sampleFor({...b,residential:0},state),null);
    assert.equal(api.sampleFor(b,state,null).rate,0);
    const changed=api.sampleFor(b,state,.9);
    assert.equal(changed.price,sample.price*.9);
    assert.equal(changed.base,sample.base);
  }
});

test("price gap bands include their lower bounds", () => {
  assert.deepEqual([-20,0,9.9,10,30,60,100,250].map(api.gapBand),[0,0,0,1,2,3,4,4]);
});

test("market anchors, bid scenarios and inflation comparisons remain separate", () => {
  assert.equal(api.reference(0,2026),732361.55);
  assert.equal(api.reference(1,2025),4367500);
  const state={city:0,year:2026,anchor:1995,bid:85,policy:0};
  const priority=api.compute(state);
  assert.equal(priority.original,40);
  assert.equal(priority.owners,80);
  assert.equal(Math.round(priority.rate),-10);
  assert.equal(api.compute({...state,policy:2}).owners,100);
  assert.ok(api.compute({...state,policy:1}).owners>40);
  const inflation=api.compute({...state,policy:3});
  assert.equal(inflation.owners,undefined);
  assert.equal(Math.round(inflation.delta),-390478);
  assert.ok(api.compute({...state,policy:3,anchor:2015}).delta>0);
});

test("construction rises in date order and reverses on rewind", () => {
  const tower={year:2010,id:34};
  const progress=t=>api.growth(tower,2000,{from:2000,to:2020,t});
  assert.equal(progress(0),0);
  assert.equal(progress(1),1);
  assert.ok(progress(.5)>0 && progress(.5)<1);
  for(const t of [0,.25,.5,.75,1]){
    assert.equal(progress(t),api.growth(tower,2020,{from:2020,to:2000,t:1-t}));
    assert.equal(api.growth({...tower,year:0},2000,{from:2000,to:2020,t}),1);
    assert.equal(api.growth({...tower,year:2021},2000,{from:2000,to:2020,t}),0);
  }
});

test("animated prices and colors match both endpoints and blend midway", () => {
  const a={price:100,rate:0,base:100},b={price:200,rate:100,base:100};
  const blend=t=>api.blendPrice(a,b,t);
  assert.deepEqual(blend(0).rgb,api.bands[0].rgb);
  assert.deepEqual(blend(1).rgb,api.bands[4].rgb);
  assert.equal(blend(.5).price,150);
  assert.equal(blend(.5).rate,50);
  assert.equal(blend(.5).base,100);
  assert.notDeepEqual(blend(.5).rgb,blend(0).rgb);
  assert.notDeepEqual(blend(.5).rgb,blend(1).rgb);
});
