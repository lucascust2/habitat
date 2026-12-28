// Original line art. Keep plant, window and skyline details stable between visits.
function tower() {
  let seed = 128;
  const random = () => (seed = seed * 16807 % 2147483647) / 2147483647;
  const repeat = (count, draw) => Array.from({length: count}, (_, i) => draw(i)).join("");
  const ink = "#172e30", paper = "#f8f2df", shadow = "#97a49a";
  const box = (x,y,w,h,fill = ink) =>
    `<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${fill}"/>`;
  const texture = (id, spacing, stroke, angle) => `
    <pattern id="${id}" patternUnits="userSpaceOnUse" width="${spacing}" height="${spacing}" patternTransform="rotate(${angle})">
      <path d="M0 0V${spacing}" stroke="${stroke}" stroke-width="1.4"/>
    </pattern>`;
  function cityLayer(start, color) {
    return repeat(22, j => {
      const x = j * 42, y = start + Math.round(random() * 160);
      const w = 22 + random() * 46;
      return `<g transform="translate(${x} ${y})" fill="${color}">
        <path d="M0 280V0H${w}V280ZM6 0V-7H${w-7}V0M10 0v-28h1V0" />
        ${box(2,4,w*.7,259,"url(#city)")}</g>`;
    });
  }
  function leaves(x,y,size,fill) {
    return `<g transform="translate(${x} ${y}) scale(${size})" fill="${fill}">
      ${repeat(14, () => `<path transform="rotate(${random()*188-94}) scale(${.5+random()})"
        d="M0 0Q-4 -12 1 -16 Q5 -9 0 0"/>`)}</g>`;
  }
  function tree(x,y,scale) {
    return `<g transform="translate(${x} ${y}) scale(${scale})">
      <path d="M-6 250L-2 34L-42 -12L0 26L17 -36L3 31L55 -17L3 38L8 250Z" fill="${ink}"/>
      ${repeat(44, () => {
        const dx = random() * 160 - 80;
        const dy = -random()*87 + dx*dx/170;
        return leaves(dx,dy,1.45,random()>.82 ? "#596d60" : ink);
      })}</g>`;
  }
  function palm(x,y,s) {
    return `<g transform="translate(${x} ${y}) scale(${s})" fill="${ink}">
      <path d="M-4 2Q23 150 2 410H24Q32 130 3 0"/>
      ${repeat(14, i => `<g transform="scale(${i%2 ? -1 : 1} 1) rotate(${i*8-57})">
      <path d="M0 0Q68 -70 158 -11Q69 -62 0 4Z"/>
      ${repeat(36, k => {
        const t = (k+1)/38;
        const px = 136*t+22*t*t, py = -140*t + 129*t*t;
        const h = Math.sin(t*Math.PI)*(19+random()*24);
        return `<path d="M${px} ${py}q12 -4 21 ${h}q-9 -15 -21 ${5-h}Z"/>`;
      })}</g>`)}</g>`;
  }
  // Both façades converge on a common horizon below the roof.
  function floor(i, side) {
    const y = 122 + i*46;
    const slope = (514-y) * (side ? .00102 : .00064);
    const w = side ? 167 : 295;
    const base = side ? shadow : paper;
    const pane = (x, width, light) => `
      ${box(x,5,width,35)}
      ${box(x+2,9,width-4,29, light ? "#dbd6bf" : "#485958")}
      ${box(x+2,9,width-4,29,light ? "url(#glass)" : "url(#slats)")}
      ${box(x+width*.54,8,1.6,31)}${box(x+1,13,width-2,1)}
      ${box(x+width/2+2,10,1,27,paper)}`;
    const railing = (x,width) => `
      ${box(x,25,width,2)}${box(x,38,width,1)}
      ${repeat(Math.floor(width/4), j => box(x+j*4,26,j%5 ? .8 : 1.8,15))}`;
    const highlight = !side && i === 5;
    return `<g transform="matrix(${side ? 1 : -1} ${slope} 0 1 490 ${y})">
      ${box(0,0,w,49,base)}
      ${box(0,1,w,7,ink)}
      ${box(0,5,w,45,"url(#etch)")}
      ${side ? `
        ${box(0,0,55,40)}${pane(8,38,false)}
        ${box(49,0,118,50,"url(#slats)")}
        ${pane(68,27,i%4===0)}${pane(120,24,false)}
        ${box(157,0,7,48,ink)}${railing(0,54)}
        ${box(0,40,58,7,shadow)}${box(0,41,58,5,"url(#slats)")}
      ` : `
        ${box(0,2,147,40)}${pane(9,42,random()>.6)}${pane(54,49,random()>.6)}
        ${box(106,8,36,32,"url(#slats)")}
        ${pane(176,31,random()>.6)}${pane(213,32,random()>.6)}
        ${box(152,0,9,50,ink)}${box(253,0,40,50,"url(#glass)")}
        ${box(257,7,29,28)}
        ${box(0,0,5,42,paper)}
        ${highlight ? box(1,3,145,39,"#e65329") + box(12,7,87,33,"#ff9d56") + box(50,7,4,34) : ""}
        ${random()>.2 ? leaves(116,33,.87,ink)+box(110,32,12,10,base) : ""}
        ${random()>.55 ? leaves(24,34,.72,ink) : ""}
        ${railing(-3,153)}${railing(172,76)}
        ${box(-3,40,154,7,paper)}${box(169,40,78,6,paper)}
        ${box(-3,40,154,1.25)}${box(169,40,78,1)}
        ${box(292,0,3,48)}
      `}
      ${box(0,46,w,1.4)}</g>`;
  }
  return `<svg aria-hidden="true" viewBox="0 0 840 760" xmlns="http://www.w3.org/2000/svg">
    <defs>
      ${texture("city",6,paper,0)}${texture("etch",3,shadow,34)}
      ${texture("slats",3.2,ink,90)}${texture("glass",3,ink,0)}
      <filter id="grain" x="0%" y="0%" width="100%" height="100%">
        <feTurbulence type="fractalNoise" baseFrequency=".65" numOctaves="3" stitchTiles="stitch"/>
        <feColorMatrix type="saturate" values="0"/>
        <feComposite in2="SourceGraphic" operator="in"/>
      </filter>
      <linearGradient id="mist"><stop stop-color="white" stop-opacity="0"/><stop offset=".28" stop-color="white"/></linearGradient>
      <mask id="haze"><rect width="840" height="760" fill="url(#mist)"/></mask>
    </defs>
    <circle cx="555" cy="304" r="265" fill="#ee5830"/>
    <g mask="url(#haze)">
      ${cityLayer(312,"#c4c3b1")}${cityLayer(432,"#889790")}
      <path fill="#506865" d="M768 680V396h14v-22h6l3-96 4 96h4v22h16v284Z"/>
      ${box(771,401,34,260,"url(#city)")}
    </g>
    <g fill="none" stroke="${ink}" stroke-width="1.5">
      <path d="M395 147V40m-17 30 34-10m-30 19 26-8m19 90V90m-7 11 19-6M573 166V74m-20 12 37 13m-35-6 28 10M371 173V96"/>
    </g>
    <g stroke="${ink}" stroke-width="1.8">
      <path fill="${paper}" d="M335 173v-54l118-31v75Z"/>
      <path fill="${ink}" d="M453 88l88 35v60l-88-13Z"/>
      <path fill="url(#glass)" d="M344 156v-32l103-27v55Z"/>
      <path fill="${paper}" d="M190 206v-19l300-80v19Z"/>
      <path fill="${shadow}" d="M490 107l171 72v17l-171-70Z"/>
    </g>
    ${repeat(14,i => floor(i,false)+floor(i,true))}
    <path fill="${ink}" d="M0 728Q106 698 254 730T840 685V760H0Z"/>
    ${tree(208,700,.86)}${tree(294,740,.77)}${tree(85,744,.65)}
    ${palm(714,467,.97)}${palm(783,570,.73)}
    ${tree(617,730,.85)}${tree(750,700,1.2)}${tree(825,653,.66)}
    ${palm(137,584,.58)}
    <g fill="${ink}">${[[111,219,1],[174,138,.65],[221,113,.48],[80,170,.54],[125,140,.3]].map(([x,y,s])=>
      `<path transform="translate(${x} ${y}) scale(${s})" d="M0 0Q18 -2 24 6Q33 -10 51 -12Q34 -7 24 13Q16 4 0 0"/>`).join("")}</g>
    <path d="M290 304a265 265 0 1 1 530 0a265 265 0 1 1 -530 0M195 204L490 122L657 194V760H195Z" filter="url(#grain)" opacity=".38" style="mix-blend-mode:multiply"/>
  </svg>`;
}

