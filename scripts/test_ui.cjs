const assert=require('node:assert/strict');
const fs=require('node:fs/promises');
const path=require('node:path');
const {chromium}=require(process.env.PLAYWRIGHT_CORE_PATH||'playwright-core');
(async()=>{
 const root=path.resolve(__dirname,'..');const web=path.join(root,'pkg/deej/settingsui/web');
 const [template,css,js]=await Promise.all(['index.html','styles.css','dist/app.js'].map(file=>fs.readFile(path.join(web,file),'utf8')));
 const html=template.replace('/*STYLE*/',()=>css).replace('/*SCRIPT*/',()=>js);
 const browser=await chromium.launch({channel:'msedge',headless:true,chromiumSandbox:true});
 try{
  const errors=[];const preview=await browser.newPage({viewport:{width:1536,height:1024}});
  preview.on('pageerror',e=>errors.push(e.message));
  const previewVersion='v'+(await fs.readFile(path.join(root,'VERSION'),'utf8')).trim();
  await preview.evaluate((version)=>{
   const mapping={0:['master'],1:['spotify.exe'],2:['discord.exe'],3:['chrome.exe'],4:['steam.exe']};
   const profile={slider_mapping:mapping,display:{view:'mixer',flip:false,focus_seconds:2,labels:Array(5).fill('')},buttons:Array.from({length:4},(_,slider)=>({kind:'mute_slider',slider,value:''}))};
   window.calls=[];
   window.chrome={webview:{postMessage:msg=>{
    const {id,method,params}=JSON.parse(msg);
    let result;
    if(method==='initial')result={settings:{...structuredClone(profile),controller:'esp32s3',profiles:[{...structuredClone(profile),name:'Studio'}],noise_reduction:'default'},version,revision:'1'};
    if(method==='status')result={live:!window.offline,status:{serial:{connected:true,port:'Deej S3',panel_feedback:true,display_style:true,display_pages:true,custom_saver:true,last_frame:new Date().toISOString(),positions:window.endpoints?[0,1,.5,.25,.75]:[.82,.56,.38,.24,.71]},audio:{windows_levels:[window.pickupTest?45:82,255,12,24,71],config_revision:'1',targets:['firefox.exe'],panel:{token:'token',channels:[.72,.25,0,.045,.55].map((peak,i)=>({active:true,muted:i===2,peak,hold:peak}))}}}};
    if(method==='panel')window.calls.push(params);
    if(method==='levels' && window.stream)result={connected:true,last_frame:new Date().toISOString(),positions:[.42,.56,.38,.24,.71],panel:{token:'token',channels:[{active:true}]}};
    queueMicrotask(()=>window.deejReceive({id,result}));
   }}};
  },previewVersion);
  await preview.setContent(html);
  await preview.locator('.mute-key[aria-pressed=true]').waitFor({timeout:5000});
  assert.deepEqual(await preview.locator('.fader-value').allTextContents(),['82%','56%','38%','24%','71%']);
  const rails=preview.locator('.instrument');
  assert.equal(await rails.nth(2).evaluate(el=>el.style.getPropertyValue('--signal')),'0%');
  assert.deepEqual(await rails.first().evaluate(el=>['--signal','--hold','--position'].map(k=>el.style.getPropertyValue(k))),['85%','85%','82%']);
  assert.deepEqual(await preview.locator('.channel-state').allTextContents(),['','','Muted','','']);
  await preview.locator('#edit-mixer').focus();
  await preview.keyboard.press('Enter');
  assert.ok(await preview.locator('#show-panel').evaluate(el=>el===document.activeElement));
  await preview.keyboard.press('Enter');
  assert.ok(await preview.locator('#edit-mixer').evaluate(el=>el===document.activeElement));
  await preview.locator('#edit-mixer').evaluate(el=>el.blur());
  await preview.evaluate(()=>document.getAnimations().map(a=>a.finish()));
  for(const mode of ['silver','graphite']){
   await preview.setViewportSize({width:990,height:660});
   if(mode==='graphite'){
    await preview.click('#edit-mixer');
    await preview.click('#theme');
    await preview.click('#show-panel');
   }
   assert.equal(await preview.locator('#face').evaluate(el=>getComputedStyle(el).backgroundColor),
    mode==='silver'?'rgb(233, 235, 237)':'rgb(27, 29, 32)');
   assert.equal(await preview.locator('.wordmark i').evaluate(el=>getComputedStyle(el).backgroundColor),'rgb(235, 108, 55)');
   if(process.env.UI_SCREENSHOT_DIR){
    await fs.mkdir(process.env.UI_SCREENSHOT_DIR,{recursive:true});
    await preview.mouse.move(0,0);
    await preview.screenshot({path:path.join(process.env.UI_SCREENSHOT_DIR,mode+'.png')});
    await preview.screenshot({path:path.join(process.env.UI_SCREENSHOT_DIR,'deej-'+mode+'.jpg'),type:'jpeg',quality:94});
    await preview.setViewportSize({width:1060,height:730});
    await preview.click('#edit-mixer');
    for(const id of ['mixer','device','s3','diagnostics']){
     await preview.locator('[data-page="'+id+'"]').click();
     await preview.mouse.move(0,0);
     await preview.evaluate(()=>document.getAnimations().forEach(a=>a.finish()));
     await preview.screenshot({path:path.join(process.env.UI_SCREENSHOT_DIR,mode+'-'+id+'.png')});
    }
    await preview.locator('[data-page="mixer"]').click();
    await preview.click('#show-panel');
   }
  }
  await preview.click('#edit-mixer');
  await preview.click('[data-page="mixer"]');
  const strips=preview.locator('#cards .slider-card');
  assert.equal(await strips.count(),5);
  assert.equal(await strips.nth(2).locator('.muted-symbol').isVisible(),true);
  assert.equal(await strips.nth(2).getAttribute('data-signal'),'0');
  assert.equal(await strips.first().getAttribute('data-signal'),'85');
  for(const width of [1180,880,786]){
   await preview.setViewportSize({width,height:650});
   const layout=await strips.evaluateAll(cards=>cards.every(card=>{
    const rail=card.querySelector('.meter').getBoundingClientRect();
    const cap=card.querySelector('.fader-cap').getBoundingClientRect();
    const pct=Number(card.querySelector('.meter').getAttribute('aria-valuenow'));
    return cap.width>0 && Math.abs(cap.top+cap.height/2-(rail.bottom-rail.height*pct/100))<1 && card.scrollWidth<=card.clientWidth+1;
   }));
   assert.ok(layout,'Settings fader alignment at '+width);
  }
  await preview.click('#show-panel');
  await preview.evaluate(()=>window.endpoints=true);
  await preview.waitForFunction(()=>document.querySelector('.fader-value').textContent==='0%',null,{timeout:3000});
  assert.equal(await preview.locator('.fader-value').nth(1).textContent(),'100%');
  for(const [width,height] of [[1180,810],[880,610],[786,540],[590,406]]){
   await preview.setViewportSize({width,height});
   const aligned=await rails.evaluateAll(elements=>elements.every(el=>{
    const track=el.getBoundingClientRect();
    const cap=el.querySelector('.fader-cap').getBoundingClientRect();
    const expected=track.bottom-track.height*Number(el.getAttribute('aria-valuenow'))/100;
    const bay=el.closest('.bay');
    return cap.width>0 && Math.abs(cap.top+cap.height/2-expected)<1 &&
      cap.top>=bay.querySelector('.bay-id').getBoundingClientRect().bottom &&
      cap.bottom<=bay.querySelector('.channel-state').getBoundingClientRect().top;
   }));
   assert.ok(aligned,'Front fader alignment at '+width);
   assert.ok(await preview.locator('#face').evaluate(el=>el.scrollWidth<=el.clientWidth+1 && el.scrollHeight<=el.clientHeight+1),'Panel overflow '+width);
  }
  await preview.evaluate(()=>{window.endpoints=false;window.pickupTest=true;});
  await preview.waitForFunction(()=>document.querySelector('.channel-state').textContent==='Windows 45%',null,{timeout:3000});
  assert.equal(await preview.locator('.fader-value').first().textContent(),'82%');
  // Exercise a live mismatch before editing assignments disables the panel.
  await preview.evaluate(()=>window.stream=true);
  await preview.waitForFunction(()=>document.querySelector('.fader-value').textContent==='42%',null,{timeout:3000});
  assert.equal(await preview.locator('.channel-state').first().textContent(),'');
  await preview.evaluate(()=>window.stream=false);
  await preview.waitForFunction(()=>document.querySelector('.channel-state').textContent==='Windows 45%',null,{timeout:3000});
  await preview.locator('.mute-key').nth(2).click();
  assert.ok(await preview.evaluate(()=>calls.some(c=>c.id===2&&c.token==='token')));
  await preview.locator('.patch').first().click();
  await preview.locator('#assigned button').click();
  await preview.getByRole('button',{name:/Firefox/}).click();
  assert.equal(await preview.locator('.patch span').first().textContent(),'Firefox');
  assert.ok(await preview.locator('#save').isVisible());
  assert.ok(await preview.locator('.mute-key').first().isDisabled());
  await preview.locator('#edit-mixer').click();
  await preview.locator('#show-panel').click();
  await preview.evaluate(()=>window.stream=true);
  await preview.waitForFunction(()=>document.querySelector('.fader-value').textContent==='42%',null,{timeout:3000});
  assert.equal(await preview.locator('.channel-state').first().textContent(),'');
  await preview.evaluate(()=>window.offline=true);
  await preview.locator('#panel-start').waitFor({timeout:3000});
  assert.equal(await preview.locator('.fader-value').first().textContent(),'—');
  assert.equal(await preview.locator('.instrument .fader-cap:visible').count(),0);
  await preview.close();
  // A previously saved Graphite preference must apply before the first status reply.
  const restored=await browser.newPage();
  await restored.setContent(html.replace('data-theme="light"','data-saved-theme data-theme="dark"'));
  assert.equal(await restored.locator('html').getAttribute('data-theme'),'dark');
  assert.equal(await restored.locator('#theme span').textContent(),'Silver · Light mode');
  await restored.close();
  const page=await browser.newPage({viewport:{width:1180,height:850}});page.on('pageerror',error=>errors.push(error.message));
  await page.goto('about:blank');
  await page.evaluate(()=>{
   window.fixture={settings:{slider_mapping:{0:['master'],1:['discord.exe']},com_port:'COM4',baud_rate:9600,invert_sliders:false,noise_reduction:'default'},revision:'initial',startup:false,ports:['COM4','COM7'],outputs:[{id:'speaker-id',name:'Speakers',available:true},{id:'headphones-id',name:'Headphones',available:true}],filename:'C:/Deej/config.yaml',version:'test-preview',has_backup:true,live:true,saved:null,conflict:false};
   window.chrome={webview:{postMessage:message=>{const req=JSON.parse(message);const f=window.fixture;let result=null,error='';switch(req.method){
    case 'initial':result={has_crash:!f.dismissed,crash_log_unavailable:true,settings:structuredClone(f.settings),revision:f.revision,startup:f.startup,ports:f.ports,audio_outputs:f.outputs,filename:f.filename,version:f.version,has_backup:f.has_backup};break;
    case 'status':result={live:f.live,status:{serial:{connected:true,port:f.settings.controller==='esp32s3'?'Deej S3':'COM4',device_id:f.settings.controller==='esp32s3'?'TEST-S3':'',display_style:f.settings.controller==='esp32s3',display_pages:f.settings.controller==='esp32s3',saver_enabled:true,saver_seconds:25,positions:[.3,.5,.8,0,1],raw_positions:f.raw||[87,500,800,0,1000],panel_feedback:true,custom_saver:!!f.supportsGIF,saver_key:f.settings.display?.saver_key,saver_percent:f.progress||0,max_saver_us:12456,min_heap_bytes:102400,last_frame:new Date().toISOString()},audio:{default_output:f.output||'Speakers',windows_levels:[67,50,255,0,100],targets:['discord.exe','firefox.exe','master'],p95_apply_ms:2.4,config_revision:f.revision}}};break;
    case 'save':if(f.conflict){error='settings changed outside this window';break;}f.saved=structuredClone(req.params);f.settings=structuredClone(req.params.settings);f.startup=req.params.startup;f.revision='saved';result=f.revision;break;
    case 'theme':f.mode=req.params;break;
    case 'dismiss-crashes':f.dismissed=true;break;
    case 'logs':f.openedLogs=true;break;
    case 'ports':result=f.ports;break;
    case 'audio_outputs':result=f.outputs;break;
    case 'browse_gif':result=f.importGIF;break;
    case 'preview_gif':result=f.importGIF.data;break;
    case 'browse_app':result='C:/Tools/player.exe';break;
    case 'restore':f.settings.slider_mapping={0:['master']};f.revision='restored';break;
   }const finish=()=>window.deejReceive({id:req.id,result,error});if(req.method==='save'&&f.delaySave)f.finishSave=finish;else queueMicrotask(finish);}}};
  });
  await page.setContent(html);await page.locator('#edit-mixer').click();await page.getByRole('heading',{name:'Mixer',exact:true}).waitFor();await page.getByText('Connected · COM4',{exact:true}).waitFor();
  await page.waitForFunction(()=>document.querySelector('.meter').getAttribute('aria-valuenow')==='30');
  await page.getByRole('button',{name:'Add target to slider 1',exact:true}).click();await page.getByRole('button',{name:/Active application/}).click();
  await page.getByRole('button',{name:'Save changes',exact:true}).click();await page.getByText('Settings applied',{exact:true}).waitFor();
  const saved=await page.evaluate(()=>window.fixture.saved);assert.deepEqual(saved.settings.slider_mapping['0'],['master','deej.current']);assert.equal(saved.expected_revision,'initial');
  await page.getByRole('button',{name:'Graphite · Dark mode',exact:true}).click();assert.equal(await page.locator('html').getAttribute('data-theme'),'dark');assert.equal(await page.evaluate(()=>window.fixture.mode),'dark');
  await page.getByRole('button',{name:'Device settings',exact:true}).click();await page.getByRole('button',{name:'Low',exact:true}).click();await page.getByRole('button',{name:'Save changes',exact:true}).click();await page.getByText('Settings applied',{exact:true}).waitFor();assert.equal((await page.evaluate(()=>window.fixture.saved)).settings.noise_reduction,'low');
  await page.locator('#controller-type').selectOption('esp32s3');
  assert.equal(await page.locator('#serial-fields').isHidden(),true);
  await page.getByRole('button',{name:'Save changes',exact:true}).click();
  await page.getByText('Settings applied',{exact:true}).waitFor();
  assert.equal((await page.evaluate(()=>window.fixture.saved)).settings.controller,'esp32s3');
  await page.getByRole('button',{name:'Display & buttons',exact:true}).click();
  assert.equal(await page.locator('.lcd-columns > div').count(),5);
  await page.locator('#display-labels input').first().fill('Desk');
  assert.equal(await page.locator('.lcd-columns > div > span').first().textContent(),'Desk');
  await page.locator('#preview-slider').fill('83');
  await page.locator('.lcd-detail').filter({hasText:'83%'}).waitFor();
  await page.locator('#display-view').selectOption('status');
  await page.locator('.lcd-status').waitFor();
  await page.locator('#display-flip').check();
  assert.equal(await page.locator('.lcd.flipped').count(),1);
  await page.locator('#display-focus').selectOption('3');
  await page.locator('#display-accent').fill('#3456ef');
  await page.locator('#display-muted').fill('#75204f');
  assert.equal(await page.locator('#lcd').evaluate(el=>el.style.getPropertyValue('--lcd-accent')),'#3456ef');
  assert.equal(await page.locator('#hex-accent').textContent(),'#3456EF');
  await page.locator('#display-idle').fill('75');
  await page.locator('#display-timer-status').filter({hasText:'Starts in 0:25'}).waitFor();
  await page.getByLabel('Button 1',{exact:true}).selectOption('mute_target');
  await page.getByLabel('Audio target',{exact:true}).fill('mic');
  await page.getByLabel('Button 2',{exact:true}).selectOption('open_app');
  await page.getByRole('button',{name:'Browse for button 2 executable'}).click();
  await page.waitForFunction(()=>document.querySelector('.button-assignment:nth-child(2) input').value==='C:/Tools/player.exe');
  await page.getByLabel('Button 3',{exact:true}).selectOption('open_url');
  await page.getByLabel('URL',{exact:true}).fill('https://example.com/');
  await page.getByLabel('Button 4',{exact:true}).selectOption('next_screen');
  await page.locator('#display-view').selectOption('shortcuts');
  await page.locator('.lcd-shortcuts').filter({hasText:'Next screen'}).waitFor();
  await page.locator('#display-view').selectOption('microphone');
  await page.locator('.lcd-detail').filter({hasText:'Sample peak'}).waitFor();
  await page.locator('#display-view').selectOption('status');
  await page.getByRole('button',{name:'Save changes',exact:true}).click();
  await page.getByText('Settings applied',{exact:true}).waitFor();
  const customized=(await page.evaluate(()=>window.fixture.saved)).settings;
  assert.deepEqual(customized.display,{
   view:'status',flip:true,focus_seconds:3,labels:['Desk','','','',''],screensaver_seconds:75,
   theme:{accent:'#3456ef',background:'#101018',text:'#efebef',muted:'#75204f'}
  });
  assert.deepEqual(customized.buttons.map(({kind,value})=>[kind,value]),[
   ['mute_target','mic'],['open_app','C:/Tools/player.exe'],['open_url','https://example.com/'],['next_screen','']
  ]);
  await page.getByLabel('Button 4',{exact:true}).selectOption('switch_output');
  const firstOutput=page.getByLabel('First output for button 4');
  const secondOutput=page.getByLabel('Second output for button 4');
  await firstOutput.selectOption({label:'Speakers'});
  await secondOutput.selectOption({label:'Headphones'});
  await page.locator('#display-view').selectOption('shortcuts');
  await page.locator('.lcd-shortcuts').filter({hasText:'Swap output'}).waitFor();
  await page.getByRole('button',{name:'Save changes',exact:true}).click();
  await page.getByText('Settings applied',{exact:true}).waitFor();
  const assigned=(await page.evaluate(()=>window.fixture.saved)).settings.buttons[3];
  assert.equal(assigned.output_a,'speaker-id');
  assert.equal(assigned.output_b,'headphones-id');
  await page.evaluate(()=>window.fixture.outputs.pop());
  await page.getByRole('button',{name:'Refresh outputs',exact:true}).click();
  await secondOutput.getByRole('option',{name:'Saved output (unavailable)'}).waitFor({state:'attached'});
  assert.equal(await secondOutput.inputValue(),'headphones-id');
  await page.getByRole('button',{name:'Mixer',exact:true}).click();await page.getByRole('button',{name:'Add target to slider 2',exact:true}).click();const hostile='<img src=x onerror=alert(1)>';await page.getByRole('textbox',{name:'Search targets',exact:true}).fill(hostile);await page.locator('#add-manual').click();assert.equal(await page.locator('.target-chips img').count(),0);assert.ok((await page.locator('.target-chips').allTextContents()).some(text=>text.includes(hostile)));
  await page.evaluate(()=>window.fixture.conflict=true);await page.getByRole('button',{name:'Save changes',exact:true}).click();await page.getByRole('alert').filter({hasText:'settings changed outside this window'}).waitFor();assert.equal(await page.getByRole('button',{name:'Save changes',exact:true}).isEnabled(),true);
  // Revert discards a pending edit and preserves the saved configuration.
  await page.getByRole('button',{name:'Revert',exact:true}).click();await page.getByRole('button',{name:'Discard changes',exact:true}).click();await page.waitForFunction(()=>document.querySelector('#save').disabled);assert.equal(await page.locator('.target-chips').filter({hasText:hostile}).count(),0);
  for(const viewport of [{width:1180,height:850},{width:880,height:650}]){await page.setViewportSize(viewport);assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);const footer=await page.locator('footer').boundingBox();assert.ok(footer.y+footer.height<=viewport.height+1,'save bar must remain visible');}
  const layout=await page.evaluate(()=>{
   const nav=document.querySelector('nav').getBoundingClientRect();
   const page=document.querySelector('main').getBoundingClientRect();
   const items=[...document.querySelectorAll('nav button')].map(el=>el.getBoundingClientRect());
   return nav.right<page.left && items.every((item,i)=>!i||item.top>=items[i-1].bottom);
  });
  assert.equal(layout,true,'main navigation must be a left-hand vertical sidebar');
  await page.evaluate(()=>window.fixture.conflict=false);
  await page.locator('#pickup').check();
  await page.locator('#new-profile').click();
  await page.locator('#profile-name').fill('Desk');
  await page.keyboard.press('Enter');
  await page.locator('#name-dialog').waitFor({state:'hidden'});
  await page.keyboard.press('Control+s');
  await page.getByText('Settings applied',{exact:true}).waitFor();
  assert.equal((await page.evaluate(()=>window.fixture.saved)).settings.volume_pickup,true);
  await page.locator('#cards .level').first().filter({hasText:'Windows 67%'}).waitFor();
  await page.locator('[data-page="device"]').click();
  await page.locator('#calibration summary').click();
  await page.getByRole('button',{name:'Capture low for slider 1'}).click();
  await page.getByRole('button',{name:'Capture high for slider 1'}).click();
  await page.getByRole('alert').filter({hasText:'at least 100'}).waitFor();
  await page.evaluate(()=>window.fixture.raw=[940,500,800,0,1000]);
  await page.getByText('Raw 940',{exact:true}).waitFor();
  await page.getByRole('button',{name:'Capture high for slider 1'}).click();
  await page.evaluate(()=>window.fixture.live=false);
  await page.waitForFunction(()=>document.querySelector('#calibration-rows button').disabled);
  await page.evaluate(()=>window.fixture.live=true);
  await page.waitForFunction(()=>!document.querySelector('#calibration-rows button').disabled);
  await page.locator('[data-page="s3"]').click();
  await page.locator('#active-output').filter({hasText:'Speakers'}).waitFor();
  await page.evaluate(()=>window.fixture.output='Headphones');
  await page.locator('#active-output').filter({hasText:'Headphones'}).waitFor();
  await page.locator('#display-view').selectOption('mixer');
  await page.locator('#display-flip').uncheck();
  await page.locator('#display-labels input').first().fill('Headset');
  await page.getByLabel('Button 2',{exact:true}).selectOption('play_pause');
  await page.locator('[data-page="mixer"]').click();
  await page.locator('#new-profile').click();
  await page.locator('#profile-name').fill('Gaming');
  await page.keyboard.press('Enter');
  await page.locator('#profiles').selectOption('0');
  await page.locator('[data-page="s3"]').click();
  assert.equal(await page.locator('#display-view').inputValue(),'shortcuts');
  assert.equal(await page.locator('#display-labels input').first().inputValue(),'Desk');
  assert.equal(await page.getByLabel('Button 2',{exact:true}).inputValue(),'open_app');
  assert.equal(await secondOutput.inputValue(),'headphones-id');
  await page.locator('#save').click();
  await page.getByText('Settings applied',{exact:true}).waitFor();
  const profileSave=await page.evaluate(()=>window.fixture.saved.settings);
  assert.deepEqual(profileSave.calibration[0],{low:87,high:940});
  assert.equal(profileSave.profiles[1].display.labels[0],'Headset');
  await page.locator('[data-page="mixer"]').click();
  await page.locator('#profiles').selectOption('1');
  await page.evaluate(()=>window.fixture.delaySave=true);
  await page.locator('#save').click();
  await page.waitForFunction(()=>window.fixture.finishSave);
  await page.locator('#pickup').uncheck();
  await page.evaluate(()=>window.fixture.finishSave());
  await page.waitForFunction(()=>!document.querySelector('#save').disabled);
  assert.equal(await page.locator('#save-title').textContent(),'Unsaved changes');
  await page.evaluate(()=>window.fixture.delaySave=false);
  await page.locator('#revert').click();
  await page.locator('#confirm-yes').click();
  await page.waitForFunction(()=>document.querySelector('#save').disabled);
  assert.equal(await page.locator('#pickup').isChecked(),true);
  assert.equal(await page.locator('#profiles').inputValue(),'1');
  if(process.env.UI_SCREENSHOT_DIR) {
   await fs.mkdir(process.env.UI_SCREENSHOT_DIR,{recursive:true});
   await page.setViewportSize({width:1180,height:850});
   for(const id of ['mixer','s3','device']){
    await page.locator('[data-page="'+id+'"]').click();
    await page.screenshot({path:path.join(process.env.UI_SCREENSHOT_DIR,id+'.png')});
   }
   await page.locator('[data-page="mixer"]').click();
  }
  await page.locator('[data-page="diagnostics"]').click();
  await page.locator('#crash-available').waitFor({timeout:3000});
  await page.locator('#open-logs').click();
  assert.ok(await page.evaluate(()=>window.fixture.openedLogs));
  await page.locator('#dismiss-crashes').click();
  assert.ok(await page.evaluate(()=>window.fixture.dismissed));
  assert.ok(await page.locator('#crash-available').isHidden());
  assert.ok(await page.locator('#crash-unavailable').isVisible());
  await page.locator('#panel-timing').filter({hasText:'12.5 ms'}).filter({hasText:'100 KiB'}).waitFor();
  await page.locator('[data-page="s3"]').click();
  await page.locator('#choose-gif').click();
  assert.ok(await page.locator('#reset-gif').isHidden(),'cancel changed the GIF');
  await page.evaluate(()=>{
   const data=new Uint8Array(1714*2);
   for(const start of [0,1714]){
    data[start]=200;
    data[start+5]=248;
    data.fill(17,start+34,start+1714);
   }
   window.fixture.importGIF={key:'a'.repeat(64),name:'Dusk.gif',data:btoa(String.fromCharCode(...data))};
  });
  await page.locator('#display-idle').fill('0');
  await page.locator('#choose-gif').click();
  await page.locator('#gif-preview').waitFor();
  assert.equal(await page.locator('#display-idle').inputValue(),'30');
  assert.equal(await page.locator('#gif-name').textContent(),'Dusk.gif');
  await page.locator('#gif-status').filter({hasText:'Update the S3 firmware'}).waitFor();
  const pixel=await page.locator('#gif-canvas').evaluate(el=>Array.from(el.getContext('2d').getImageData(0,0,1,1).data));
  assert.deepEqual(pixel,[255,0,0,255]);
  await page.locator('#pause-gif').click();
  assert.equal(await page.locator('#pause-gif').textContent(),'Play');
  await page.locator('#display-flip').check();
  assert.equal(await page.locator('#gif-preview.flipped').count(),1);
  await page.locator('#display-flip').uncheck();
  await page.evaluate(()=>window.fixture.supportsGIF=true);
  await page.locator('#gif-status').filter({hasText:'Save changes'}).waitFor();
  await page.locator('#save').click();
  await page.evaluate(()=>window.fixture.progress=42);
  await page.locator('#gif-status').filter({hasText:'42%'}).waitFor();
  await page.evaluate(()=>window.fixture.progress=100);
  await page.locator('#gif-status').filter({hasText:'ready on panel'}).waitFor();
  assert.equal(await page.evaluate(()=>window.fixture.saved.settings.display.saver_key),'a'.repeat(64));
  await page.locator('#reset-gif').click();
  assert.equal(await page.locator('#gif-name').textContent(),'Built-in meters');
  await page.locator('#revert').click();
  await page.locator('#confirm-yes').click();
  await page.locator('#toggle-gif').click();
  await page.locator('#gif-preview').waitFor();
  if(process.env.UI_GIF_DATA && process.env.UI_SCREENSHOT_DIR) {
   const data=(await fs.readFile(process.env.UI_GIF_DATA)).toString('base64');
   await page.evaluate(data=>window.fixture.importGIF.data=data,data);
   await page.locator('#choose-gif').click();
   await page.locator('#gif-details').filter({hasText:'36 frames'}).waitFor();
   await page.screenshot({path:path.join(process.env.UI_SCREENSHOT_DIR,'custom-gif.png')});
  }
  await page.locator('#toggle-gif').click();
  await page.locator('#lcd').waitFor();
  const cdp=await page.context().newCDPSession(page);
  for(const scale of [1.25,1.5]){
   await cdp.send('Emulation.setDeviceMetricsOverride',{width:Math.floor(1180/scale),height:Math.floor(850/scale),deviceScaleFactor:scale,mobile:false});
   for(const mode of ['dark','light']){
    if(await page.locator('html').getAttribute('data-theme')!==mode)await page.locator('#theme').click();
    for(const id of ['mixer','device','s3','diagnostics']){
     await page.locator('[data-page="'+id+'"]').click();
     assert.deepEqual(await page.locator('.nav-item.active').evaluate(el=>{
      const style=getComputedStyle(el,'::before');
      return [style.backgroundColor,style.position,style.width];
     }),['rgb(235, 108, 55)','absolute','4px']);
     if(id==='mixer')assert.equal(await page.locator('#pickup').evaluate(el=>getComputedStyle(el).appearance),'none');
     assert.equal(await page.locator('.brand').evaluate(el=>getComputedStyle(el,'::after').width),'11px');
     const metrics=await page.evaluate(()=>({
      width:document.querySelector('main').clientWidth,content:document.querySelector('main').scrollWidth,
      footer:document.querySelector('footer').getBoundingClientRect().bottom,height:innerHeight
     }));
     assert.ok(metrics.content<=metrics.width+1 && metrics.footer<=metrics.height+1,id+' '+scale+' '+JSON.stringify(metrics));
    }
   }
  }
  await cdp.send('Emulation.clearDeviceMetricsOverride');
  await page.locator('[data-page="mixer"]').click();
  await page.locator('#theme').click();
  assert.deepEqual(errors,[]);
  if(process.env.UI_SCREENSHOT_DIR){await fs.mkdir(process.env.UI_SCREENSHOT_DIR,{recursive:true});await page.setViewportSize({width:1180,height:850});await page.evaluate(()=>{window.fixture.live=false;window.fixture.conflict=false;});await page.waitForFunction(()=>document.querySelector('#engine-state').textContent==='Mixer offline');await page.waitForFunction(()=>Array.from(document.querySelectorAll('.meter-fill')).every(el=>parseFloat(getComputedStyle(el).width)<0.1));await page.screenshot({path:path.join(process.env.UI_SCREENSHOT_DIR,'deej-modern-dark.png')});await page.getByRole('button',{name:'Silver · Light mode',exact:true}).click();await page.screenshot({path:path.join(process.env.UI_SCREENSHOT_DIR,'deej-modern-light.png')});}
  console.log('UI checks passed: live positions, grouped targets, save acknowledgement, themes, panel colours, screensaver settings, display preview, button assignments, device settings, safe text rendering, conflicts, revert, responsive layout, profiles, pickup, endpoint capture, reconnect, pending saves, custom GIF preview, fallback, transfer status and 125/150% scaling.');
 }finally{await browser.close();}
})().catch(error=>{console.error(error);process.exitCode=1;});
