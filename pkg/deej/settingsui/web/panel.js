import {html, svg, render} from 'lit';

const icons = {
 master: svg`<path fill="#008de4" d="M1 4 11 2.6V12H1zm11-1.6L24 1v11H12zM1 13h10v9.4L1 21zm11 0h12v11l-12-1.4z"/>`,
 'spotify.exe': svg`<circle cx="12" cy="12" r="12" fill="#1ed760"/><path d="M4 8Q12 5 20 9M5 12Q12 9.5 19 13M6 16Q12 14 17 17" stroke="black" stroke-width="2" fill="none"/>`,
 'chrome.exe': svg`<circle cx="12" cy="12" r="12" fill="#e94235"/><path fill="#34a853" d="M2 5.4 12 22l-1 2A12 12 0 0 1 2 5.4"/><path fill="#fbbc04" d="M12 7h11a12 12 0 0 1-12 17l6-11z"/><circle cx="12" cy="12" r="5" fill="#4285f4" stroke="white"/>`,
 'discord.exe':svg`<path fill="#5865f2" d="M4 5l5-2 1 2h4l1-2 5 2q4 6 4 13l-6 3-2-3H8l-2 3-6-3Q0 11 4 5"/><g fill="white"><ellipse cx="8" cy="12" rx="2" ry="2.5"/><ellipse cx="16" cy="12" rx="2" ry="2.5"/></g>`,
 'steam.exe':svg`<circle cx="12" cy="12" r="12" fill="#14345a"/><g fill="none" stroke="white"><circle cx="16" cy="8" r="4"/><circle cx="8" cy="16" r="3"/><path d="M1 13l7 3 6-6" stroke-width="3"/></g>`,
 'firefox.exe':svg`<circle cx="12" cy="13" r="10" fill="#6342de"/><path fill="#ff7319" d="M3 4l1 4 6-4-1 4 5 3-5 1q-4 6 4 6Q24 15 13 0Q25 4 23 15C20 30-7 25 3 4"/>`
};
const tickMarks = Array.from({length:51},(_,i)=>svg`
 <path transform="rotate(${i*5.4-135} 100 100)" d="M100 12v${i%5?5:8}" stroke-width=${i%5?1:2}/>`);
const labels = [0,25,50,75,100].map((n,i)=>{
 const angle=(i-2)*Math.PI*0.375;
 return svg`<text x=${100+(i===1||i===3?108:95)*Math.sin(angle)} y=${104-(i===1||i===3?108:97)*Math.cos(angle)+(i===4||i===0?6:0)}>${n}</text>`;
});
const dots=Array.from({length:11},()=>html`<i></i>`);
const speaker=svg`<path d="M2 9h4l6-5v16l-6-5H2z" fill="currentColor" stroke="none"/>`;
const pad=n=>String(n).padStart(2,'0');

export function renderPanel(model, friendly, assign, mute) {
 const bays=Array.from({length:5},(_,id)=>{
  const targets=model.slider_mapping[id]||[], key=targets[0]?.toLowerCase();
  const label=key==='master'?'Windows':key?friendly(targets[0]).replace(/\.exe$/i,''):'Assign';
  const icon=icons[key];
  return html`<section class="bay" aria-label=${'Slider '+(id+1)}>
   <div class="bay-id">${pad(id+1)}<span class="channel-state"></span></div>
   <div class="instrument" role="meter" aria-label=${'Fader '+(id+1)} aria-valuemin="0" aria-valuemax="100">
    <svg viewBox="0 0 200 183" aria-hidden="true">${tickMarks}${labels}
     <circle class="dial-arc" cx="100" cy="100" r="78" transform="rotate(135 100 100)" pathLength="400"/>
    </svg>
    <div class="dial"><i></i><b>—</b></div>
   </div>
   <div class="lamps" aria-hidden="true"><div title="Live signal">${dots}</div><div title="Peak hold">${dots}</div></div>
   <button class="mute-key" disabled aria-label=${'Mute slider '+(id+1)} @click=${()=>mute(id)}>
    <svg viewBox="0 0 24 24">${speaker}<path class="sound" d="M16 8q4 4 0 8m3-11q7 7 0 14"/><path class="silent" d="M16 9l6 6m0-6-6 6"/></svg>
   </button>
   <button class="patch" aria-label=${'Change slider '+(id+1)+' assignment'} title=${targets.join(', ')||'Choose an application'} @click=${()=>assign(id)}>
    ${icon?html`<svg viewBox="0 0 24 24">${icon}</svg>`:html`<strong>${key?label[0].toUpperCase():'+'}</strong>`}
    <span>${label}</span>${targets.length>1?html`<small>+${targets.length-1}</small>`:''}<i></i>
   </button>
  </section>`;
 });
 render(bays,document.getElementById('bays'));
}

