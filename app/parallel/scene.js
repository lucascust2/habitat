// Coordinates are in local projected meters, east and south of the scene origin.
function points(flat) {
  return Array.from({length:flat.length/2},(_,i)=>[flat[i*2],flat[i*2+1]]);
}

function district(data,ny) {
  const center = ny ? [80,0] : [204,-198];
  const buildings=data.buildings.map(([h,year,match,flat,residential],id)=>{
    const ring=points(flat);
    const x=ring.reduce((s,p)=>s+p[0],0)/ring.length;
    const y=ring.reduce((s,p)=>s+p[1],0)/ring.length;
    const area=ring.reduce((s,[x,y],j)=>{
      const next=ring[(j+1)%ring.length];
      return s+x*next[1]-y*next[0];
    },0)/2;
    if(area<0)ring.reverse();
    return {ring,h,year,match,residential,x,y,id,area:Math.abs(area)};
  });
  const lines=data.names.map(([name,path])=>({name,line:points(path)}));
  const roads=data.roads.map(([w,p])=>[w,points(p)]);
  return {buildings,center,lines,roads,ny,green:data.green.map(points),water:data.water.map(points)};
}

function streetDistance(b,street) {
  let closest=Infinity,point;
  const p=street.line;
  for(let i=1;i<p.length;i++){
    const [x,y]=p[i-1], dx=p[i][0]-x,dy=p[i][1]-y;
    const t=clamp(((b.x-x)*dx+(b.y-y)*dy)/(dx*dx+dy*dy||1),0,1);
    const distance=Math.hypot(b.x-x-t*dx,b.y-y-t*dy);
    if(distance<closest){
      closest=distance;
      point={x:x+t*dx,y:y+t*dy,dx,dy};
    }
  }
  return {closest,...point};
}

function cameraFor(scene) {
  const [x,y]=scene.center;
  return {x,y,zoom:1,angle:scene.ny?.12:-.13,flat:false};
}

function smooth(t){
  t=clamp(t,0,1);
  return t*t*(3-2*t);
}

// Spread construction within a recorded year. For long jumps, overlap cohorts
// so even a tower crossing several decades has time to rise visibly.
function growth(b,year,motion){
  if(!motion)return b.year<=year?1:0;
  const {from,to,t}=motion;
  const first=Math.min(from,to),last=Math.max(from,to);
  if(b.year<=first)return 1;
  if(b.year>last)return 0;
  const progress=from<to?t:1-t;
  const delay=.48*(b.year-first-1)/Math.max(1,last-first-1)+.16*(b.id*37%101)/100;
  return smooth((progress-delay)/(last-first===1?.84:.36));
}