function block() {
  const flats = Array.from({length:100}, (_,i) => {
    const x = 46 + (i%10)*48, y = 76 + Math.floor(i/10)*41;
    return `<g class="flat" transform="translate(${x} ${y})">
      <path fill="#233d42" d="M0 0h42v36H0z"/>
      <path fill="currentColor" d="M2 3h40v33H2z"/>
      <path fill="#243c40" d="M3 3h38v3H3zM16 5h2v31h-2zM32 5h1v31h-1z"/>
      ${i%3 ? '<path fill="#28444a" d="M6 29l-1 -5h8l-1 5zm3 -5q-8 -3 -5 -8l4 6q-4 -14 1 -10l1 8q1 -8 5 -5l-5 9z"/>' : '<path fill="#1e383f" d="M9 3h1v9l5 6H4l5 -6Z"/>'}
      <path class="resident" fill="#233d42" d="M22 17a3 3 0 1 1 6 0a3 3 0 1 1 -6 0M20 33V24Q25 17 30 24V33z"/>
      <path class="rental" fill="#233d42" d="M19 9h12v4H19zM19 15h12v3H19zM19 20h12v2H19z"/>
      <path stroke="#233d42" fill="none" d="M-2 29h46m-45 3h45M4 29v7m7 -7v7m7 -7v7m7 -7v7m7 -7v7m7 -7v7"/>
    </g>`;
  }).join("");
  return `<svg viewBox="0 0 566 520" aria-hidden="true">
    <path fill="#385258" d="M35 508V60h490l25 22v426zM91 61V37h84v24zM412 64V28h61v36z"/>
    <path stroke="#1d343a" stroke-width="2" d="M119 45V6m-14 14 33-6m-26 13 18-3m306 7V7"/>
    <path fill="#fdf2d9" d="M33 506V61h493v445Z"/>
    ${flats}
    <path fill="#223e43" d="M24 60h511v9H24zM9 503h548v8H9z"/>
    ${Array.from({length:10},(_,i)=>boxLine(112+i*41)).join("")}
  </svg>`;
}
function boxLine(y) {
  return `<rect x="29" y="${y}" width="504" height="3" fill="#435c59"/>`;
}