export function refreshPanel(status, live, fresh, ready, snapshotPositions) {
 const {serial={},audio={}}=status;
 const panel=audio.panel;
 const connection=document.getElementById('panel-link');
 connection.classList.toggle('linked',!!fresh);
 connection.textContent=!live?'Offline':fresh?'Connected':serial.connected?'Waiting':'Disconnected';
 document.getElementById('panel-start').hidden=live;
 document.getElementById('panel-alert').textContent=live?panel?.error||audio.config_error||'':'';
 document.querySelectorAll('.bay').forEach((bay,id)=>{
  const raw=serial.positions?.[id];
  const pct=fresh && Number.isFinite(raw)?Math.min(100,Math.max(0,Math.round(raw*100))):null;
  const meter=bay.querySelector('.instrument');
  const button=bay.querySelector('.mute-key');
  const channel=live && ready && panel?.channels?.[id];
  // The 50 ms stream may have moved ahead of the Windows snapshot.
  // Compare only levels sampled with the same rounded fader position.
  const level = Math.round(snapshotPositions?.[id]*100)===pct ? audio.windows_levels?.[id] : undefined;
  const signature=[pct,level,ready,channel?.active,channel?.muted,channel?.peak,channel?.hold,!!panel?.token].join('|');
  if(bay.dataset.reading===signature && !bay.dataset.pending)return;
  if(Number(bay.dataset.pending)>performance.now())return;
  delete bay.dataset.pending;
  bay.dataset.reading=signature;
  if(pct===null) meter.removeAttribute('aria-valuenow');
  else meter.setAttribute('aria-valuenow',pct);
  // The dial always follows the physical fader. A Windows level can differ
  // during pickup. Missing or mixed levels use the protocol sentinel 255.
  const hasLevel=ready && live && channel?.active && pct!==null && Number.isFinite(level) && level>=0 && level<=100;
  const state=bay.querySelector('.channel-state');
  const muted=!!channel?.muted;
  const caption=muted?'Muted':hasLevel && level!==pct?'Windows '+level+'%':'';
  if(state.textContent!==caption) state.textContent=caption;
  bay.classList.toggle('muted',muted);
  meter.title=pct===null?'Fader unavailable':'Fader '+pct+'%'+(hasLevel?' · Windows '+level+'%':'');
  meter.setAttribute('aria-valuetext',meter.title);
  meter.style.setProperty('--angle',((pct||0)*2.7-135)+'deg');
  meter.style.setProperty('--arc',(pct||0)*3+' 400');
  meter.querySelector('b').textContent=pct===null?'—':pct+'%';

  button.disabled=!channel?.active || !panel?.token;
  button.title=!ready?'Apply settings first':button.disabled?'No active audio target':channel.muted?'Unmute':'Mute';
  button.setAttribute('aria-pressed',String(muted));
  bay.querySelectorAll('.lamps div').forEach((row,i)=>{
   const value=channel?.[i?'hold':'peak']||0;
   const lit=Math.ceil(11*Math.sqrt(value));
   Array.from(row.children).forEach((dot,n)=>dot.classList.toggle('lit',n<lit));
  });
 });
}
