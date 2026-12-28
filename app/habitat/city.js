// An imaginary street network. Coordinates, dates and local values are synthetic.
function makeCity(city) {
  const random = randomSource(571 + city * 392);
  const blocks = [], towers = [];
  for (let j=-19;j<=19;j++) {
    for (let i=-21;i<=21;i++) {
      if (i===-3) continue;
      const x=i*94, y=j*82;
      const green = (i===2 && j===1) || (i===2 && j===2) ||
        (Math.abs(i)+Math.abs(j)>2 && random()<.085);
      const block={x,y,green,trees:[],units:[]};
      blocks.push(block);
      for(let k=0;k<(green?75:8);k++) {
        block.trees.push([x+9+random()*76, y+9+(green?random()*63:(k%2)*64),1+random()*3]);
      }
      if(green) continue;
      const core = Math.exp(-Math.hypot(i*.17,j*.16));
      const heat = Math.sin(i*.75+j*.49+city)*.47+Math.cos(j*.97-i*.32)*.35+.18*random();
      const rows = random()>.55?3:2;
      const cols = random()>.7?4:3;
      for(let b=0;b<rows;b++) for(let a=0;a<cols;a++) {
        const dx=73/cols, dy=61/rows;
        const w=dx*(.54+.4*random()),d=dy*(.51+.4*random());
        const rx=x+11+a*dx+(dx-w)*random(),ry=y+11+b*dy+(dy-d)*random();
        const floors = 1+Math.floor(2*random()+Math.pow(random(),3)*(6+core*27));
        const built = 1958+Math.floor(random()*69);
        const score = heat + (random()-.5)*.9;
        const tower={x:rx,y:ry,w,d,h:3.6*floors+2,floors,built,score,
          id:towers.length+1,seed:Math.floor(random()*20000),homes:floors*(2+Math.round(random()*3))};
        towers.push(tower);
        block.units.push(tower);
      }
    }
  }
  return {blocks,towers};
}

function localMetrics(t,year,base,growth) {
  const dt = (year-1995)/31, s=t.score, r=t.seed%100/100;
  return [
    100*((1+growth/100)*Math.exp((year-base)*s*.012)-1),
    clamp(14+dt*13+s*20+r*7,1,88),
    clamp(64-dt*8-s*23-r*12,10,98),
    clamp(24+dt*12+s*21,4,88),
    clamp(4+r*4+s*4+Math.sin(year/3),0,28),year-t.built
  ];
}

