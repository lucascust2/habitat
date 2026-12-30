// Run against the production bundle. No screenshot files or browser data are retained.
import assert from 'node:assert/strict';
import {chromium} from 'playwright-core';
import {preview} from 'vite';

const browser=await chromium.launch({
  executablePath:process.env.CHROME_PATH,
  channel:process.env.CHROME_PATH?undefined:'chrome',
  args:['--enable-unsafe-swiftshader']
});
const server=await preview({preview:{host:'127.0.0.1',port:4187},build:{outDir:'dist'}});
const failures=[];
try{
  for(const width of [1440,390,320,768]){
    const page=await browser.newPage({
      viewport:{width,height:width===320?568:850},
      reducedMotion:width===1440?'no-preference':'reduce'
    });
    page.on('pageerror',e=>failures.push(e.message));
    page.on('console',e=>{
      if(e.type()==='error'||e.text().includes('Style is not done'))failures.push(e.text());
    });
    // Verify that the real GPU layer runs, even when the native map would
    // otherwise conceal a shader compilation failure.
    await page.addInitScript(()=>{
      const proto=WebGL2RenderingContext.prototype;
      const draw=proto.drawArraysInstanced;
      proto.drawArraysInstanced=function(mode,start,count,instances){
        if(count===36&&instances>0&&!this.canvas.dataset.roofDetails)this.canvas.dataset.roofDetails='true';
        return draw.call(this,mode,start,count,instances);
      };
    });
    page.setDefaultTimeout(15000);
    const text=id=>page.locator('#'+id).innerText();
    const click=id=>page.click('#'+id);
    const wait=ms=>page.waitForTimeout(ms);
    await page.goto(server.resolvedUrls.local[0]);
    await page.waitForSelector('.tag');
    const search=async query=>{
      await page.fill('#search',query);
      await page.keyboard.press('Enter');
      await page.locator('#results').waitFor({state:'hidden'});
    };
    await click('language');
    await page.waitForSelector('#languages:popover-open');
    assert.equal(await page.locator('#languages [aria-current]').getAttribute('value'),'en');
    await click('share');
    await page.waitForSelector('#social:popover-open');
    assert(await page.isHidden('#languages'));
    assert.equal(await page.locator('#social a').count(),4);
    assert(await page.evaluate(()=>document.querySelector('#social').getBoundingClientRect().left>=0));
    await page.keyboard.press('Escape');
    assert(await page.isHidden('#social'));
    assert.equal(await text('rate'),'153.5%');
    assert.equal(await text('total'),'R$897,246');
    assert.equal(await page.locator('#before .tag.selected span').textContent(),await text('total'));
    assert.equal(await page.locator('#total').evaluate(el=>getComputedStyle(el,'::before').content),'none');
    assert.equal(await text('benchmark'),'R$353,934');
    assert.match(await text('salary'),/27,273/);
    assert.equal(await text('base'),'2006');
    await click('breakdown');
    assert.match(await text('article'),/543,312/);
    assert.match(await text('article'),/Unknown/);
    assert.match(await text('article'),/Vacant homes/);
    await page.click('#cost-model summary');
    assert.equal(await page.locator('#cost-model tbody tr').count(),5);
    assert(await page.evaluate(()=>document.querySelector('#story').scrollWidth<=innerWidth));
    await page.keyboard.press('Escape');
    assert.equal(await page.locator('#legend select,#jumps,#loading,#inspect,#figures,#info,#sources').count(),0);
    assert.match(await text('place'),/Building [0-9]+/);
    assert.equal(await text('example'),'126 m²');
    assert(await page.evaluate(()=>{
      const box=id=>document.getElementById(id).getBoundingClientRect();
      return box('example').left>box('place').right&&box('example').top<box('place').bottom&&
        ['benchmark','rate'].every(id=>Math.abs(box(id).right-box('total').right)<1);
    }));
    assert.match(await text('crumbs'),/Pinheiros/);
    assert(await page.isVisible('#chart svg'));
    assert(await page.evaluate(()=>document.querySelector('header').clientHeight<50));
    await page.waitForSelector('.tag.selected');
    if(width===1440){
      const first=await text('place');
      await page.locator('#before .tag:not(.selected)').first().click();
      assert.notEqual(await text('place'),first);
      await wait(850);
      await click('brand');
      await wait(900);
      await page.locator('#crumbs button').last().click();
      assert.equal(await text('place'),'Pinheiros');
      assert.equal(await text('rate'),'145.3%');
      await wait(1300);
      await page.locator('#crumbs button').last().click();
      await wait(1700);
      assert.equal(await text('place'),'São Paulo');
      assert.equal(await text('base'),'1980');
      await page.selectOption('#year','1980');
      await wait(1800);
      assert.equal(await text('total'),await text('benchmark'));
      assert.match(await text('variation'),/Market index/);
      assert.equal(await page.locator('#before .tag').count(),1);
      await click('play');
      await wait(1500);
      await click('play');
      assert(+await page.inputValue('#year')>1980);
      await page.selectOption('#year','2026');
      await wait(1800);
      assert(await page.locator('#before .tag').count()>1);
      await search('Pinheiros');
      await wait(1800);
    }
    await click('mission');
    assert.match(await text('article'),/Homes are for living/);
    assert.match(await text('article'),/10\.85%/);
    assert.match(await text('article'),/7\.21%/);
    await page.click('[data-page=problem]');
    assert.match(await text('article'),/87 in 100/);
    assert.equal(await page.locator('#article figure').count(),2);
    await page.keyboard.press('Escape');
    await click('what');
    await page.waitForSelector('#before canvas[data-roof-details]');
    await page.waitForSelector('#after canvas[data-roof-details]');
    await wait(800);
    await page.waitForSelector('#before .tag.selected');
    await page.waitForSelector('#after .tag.selected');
    assert.equal(await page.locator('#policy button').count(),6);
    const income=pane=>page.locator(pane+' .tag.selected small').innerText();
    assert.match(await income('#before'),/27,273/);
    assert.match(await income('#after'),/10,758/);
    for(const id of [1,2,3,4,5]){
      await page.locator('#policy button').nth(id).click();
      assert.equal(await page.locator('#policy button').nth(id).getAttribute('aria-pressed'),'true');
      assert.notEqual(await income('#after'),await income('#before'));
    }
    await click('learn');
    assert(await page.isVisible('#policy-5'));
    await page.keyboard.press('Escape');
    assert(await page.evaluate(()=>document.body.scrollWidth<=innerWidth));
    if(width===1440){
      const before=await page.locator('#before .tag.selected').boundingBox();
      const after=await page.locator('#after .tag.selected').boundingBox();
      assert(Math.abs(before.y-after.y)<2);
      await click('share');
      await page.waitForSelector('#social a');
      assert.equal(await page.locator('#social a').count(),4);
      const view=page.url();
      assert(view.includes('market=roof-pinheiros')&&view.includes('scenario=5'));
      assert(decodeURIComponent(await page.locator('#social a').first().getAttribute('href')).includes(view));
      await page.reload();
      await page.waitForSelector('#after canvas');
      await wait(800);
      assert.equal(await page.locator('#policy button').last().getAttribute('aria-pressed'),'true');
    }
    await click('back');
    await page.waitForSelector('#what');
    await wait(550);
    await page.fill('#search','Sao Paulo');
    assert.doesNotMatch(await text('results'),/2026|asking prices/i);
    assert.match(await text('results'),/No data/i);
    assert.match(await page.locator('#results button').first().getAttribute('style'),/--tone/);
    await page.fill('#search','Abadia de Goias');
    await page.waitForSelector('#results button');
    await page.keyboard.press('Enter');
    assert.equal(await text('rate'),'No data');
    assert(await page.isDisabled('#what'));
    await search('Park Slope');
    assert.equal(await page.inputValue('#year'),'2026');
    assert.equal(await text('base'),'2010');
    assert.match(await text('salary'),/123,187/);
    if(width===768){
      await page.locator('#crumbs button').last().click();
      await wait(500);
      await page.selectOption('#year','2020');
      await page.waitForFunction(()=>document.querySelector('#rate').textContent==='No data');
      await search('Williamsburg');
      assert.equal(await text('place'),'Williamsburg');
      assert.equal(await text('rate'),'105.2%');
      assert.match(await text('example'),/Condos/);
      await search('Brooklyn Heights');
      assert.equal(await page.locator('#segments button').count(),2);
      await page.locator('#segments button').last().click();
      assert.match(await text('example'),/Co-ops/);
      await click('breakdown');
      assert.match(await text('article'),/LLC buyer/);
      await page.keyboard.press('Escape');
      await search('Hunts Point');
      assert.equal(await text('rate'),'No data');
      await search('Aracaju');
      assert.equal(await text('place'),'Aracaju');
      assert(await page.isDisabled('#what'));
      assert(await page.isHidden('#breakdown'));
      assert.equal(await text('rate'),'No data');
      await search('Leblon');
      assert.equal(await text('valueType'),'Declared sale values');
      assert.match(await text('crumbs'),/Rio de Janeiro/);
      await click('breakdown');
      assert.doesNotMatch(await text('article'),/Vacant homes/);
      await page.keyboard.press('Escape');
      await search('Boa Viagem');
      assert.match(await text('valueType'),/appraisal/);
      await search('Aldeota');
      assert.match(await text('valueType'),/tax base/);
      for(const [name,city] of [['Rogers Park','Chicago'],['Central Northeast','Philadelphia'],['Capitol Hill, Lincoln Park','Washington'],['Bay View','Milwaukee']]){
        await search(name);
        assert.match(await text('crumbs'),new RegExp(city));
        assert.match(await text('valueType'),/House sale prices/);
        assert.match(await text('rate'),/%/);
      }
      await search('Park Slope');
      assert(await page.isHidden('#valueType'));
    }
    if(width===390){
      await click('language');
      await page.click('#languages [value=pt]');
      await page.waitForSelector('html[lang=pt-BR]');
      assert.equal(await text('rate'),'73,6%');
      await click('mission');
      assert.match(await text('article'),/Moradia é pra viver, não pra investir/);
      await page.keyboard.press('Escape');
      await click('language');
      await page.click('#languages [value=es]');
      await page.waitForSelector('html[lang=es-ES]');
      assert.match(await text('place'),/Edificio/);
      await click('read');
      assert.match(await text('article'),/viviendas/);
      await page.keyboard.press('Escape');
      await click('language');
      await page.click('#languages [value=en]');
      await page.waitForSelector('html[lang=en-US]');
    }
    await page.selectOption('#year','2019');
    await wait(1600);
    assert.equal(await page.inputValue('#year'),'2019');
    await click('play');
    await wait(1450);
    await click('play');
    assert(+await page.inputValue('#year')>2019);
    if(width===320){
      await search('USA');
      assert.equal(await text('place'),'United States');
      assert.equal(await text('base'),'1980');
      assert(await page.isHidden('#salary'));
      await search('Brazil');
      assert.equal(await text('base'),'2001');
      assert(await page.evaluate(()=>document.getElementById('metric').getBoundingClientRect().top>=
        document.getElementById('place').getBoundingClientRect().bottom));
    }
    await search('Sao Paulo');
    assert.equal(await text('place'),'São Paulo');
    await click('read');
    await click('simulate');
    await page.waitForSelector('#back');
    assert.equal(await page.locator('#policy button').nth(1).getAttribute('aria-pressed'),'true');
    await page.keyboard.press('Escape');
    await page.waitForSelector('#what');
    if(width===1440){
      await page.setViewportSize({width:1200,height:430});
      await click('brand');
      await wait(1800);
      await page.locator('#before .tag.selected').hover();
      await page.mouse.wheel(0,-120);
      await wait(800);
      await click('share');
      const view=new URLSearchParams(new URL(page.url()).hash.slice(1)).get('view');
      assert(Number(view.split(',')[2])>16.5);
      await page.keyboard.press('Escape');
      await page.mouse.move(100,160);
      await page.mouse.wheel(0,900);
      await page.waitForFunction(()=>document.querySelector('aside').scrollTop>0);
      assert(await page.evaluate(()=>scrollY===0&&document.documentElement.scrollHeight===innerHeight));
    }
    await page.close();
    console.log('Browser checks passed at '+width+' px');
  }
  const page=await browser.newPage({locale:'pt-BR',viewport:{width:320,height:568},reducedMotion:'reduce'});
  page.on('pageerror',e=>failures.push(e.message));
  await page.route('https://tiles.openfreemap.org/**',route=>route.abort());
  await page.goto(server.resolvedUrls.local[0]);
  await page.waitForSelector('#notice');
  assert.equal(await page.innerText('#rate'),'153,5%');
  await page.fill('#search','Park Slope');
  await page.keyboard.press('Enter');
  await page.click('#what');
  await page.waitForSelector('#after .tag.selected');
  assert.notEqual(await page.innerText('#before .tag.selected small'),await page.innerText('#after .tag.selected small'));
  assert(await page.evaluate(()=>document.body.scrollWidth<=innerWidth));
  await page.close();
  console.log('Portuguese and unavailable street tiles passed');
  const fallback=await browser.newPage({reducedMotion:'reduce'});
  fallback.on('pageerror',e=>failures.push(e.message));
  await fallback.addInitScript(()=>{
    const get=HTMLCanvasElement.prototype.getContext;
    HTMLCanvasElement.prototype.getContext=function(type,...args){
      return type.startsWith('webgl')?null:get.call(this,type,...args);
    };
  });
  await fallback.goto(server.resolvedUrls.local[0]);
  await fallback.waitForSelector('#fallback');
  await fallback.fill('#search','Park Slope');
  await fallback.keyboard.press('Enter');
  await fallback.click('#what');
  assert.notEqual(await fallback.innerText('#original'),await fallback.innerText('#alternative'));
  await fallback.click('#back');
  assert.equal(await fallback.locator('#chart circle').count(),17);
  for(const [id,valid] of [['2921',true],['2534',false]]){
    await fallback.goto(server.resolvedUrls.local[0]+'?lang=en&id='+id+'#market=roof-pinheiros-'+id+'&to=2026&view=-46.685,-23.565,16,40,0&scenario=1');
    await fallback.waitForSelector('#fallback');
    assert.equal(await fallback.innerText('#place'),'Building '+id);
    assert.equal(await fallback.isVisible('#back'),valid);
    if(valid){
      await fallback.click('#back');
      assert.match(await fallback.innerText('#example'),/Built in 2024/);
      assert.equal(await fallback.innerText('#base'),'2025');
    }else{
      assert.equal(await fallback.innerText('#rate'),'No data');
      assert(await fallback.isDisabled('#play'));
    }
  }
  for(const [id,name,price] of [['6068-9296-107856','Jardim Paulista','R$774,036'],['4833-6159-1215481','Fresh Meadows-Utopia','$1,014,072']]){
    await fallback.goto(server.resolvedUrls.local[0]+'?lang=en&id='+id+'#market=roof-'+id+'&to=2026&view=-46.685,-23.565,16,40,0');
    await fallback.waitForSelector('#fallback');
    assert((await fallback.innerText('#crumbs')).includes(name));
    assert.equal(await fallback.innerText('#total'),price);
    await fallback.click('#breakdown');
    await fallback.click('[data-page=policy-1]');
    assert.match(await fallback.innerText('#article'),/350 homes/);
  }
  await fallback.close();
  console.log('Data access without WebGL passed');
  assert.deepEqual(failures,[]);
}finally{
  await browser.close();
  server.httpServer.close();
}