function renderMap(canvas,scene,cam,view) {
  const ctx=canvas.getContext("2d"),W=canvas.clientWidth,H=canvas.clientHeight;
  if(!W||!H)return [];
  const dpi=Math.min(devicePixelRatio,2);
  if(canvas.width!==Math.round(W*dpi)||canvas.height!==Math.round(H*dpi)){
    canvas.width=Math.round(W*dpi);canvas.height=Math.round(H*dpi);
  }
  ctx.setTransform(dpi,0,0,dpi,0,0);
  const {year,selected}=view;
  const z=cam.zoom*(scene.ny?1.72:1.25)*clamp(Math.min(view.frame/520,H/510),.69,1.3);
  const slope=cam.flat?1:.65;
  const c=Math.cos(cam.angle),s=Math.sin(cam.angle);
  const ox=W*.5,oy=H*.52;
  const project=(x,y)=>[ox+z*((x-cam.x)*c-(y-cam.y)*s),oy+z*slope*((x-cam.x)*s+(y-cam.y)*c)];
  const inFrame=([x,y],pad)=>x>-pad&&x<W+pad&&y>-pad&&y<H+pad;
  canvas.projection={z,slope,c,s};
  function path(pts,close=true) {
    ctx.beginPath();
    for(const [x,y] of pts)ctx.lineTo(x,y);
    if(close)ctx.closePath();
  }
  function stroke(color,w) {
    ctx.strokeStyle=color;ctx.lineWidth=w;ctx.stroke();
  }
  function fill(color){ctx.fillStyle=color;ctx.fill()}
  const projectPoint=p=>project(...p);
  const drawRoads=[];
  ctx.fillStyle="#192a3a";ctx.fillRect(0,0,W,H);
  const boundary=scene.ny?630:1020;
  path([[-1,-1],[1,-1],[1,1],[-1,1]].map(([x,y])=>project(x*boundary,y*boundary)));
  fill("#233747");
  for(const [group,color] of [[scene.water,"#0a3349"],[scene.green,"#205348"]]){
    for(const shape of group){
      path(shape.map(projectPoint));fill(color);
    }
  }
  const rng=randomSource(391);
  ctx.lineJoin="round";ctx.lineCap="round";
  for(const [width,line] of scene.roads) {
    const pts=line.map(projectPoint);
    if(!pts.some(p=>inFrame(p,200*z))&&pts.length>15)continue;
    drawRoads.push([width,pts]);
    path(pts,false);stroke(width>7?"#7a8790":"#485d6e",width*z*.88+2);
  }
  for(const [w,line] of drawRoads){
    path(line,false);stroke(w>7?"#344557":"#142333",w*z*.88);
  }
  ctx.lineCap="butt";
  for(const [w,line] of drawRoads){
    if(w<6)continue;
    path(line,false);ctx.setLineDash([3*z,5*z]);stroke(w>7?"#dfc58b99":"#90a3b959",.85*z);ctx.setLineDash([]);
    for(let i=1;i<line.length;i++){
      const [x,y]=line[i-1],dx=line[i][0]-x,dy=line[i][1]-y;
      const length=Math.hypot(dx,dy);
      for(let j=3;j<length;j+=12*z){
        const t=j/length;
        if(rng()>.65){
          const side=(rng()>.5?1:-1)*w*.21*z;
          const px=x+t*dx+side*dy/length,py=y+t*dy-side*dx/length;
          ctx.fillStyle=rng()>.38?"#ffdca5":"#c3def2";
          ctx.fillRect(px,py,1.6*z,1.05*z);
        }
        if(rng()>.51){
          const side=(rng()>.5?1:-1)*(w*.55+1.8)*z;
          const px=x+t*dx+side*dy/length,py=y+t*dy-side*dx/length;
          if(!inFrame([px,py],25))continue;
          const r=(2.2+3*rng())*z;
          ctx.beginPath();ctx.arc(px,py,r,0,Math.PI*2);fill("#102a30");
          ctx.beginPath();ctx.arc(px-r*.24,py-r*.33,r*.88,0,Math.PI*2);fill(rng()>.55?"#306056":"#294e4d");
        }
      }
    }
  }
  const shapes=[];
  for(const b of scene.buildings) {
    const pt=project(b.x,b.y);
    if(!inFrame(pt,(120+b.h)*z))continue;
    const built=growth(b,year,view.motion);
    const ring=b.ring.map(projectPoint);
    const height=cam.flat?0:Math.max(2,b.h)*z*.80*built;
    if(!built){
      path(ring);fill("#101d2966");stroke("#8296ac55",.65);continue;
    }
    const roof=ring.map(([x,y])=>[x,y-height]);
    const sample=view.values.get(b.id);
    const theme=sample?gapBand(sample.rate):"ordinary";
    const top=Math.max(...ring.map(p=>p[1]));
    shapes.push({b,pt,ring,roof,height,theme,top,sample,built,
      minY:Math.min(...roof.map(p=>p[1])),minX:Math.min(...ring.map(p=>p[0])),maxX:Math.max(...ring.map(p=>p[0]))});
    if(!cam.flat){
      ctx.globalAlpha=built;
      path(ring);stroke("#0a15225e",6*z);
      ctx.save();ctx.translate(height*.38,height*.24);
      path(ring);fill("#060e1b70");ctx.restore();ctx.globalAlpha=1;
    }
  }
  shapes.sort((a,b)=>a.top-b.top);
  for(const item of shapes) {
    const {b,pt,ring,roof,height,theme}=item;
    ctx.globalAlpha=cam.flat?item.built:Math.min(1,item.built*4);
    const rgb=item.sample?.rgb||(theme==="ordinary"?[84,105,128]:bands[theme].rgb);
    const factor=theme==="ordinary"?(b.h?.85:.65):1;
    const tint=k=>"rgb("+rgb.map(n=>Math.min(255,Math.round(n*k*factor))).join(",")+")";
    const active=selected===b.id;
    // The front faces are projected vertically, preserving the true roof outline.
    if(height){
      for(let i=0;i<ring.length;i++){
        const j=(i+1)%ring.length;
        const [x,y]=roof[i],dx=roof[j][0]-x,dy=roof[j][1]-y;
        if(dx>=0)continue;
        const light=.48+.24*dy/Math.hypot(dx,dy);
        path([roof[i],roof[j],ring[j],ring[i]]);
        fill(tint(light));stroke(tint(light),.65);
        if(height<7 || Math.abs(dx)<3)continue;
        const rows=Math.max(1,Math.round(b.h*item.built/3.2)),cols=Math.max(1,Math.round(-dx/(3.8*z)));
        const interval=height/rows;
        if(interval<2)continue;
        ctx.save();ctx.transform(1,dy/dx,0,1,x,y);
        ctx.fillStyle="#08172b69";
        for(let k=0;k<rows;k++)ctx.fillRect(dx+.8,interval*(k+.3),-dx-1.5,interval*.46);
        ctx.fillStyle=tint(light+.07);
        for(let k=1;k<cols;k++)ctx.fillRect(dx*k/cols,0,.78*z,height);
        if(theme!=="ordinary"||b.id%3===1){
          ctx.fillStyle=theme==="ordinary"?"#ffdfa583":tint(1.16);
          for(let k=0;k<rows;k++){
            const index=(b.id*17+k*19+i)%23;
            if(index>7)continue;
            ctx.fillRect(dx*(index%cols+1)/cols+.7,interval*(k+.3),Math.max(.8,-dx/cols-1.4),interval*.4);
          }
        }
        ctx.restore();
      }
    }
    path(roof);fill(tint(1));stroke(active?"#fff":tint(1.23),active?2:1);
    if(b.h>6 && z>.85){
      const inset=roof.map(([x,y])=>[x*.84+pt[0]*.16,y*.84+(pt[1]-height)*.16]);
      path(inset);fill(tint(.9));stroke(tint(.68),.65);
      if(b.area>85){
        ctx.save();ctx.clip();ctx.translate(pt[0],pt[1]-height);ctx.rotate((b.id%6)*.55);
        ctx.fillStyle=tint(.48);ctx.fillRect(-2*z,-1*z,6*z,4*z);
        ctx.fillStyle=tint(1.15);ctx.fillRect(-3*z,-2*z,6*z,4*z);ctx.restore();
      }
    }
  }
  ctx.globalAlpha=1;
  const labels=[];
  const candidates=scene.lines.map(l=>({...streetDistance(cam,l),name:l.name})).sort((a,b)=>a.closest-b.closest);
  ctx.textAlign="center";ctx.textBaseline="middle";ctx.font="550 11px Inter, sans-serif";
  for(const {name,x,y,dx,dy} of candidates) {
    const p=project(x,y);
    if(!inFrame(p,-50)||p[1]<100||p[1]>H-70||labels.some(q=>Math.hypot((p[0]-q[0])*.68,p[1]-q[1])<106))continue;
    labels.push(p);
    const a=Math.atan2(slope*(dx*s+dy*c),dx*c-dy*s);
    ctx.save();ctx.translate(...p);ctx.rotate(Math.abs(a)>Math.PI/2?a+Math.PI:a);
    ctx.strokeStyle="#081723ec";ctx.lineWidth=3.6;ctx.strokeText(name,0,0);
    ctx.fillStyle="#e3edf4";ctx.fillText(name,0,0);ctx.restore();
    if(labels.length>=4)break;
  }
  const focus=shapes.find(t=>t.b.id===selected);
  if(focus){
    const [x,y]=focus.pt;
    path(focus.roof);stroke("white",2.4);
    path([[x,y-focus.height],[x,y-focus.height-27]],false);stroke("#fff",1.8);
    ctx.beginPath();ctx.arc(x,y-focus.height-30,5,0,Math.PI*2);fill("#fff");stroke("#16202b",1);
  }
  return shapes;
}

function hitTest(canvas,items,x,y) {
  const ctx=canvas.getContext("2d");
  function inside(poly){
    ctx.beginPath();
    for(const p of poly)ctx.lineTo(...p);
    return ctx.isPointInPath(x,y);
  }
  ctx.save();ctx.resetTransform();
  try {
    for(let j=items.length-1;j>=0;j--){
      const {b,roof,ring,top,minY,minX,maxX}=items[j];
      if(y>top||y<minY||x<minX||x>maxX)continue;
      if(inside(roof))return b;
      for(let i=0;i<ring.length;i++){
        const k=(i+1)%ring.length;
        if(inside([roof[i],roof[k],ring[k],ring[i]]))return b;
      }
    }
    return null;
  } finally {ctx.restore()}
}