// Orthographic projection with painted roofs, cast shadows and window strips.
function drawCity(canvas, world, state) {
  const {year,base,city,layer,zoom,flat,dx,dy} = state;
  const ctx=canvas.getContext("2d");
  const width=canvas.clientWidth, height=canvas.clientHeight;
  const scale=Math.min(devicePixelRatio,2);
  if(!width || !height) return [];
  canvas.width=width*scale;
  canvas.height=height*scale;
  ctx.setTransform(scale,0,0,scale,0,0);
  ctx.fillStyle="#0a1d30";
  ctx.fillRect(0,0,width,height);
  const cx=width*(width>850?.39:.49)+dx, cy=height*.52+dy;
  const z=zoom * (width<650?.82:1);
  const a=.894, b=flat?.447:.306, c=-.447,d=flat?.894:.612;
  const project=(x,y,h=0)=>[cx+z*(a*x+c*y),cy+z*(b*x+d*y-(flat?0:h))];
  const inside=(x,y,pad)=>x>-pad&&x<width+pad&&y>-pad&&y<height+pad;
  const growth=realChange(city,base,year);
  const palette=metrics[layer][3], breaks=metrics[layer][4];
  const pick=[];
  const visible=[];
  ctx.save();
  ctx.transform(a*z,b*z,c*z,d*z,cx,cy);
  function rect(x,y,w,h,color) {
    ctx.fillStyle=color;
    ctx.fillRect(x,y,w,h);
  }
  rect(-2100,-1900,4200,3800,"#28394f");
  for(const block of world.blocks) {
    const {x,y,green,trees,units}=block;
    const [px,py]=project(x+47,y+41);
    if(!inside(px,py,210*z)) continue;
    rect(x+1,y+1,92,80,"#1e3045");
    rect(x+4,y+4,86,74,"#455368");
    rect(x+5,y+5,84,72,green?"#124040":"#182839");
    if(x%376===0 || y%328===0) {
      rect(x,y,x%376===0?2:94,x%376===0?82:2,"#97a6ac");
    }
    for(let i=0;i<90;i+=9) {
      rect(x+i,y,.9,1.1,"#b8ced2");
      rect(x,y+i*.88,.8,1,"#90afc3");
    }
    if(green) {
      rect(x+44,y+6,1.6,69,"#587570");
      rect(x+5,y+46,84,1.7,"#587570");
    }
    for(const [tx,ty,radius] of trees) {
      ctx.fillStyle=radius>3?"#245653":"#1c464a";
      ctx.beginPath();ctx.arc(tx,ty,radius,0,Math.PI*2);ctx.fill();
    }
    for(const t of units) {
      if(t.built>year) {
        rect(t.x,t.y,t.w,t.d,"#213246");
        continue;
      }
      const p=project(t.x,t.y);
      if(!inside(...p,150*z)) continue;
      visible.push({t,p});
      if(!flat) {
        ctx.fillStyle="#07111f91";
        ctx.beginPath();
        ctx.moveTo(t.x,t.y);ctx.lineTo(t.x+t.w,t.y);
        ctx.lineTo(t.x+t.w+t.h*.47,t.y+t.h*.24);
        ctx.lineTo(t.x+t.w+t.h*.47,t.y+t.d+t.h*.24);
        ctx.lineTo(t.x,t.y+t.d);ctx.fill();
      }
    }
  }
  // River, embankments, rail lines, traffic and crossings.
  rect(-282,-1900,94,3800,"#0a2133");
  rect(-268,-1900,66,3800,"#0d354b");
  rect(-265,-1900,60,3800,"#0b2e46");
  for(const x of [-280,-276,-271,-201,-196,-191]) rect(x,-1900,1.4,3800,"#627383");
  const random=randomSource(218);
  for(let i=0;i<1350;i++) {
    const y=random()*3700-1850;
    if(random()>.45) rect(-265+random()*58,y,.7,random()*6,"#17435d");
    else rect(random()>.5?-278:-194,y,1.5,4,random()>.5?"#ffb977":"#a4c9d9");
  }
  for(let j=-16;j<17;j+=4) {
    rect(-287,j*82-4,104,13,"#101e33");
    rect(-286,j*82-6,103,11,"#80909a");
    rect(-286,j*82-5,103,9,"#293f58");
    rect(-286,j*82,103,1,"#beaf8c");
  }
  ctx.restore();
  // Draw back to front. Each face is shaded independently.
  visible.sort((u,v)=>u.p[1]+z*(u.t.d*d+u.t.w*b)-v.p[1]-z*(v.t.d*d+v.t.w*b));
  const shades = new Map();
  function shade(color,f) {
    const key=color+f;
    if(!shades.has(key)) {
      const n=parseInt(color.slice(1),16);
      const parts=[n>>16,(n>>8)&255,n&255].map(v=>Math.min(255,Math.round(v*f)));
      shades.set(key,"rgb("+parts.join(",")+")");
    }
    return shades.get(key);
  }
  for(const {t,p} of visible) {
    const value=localMetrics(t,year,base,growth)[layer];
    const color=palette[breaks.filter(v=>value>=v).length];
    const intensity=(t.seed%4+5)/8;
    const h=flat?0:t.h;
    const [x,y]=p, top=y-h*z;
    if(h) {
      ctx.setTransform(a*z*scale,b*z*scale,0,z*scale,(x+t.d*c*z)*scale,(top+t.d*d*z)*scale);
      rect(0,0,t.w,h,shade(color,.54*intensity));
      if(h>14 && z>.64) {
        for(let k=3;k<h-1;k+=3.6) rect(.9,k,t.w-1.8,1.25,shade(color,.86*intensity));
        if(t.w>12) for(let k=4;k<t.w;k+=5) rect(k,1,1.2,h-1,"#101f364f");
      }
      ctx.setTransform(c*z*scale,d*z*scale,0,z*scale,(x+t.w*a*z)*scale,(top+t.w*b*z)*scale);
      rect(0,0,t.d,h,shade(color,.32*intensity));
      if(h>18 && z>.7) {
        for(let k=2;k<h-3;k+=3.6) rect(1,k,t.d-2,1.1,shade(color,.55*intensity));
        rect(1,0,1,h,shade(color,.9*intensity));
      }
    }
    ctx.setTransform(a*z*scale,b*z*scale,c*z*scale,d*z*scale,x*scale,top*scale);
    rect(0,0,t.w,t.d,shade(color,intensity*1.16));
    rect(.8,.8,t.w-1.6,t.d-1.6,shade(color,intensity*.91));
    if(t.floors>4 && !flat) {
      rect(t.w*.31,t.d*.32,t.w*.4,t.d*.4,shade(color,intensity*.64));
      rect(t.w*.26,t.d*.27,t.w*.4,t.d*.4,shade(color,intensity*1.2));
    }
    const [tx,ty]=project(t.x+t.w/2,t.y+t.d/2,h);
    pick.push({t,x:tx,y:ty,h:h*z});
  }
  ctx.setTransform(scale,0,0,scale,0,0);
  return pick;
}

// Each miniature contains exactly 100 homes. Rank is stable across the two scenes.
function miniature(owners) {
  const cells=[];
  for(let i=0;i<10;i++) for(let j=0;j<10;j++) {
    const rank=(i*37+j*10)%100;
    const h=9+(rank*47%32),x=200+18*(i-j)+(i>=5?5:0)-(j>=5?5:0),
      y=53+8*(i+j)+(i>=5?4:0)+(j>=5?4:0);
    const color=rank<owners?"#55dfbb":"#ab8afd";
    cells.push(`<g transform="translate(${x} ${y-h})" fill="${color}">
      <path d="M-14 0L0 6L14 0V${h}L0 ${h+6}L-14 ${h}Z"/>
      <path fill="#0c1527" opacity=".42" d="M-14 0L0 6V${h+6}L-14 ${h}Z"/>
      <path fill="#0c1527" opacity=".66" d="M14 0L0 6V${h+6}L14 ${h}Z"/>
      ${Array.from({length:Math.floor((h-2)/5)},(_,k)=>`<path stroke="#0d1725" opacity=".58" fill="none" d="M-14 ${5*k+4}l14 6 14 -6"/>`).join("")}
      <path d="M-14 0L0 -6L14 0L0 6Z"/>
      <path fill="#0c1527" opacity=".16" d="M-7 0L0 -3L7 0L0 3Z"/>
    </g>`);
  }
  return `<svg viewBox="0 0 400 235" role="img" aria-label="${owners} resident purchases, ${100-owners} investor purchases">
    <path d="M4 128L200 39L396 128V133L200 224L4 133Z" fill="#233449"/>
    <path d="M4 128L200 39L396 128L200 217Z" fill="#384b60"/>
    <path d="M106 84L295 173M106 173L295 84" fill="none" stroke="#bfcede" stroke-dasharray="3 3"/>
    ${cells.join("")}</svg>`;
}
