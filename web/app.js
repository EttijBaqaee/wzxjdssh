'use strict';
const $=id=>document.getElementById(id);
const state={page:1,limit:25,filter:{},view:'overview',loggedIn:false,lastActivity:Date.now(),lastSignal:0,activityPending:false,idleTimeout:3600000};
let activeRefresh=null,refreshSeconds=5,refreshDue=0;
let activityTimer=0;
const statusNames={probe_detected:t('无凭据探针'),probe_blocked:t('探针静默丢弃'),connected:t('已连接'),authenticating:t('认证中'),auth_rejected:t('认证拒绝'),closed:t('已关闭'),handshake_failed:t('握手未完成'),rejected:t('接入拒绝'),timeout:t('连接超时'),capacity_evicted:t('容量回收'),interrupted:t('中断'),auth_interrupted:t('认证中断'),cooldown_auth_interrupted:t('冷却重连认证中断'),simulated_disconnect:t('旧版仿真后断开'),simulated_network:t('仿真网络迟滞'),simulated_closed:t('仿真会话结束')};
function statusBadge(c){const tone={probe_detected:'warning',probe_blocked:'warning',handshake_failed:'warning',timeout:'warning',capacity_evicted:'warning',interrupted:'warning',auth_interrupted:'warning',cooldown_auth_interrupted:'warning',auth_rejected:'danger',rejected:'danger',connected:'accent',authenticating:'accent',simulated_network:'accent',simulated_closed:'accent',simulated_disconnect:'accent'}[c.status]||'neutral';return el('span',statusNames[c.status]||c.status,'badge status-'+tone+(!c.ended_at?' active':''));}
const number=v=>new Intl.NumberFormat(I18n.locale).format(v??0);
const date=v=>v?new Date(v).toLocaleString(I18n.locale,{hour12:false}):'—';
function el(tag,text,cls){const n=document.createElement(tag);if(text!==undefined)n.textContent=text;if(cls)n.className=cls;return n;}
function trafficBytes(value){const bytes=Math.max(0,Number(value)||0);const units=['B','KiB','MiB','GiB','TiB','PiB','EiB'];const index=bytes?Math.min(units.length-1,Math.floor(Math.log(bytes)/Math.log(1024))):0;return new Intl.NumberFormat(I18n.locale,{maximumFractionDigits:index?2:0}).format(bytes/1024**index)+' '+units[index];}
function trafficCard(traffic={}){
  const sent=Math.max(0,Number(traffic.bytes_sent)||0),received=Math.max(0,Number(traffic.bytes_received)||0);
  const card=el('div',undefined,'card traffic-card'),values=el('div',undefined,'traffic-values');
  for(const[label,value,larger,cls]of[[t('发送'),sent,sent>received,'traffic-sent'],[t('接收'),received,received>sent,'traffic-received']]){
    const metric=el('div',undefined,'traffic-metric '+cls+(larger?' traffic-larger':'')),amount=el('span',trafficBytes(value),'traffic-number');
    amount.title=number(value)+' '+t('字节');metric.append(el('span',label,'traffic-label'),amount);values.append(metric);
  }
  card.append(el('div',t('总发送 / 总接收'),'label'),values,el('div',t('服务端收发流量；当前保留记录与在线连接合计'),'card-hint'));return card;
}
async function api(path,options={}){const r=await fetch('api/'+path,{credentials:'same-origin',...options});const idle=Number(r.headers.get('X-Session-Idle-Seconds'));if(idle>0)state.idleTimeout=idle*1000;let data;try{data=await r.json();}catch{throw new Error(t('服务器响应异常'));}if(r.status===401){showLogin();throw new Error(I18n.serverText(data.error)||t('登录已过期'));}if(!r.ok)throw new Error(I18n.serverText(data.error)||t('请求失败'));return data;}
function showLogin(){state.loggedIn=false;clearTimeout(activityTimer);document.dispatchEvent(new Event('console-logout'));$('login-view').hidden=false;$('app-view').hidden=true;for(const id of ['detail-dialog','ip-dialog','clear-db-dialog'])if($(id).open)$(id).close();}
async function enter(){const session=await api('session');$('admin-name').textContent=session.username;$('version').textContent='v'+session.version;$('login-view').hidden=true;$('app-view').hidden=false;state.loggedIn=true;state.lastActivity=Date.now();state.idleTimeout=(session.idle_timeout_seconds||3600)*1000;document.dispatchEvent(new Event('console-login'));await sendActivity();await refresh();}
$('login-form').addEventListener('submit',async e=>{e.preventDefault();$('login-error').textContent='';const username=$('login-name').value.replace(/[\s\u0085]+/gu,'');const password=$('login-password').value.replace(/[\s\u0085]+/gu,'');$('login-name').value=username;$('login-password').value=password;const button=e.currentTarget.querySelector('button');button.disabled=true;try{await api('login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({username,password})});$('login-password').value='';await enter();}catch(err){$('login-error').textContent=err.message;}finally{button.disabled=false;}});
$('logout').addEventListener('click',async()=>{try{await api('logout',{method:'POST'});showLogin();}catch(err){$('app-error').textContent=err.message;}});
function setText(node,value){if(node.textContent!==value)node.textContent=value;}
function updateRows(id,rows){
  const list=$(id);
  const focused=list.contains(document.activeElement)&&document.activeElement.matches('button')?document.activeElement:null;
  const key=focused?.closest('li')?.rowKey;
  const action=focused?Array.from(focused.closest('li').querySelectorAll('button')).indexOf(focused):-1;
  rows.forEach((row,i)=>{
    const old=list.children[i];
    if(!old)list.append(row);
    else if(!old.isEqualNode(row))old.replaceWith(row);
  });
  while(list.children.length>rows.length)list.lastElementChild.remove();
  if(focused&&!focused.isConnected){
    const row=Array.from(list.children).find(r=>r.rowKey===key);
    const target=row?.querySelectorAll('button')[action]||list;
    target.focus({preventScroll:true});
  }
}
function rank(id,items,empty=t('（空用户名）')){
  const rows=items.map((item,i)=>{
    const row=el('li'),name=el('span',item.name||empty,'rank-name');
    name.title=item.name;
    row.rowKey=item.name;
    if(id==='rank-sources'){name.classList.add('rank-source-name');name.append(geoNode(item.name));}
    row.append(el('span',String(i+1).padStart(2,'0'),'rank-number'),name,el('span',number(item.count),'rank-count'));
    return row;
  });
  updateRows(id,rows.length?rows:[el('li',t('暂无数据'),'empty')]);
}
function chart(points){
  const previous=state.daily,selectedDay=state.trendDay;
  state.daily=points;
  const container=$('trend'),width=container.clientWidth;
  if(!points.some(p=>p.connections||p.attempts)){
    if(!container.querySelector('.empty'))container.replaceChildren(el('p',t('所选时段暂无数据。'),'empty'));
    state.hideTrend=null;state.trendDay=null;state.updateTrend=null;return;
  }
  if(!width){state.updateTrend=null;return;}
  // Keep focus, pointer tracking and the selected date while values change.
  if(state.updateTrend&&state.chartWidth===width&&previous?.length===points.length&&previous.every((p,i)=>p.day===points[i].day)){
    if(previous.some((p,i)=>p.connections!==points[i].connections||p.attempts!==points[i].attempts))state.updateTrend(points);
    return;
  }
  const focused=container.contains(document.activeElement)?document.activeElement.dataset.day:null;
  state.chartWidth=width;
  const ns='http://www.w3.org/2000/svg',svg=document.createElementNS(ns,'svg');
  const {labels,format,axis:unit}=trendPresentation();
  const left=60,step=(width-left-5)/points.length,barWidth=Math.min(16,step*(labels.length===2?.37:.68));
  svg.setAttribute('viewBox','0 0 '+width+' 200');svg.setAttribute('preserveAspectRatio','none');
  svg.setAttribute('role','group');svg.setAttribute('aria-label',$('trend-title').textContent);
  const add=(tag,attrs,text)=>{
    const node=document.createElementNS(ns,tag);
    for(const[k,v]of Object.entries(attrs))node.setAttribute(k,String(v));
    if(text!==undefined)node.textContent=text;
    svg.append(node);return node;
  };
  const axis=[],bars=[];
  for(let i=0;i<4;i++){
    const y=20+i*46;
    add('line',{x1:left,x2:width-2,y1:y,y2:y,class:'chart-grid'});
    axis.push(add('text',{x:left-7,y:y+4,class:'chart-axis','text-anchor':'end'}));
  }
  points.forEach((p,i)=>{
    const x=left+i*step,gap=Math.min(1,step*.05),offset=(step-labels.length*barWidth-(labels.length-1)*gap)/2;
    bars.push(['bar-connection','bar-attempt'].map((cls,j)=>{
      const bar=add('rect',{x:x+offset+j*(barWidth+gap),width:barWidth,rx:Math.min(1,barWidth/3),class:cls});
      bar.append(document.createElementNS(ns,'title'));
      return bar;
    }));
    const every=Math.max(1,Math.ceil(65/step));
    if((i%every===0&&points.length-1-i>=every)||i===points.length-1)add('text',{x:x+step/2,y:185,class:'chart-axis','text-anchor':points.length===1?'middle':i===0?'start':i===points.length-1?'end':'middle'},p.day.length>10?p.day.slice(11):p.day.slice(5));
  });
  const marker=add('line',{x1:0,x2:0,y1:15,y2:160,class:'trend-marker',visibility:'hidden','pointer-events':'none'});
  const tooltip=el('div',undefined,'trend-tooltip');tooltip.hidden=true;tooltip.setAttribute('role','status');
  const heading=el('strong'),connections=el('div'),attempts=el('div');tooltip.append(heading,connections,attempts);
  const hide=()=>{tooltip.hidden=true;marker.setAttribute('visibility','hidden');state.trendDay=null;};state.hideTrend=hide;
  function show(index){
    const p=points[index];if(!p)return;state.trendDay=p.day;
    heading.textContent=p.day+' · UTC';connections.textContent=labels[0]+': '+format(p.connections);attempts.textContent=labels[1]?labels[1]+': '+format(p.attempts):'';
    tooltip.hidden=false;const x=left+(index+.5)*step;marker.setAttribute('x1',x);marker.setAttribute('x2',x);marker.setAttribute('visibility','visible');
    const point=svg.createSVGPoint();point.x=x;const matrix=svg.getScreenCTM();const pixelX=matrix?point.matrixTransform(matrix).x-container.getBoundingClientRect().left:x/width*container.clientWidth;tooltip.style.left=Math.max(0,Math.min(container.clientWidth-tooltip.offsetWidth,pixelX-tooltip.offsetWidth/2))+'px';
  }
  const targets=points.map((p,i)=>{
    const target=add('rect',{x:left+i*step,y:10,width:step,height:180,class:'trend-target',tabindex:0,role:'button','data-day':p.day});
    target.addEventListener('focus',()=>show(i));
    target.addEventListener('keydown',e=>{
      if(e.key==='Escape'){hide();return;}
      if(['ArrowLeft','ArrowRight','Home','End'].includes(e.key)){
        e.preventDefault();
        const next=e.key==='Home'?0:e.key==='End'?points.length-1:Math.max(0,Math.min(points.length-1,i+(e.key==='ArrowLeft'?-1:1)));
        targets[next].focus();
      }else if(e.key==='Enter'||e.key===' '){e.preventDefault();show(i);}
    });
    return target;
  });
  const axisFormat=new Intl.NumberFormat(I18n.locale,{notation:'compact',maximumFractionDigits:1});
  state.updateTrend=next=>{
    points=next;
    const ceiling=Math.ceil(Math.max(...points.flatMap(p=>[p.connections,p.attempts]))/3)*3;
    axis.forEach((label,i)=>{
      const value=ceiling/3*(3-i);
      setText(label,unit?unit(value):value>=100000?axisFormat.format(value):number(value));
    });
    points.forEach((p,i)=>{
      [p.connections,p.attempts].forEach((value,j)=>{
        const bar=bars[i][j],height=value?Math.max(2,value/ceiling*138):0;
        bar.setAttribute('height',height);bar.setAttribute('y',158-height);
        setText(bar.firstChild,labels[j]?p.day+' '+labels[j]+' '+format(value):'');
      });
      targets[i].setAttribute('aria-label',p.day+' · UTC · '+labels.map((label,j)=>label+' '+format(j?p.attempts:p.connections)).join(' · '));
    });
    if(state.trendDay)show(points.findIndex(p=>p.day===state.trendDay));
  };
  function pointAt(event){const matrix=svg.getScreenCTM();if(!matrix)return;const point=svg.createSVGPoint();point.x=event.clientX;point.y=event.clientY;const local=point.matrixTransform(matrix.inverse());const index=Math.floor((local.x-left)/step);if(local.y>=10&&local.y<=190&&index>=0&&index<points.length)show(index);else hide();}
  svg.addEventListener('pointermove',pointAt);svg.addEventListener('pointerdown',pointAt);
  svg.addEventListener('pointerleave',e=>{if(e.pointerType==='mouse'&&!svg.contains(document.activeElement))hide();});
  svg.addEventListener('focusout',e=>{if(!svg.contains(e.relatedTarget))hide();});
  container.replaceChildren(svg,tooltip);
  state.trendDay=points.some(p=>p.day===selectedDay)?selectedDay:null;
  state.updateTrend(points);
  if(focused)(targets.find(n=>n.dataset.day===focused)||targets[0]).focus({preventScroll:true});
}
document.addEventListener('pointerdown',e=>{if(!e.target.closest('#trend')&&state.hideTrend)state.hideTrend();});
let chartFrame=0;
addEventListener('resize',()=>{cancelAnimationFrame(chartFrame);chartFrame=requestAnimationFrame(()=>{if(state.daily&&state.view==='overview')chart(state.daily);});});
const compactScreen=matchMedia('(max-width: 700px)');
// Only explicit user choices are stored. Screen defaults and logout never overwrite them.
const expansionPrefix='wzxjdssh-overview:'+location.pathname+':';
const expansionChoices=new Map();
function expandedByChoice(id,fallback=false){
  if(expansionChoices.has(id))return expansionChoices.get(id);
  try{
    const saved=localStorage.getItem(expansionPrefix+id);
    if(saved==='true'||saved==='false')return saved==='true';
  }catch{}
  return fallback;
}
function rememberExpansion(id,open){
  expansionChoices.set(id,open);
  try{localStorage.setItem(expansionPrefix+id,String(open));}catch{}
}
function displayMetrics(expanded){
  $('cards').classList.toggle('compact',!expanded);
  $('more-metrics').setAttribute('aria-expanded',String(expanded));
  setText($('more-metrics'),expanded?t('精简指标'):t('全部指标'));
}
$('more-metrics').addEventListener('click',()=>{
  const expanded=$('cards').classList.contains('compact');
  rememberExpansion('more-metrics',expanded);
  displayMetrics(expanded);
});
function restoreMetrics(){
  displayMetrics(expandedByChoice('more-metrics',!compactScreen.matches));
}
compactScreen.addEventListener('change',restoreMetrics);
document.addEventListener('console-login',restoreMetrics);
document.addEventListener('console-logout',()=>{
  for(const list of $('auth-rankings').querySelectorAll('ol'))list.replaceChildren();
});

function shortTime(ms){
  const hours=Math.floor(ms/3600000);
  return hours>=24?t('{days} 天 {hours} 小时',{days:Math.floor(hours/24),hours:hours%24}):liveDuration(ms);
}
function metricCards(items){
  const group=$('cards');
  items.forEach(([label,value,hint,{current,exact,preference}={}],i)=>{
    let card=group.children[i];
    if(!card){
      card=el('div',undefined,current?'card current':'card');
      const amount=el(exact?'button':'div','','value');
      if(exact){
        amount.type='button';amount.setAttribute('aria-controls',preference);
        amount.setAttribute('aria-expanded',String(expandedByChoice(preference)));
        amount.addEventListener('click',()=>{
          const open=amount.getAttribute('aria-expanded')!=='true';
          amount.setAttribute('aria-expanded',String(open));
          card.querySelector('.duration-exact').hidden=!open;
          rememberExpansion(preference,open);
        });
      }
      card.append(el('div',label,'label'),amount,el('div','','card-hint'));
      if(exact){
        const text=el('div','','duration-exact');text.id=preference;
        text.hidden=amount.getAttribute('aria-expanded')!=='true';card.append(text);
      }
      group.append(card);
    }
    setText(card.children[0],label);
    setText(card.children[1],value);
    setText(card.children[2],hint);
    if(preference){
      card.children[1].title=exact;card.children[1].setAttribute('aria-label',label+' · '+exact);
      setText(card.querySelector('.duration-exact'),exact);
    }
  });
}
function renderMetrics(data){
  const s=data.stored,live=data.runtime.live;
  metricCards([
    [t('累计连接'),number(s.connections),t('按连接开始时间统计')],
    [t('当前在线'),number(data.runtime.active),t('服务端持有的连接；仿真尚未确认 {unverified} 条，核验中 {pending} 条',{unverified:number(live.simulated_unverified_connections),pending:number(live.simulated_pending_checks)}),{current:true}],
    [t('拖延中 IP'),number(live.held_ips),t('已进入拖延流程且仍在线；此刻延迟响应 {count} 个',{count:number(live.delaying_ips)}),{current:true}],
    [t('拖延中连接'),number(live.held_connections),t('含等待下一步及待核验连接；此刻延迟响应 {count} 条',{count:number(live.delaying_connections)}),{current:true}],
    [t('累计实际拖延'),shortTime(data.total_delayed_ms),t('各连接实际等待之和，含在线未结束等待；并发分别累加'),{exact:liveDuration(data.total_delayed_ms),preference:'delay-exact'}],
    [t('仿真已确认在线'),shortTime(data.total_verified_post_auth_ms),t('累计至有效 SSH 心跳回复；后续待核验时间不计入，旧记录不补算'),{exact:liveDuration(data.total_verified_post_auth_ms),preference:'verified-exact'}],
    [t('认证尝试'),number(s.attempts),t('包含密码、交互回答及公钥探测')],
    [t('独立来源 IP'),number(s.unique_ips),t('统计范围内的来源 IP')],
    [t('今日连接 · UTC'),number(s.today),t('按 UTC 日期统计'),{current:true}],
    [t('认证拒绝'),number(s.auth_rejected),t('已返回拒绝的认证尝试次数；中断、待处理与仿真成功不计')],
    [t('接入拦截'),number(s.rejected+s.probe_blocked),t('限流等接入拒绝 {rejected} 次 · 探针静默 {probes} 次',{rejected:number(s.rejected),probes:number(s.probe_blocked)})]
  ]);
  const traffic=trafficCard(data.traffic),prev=$('cards').querySelector('.traffic-card');
  if(!prev)$('cards').append(traffic);
  else if(!prev.isEqualNode(traffic))prev.replaceWith(traffic);
}

const rankLists=Array.from(document.querySelectorAll('.overview-rankings .rank-list'));
// The list is the native keyboard/touch scroll area. Mirror it with a persistent
// pointer control, including on systems where overlay scrollbars disappear.
function rankScrollbar(list){
  const title=list.closest('.panel').querySelector('h2');
  title.id=list.id+'-heading';
  list.setAttribute('aria-labelledby',title.id);
  const viewport=el('div',undefined,'rank-viewport');
  const rail=el('div',undefined,'rank-rail'),thumb=el('span');
  rail.setAttribute('aria-hidden','true');
  rail.append(thumb);
  list.before(viewport);
  viewport.append(list,rail);
  let grab=0,travel=0;
  function draw(){
    if(rail.hidden)return;
    const range=list.scrollHeight-list.clientHeight;
    const progress=range>0?Math.max(0,Math.min(1,list.scrollTop/range)):0;
    thumb.style.transform=`translateY(${travel*progress}px)`;
  }
  function resize(){
    const height=list.clientHeight,range=list.scrollHeight-height;
    const active=height>0&&range>1;
    rail.hidden=!active;
    list.tabIndex=active?0:-1;
    if(!active)return;
    const size=Math.min(height*.8,Math.max(28,height*height/list.scrollHeight));
    travel=height-size;
    thumb.style.height=size+'px';
    draw();
  }
  function move(event){
    if(!rail.hasPointerCapture(event.pointerId))return;
    const bounds=rail.getBoundingClientRect(),size=thumb.getBoundingClientRect().height;
    const progress=(event.clientY-bounds.top-size*grab)/(bounds.height-size);
    list.scrollTop=progress*(list.scrollHeight-list.clientHeight);
  }
  rail.addEventListener('pointerdown',event=>{
    if(event.button!==0||!event.isPrimary)return;
    event.preventDefault();
    const box=thumb.getBoundingClientRect(),offset=(event.clientY-box.top)/box.height;
    grab=offset>=0&&offset<=1?offset:.5;
    rail.setPointerCapture(event.pointerId);
    list.focus({preventScroll:true});
    move(event);
  });
  rail.addEventListener('pointermove',move);
  rail.addEventListener('wheel',event=>{
    if(event.ctrlKey||!event.deltaY)return;
    const scale=event.deltaMode===1?16:event.deltaMode===2?list.clientHeight:1;
    const previous=list.scrollTop;
    list.scrollTop+=event.deltaY*scale;
    if(list.scrollTop!==previous)event.preventDefault();
  },{passive:false});
  list.addEventListener('scroll',draw);
  return resize;
}
const syncScrollbars=rankLists.map(rankScrollbar);
function rankPositions(){
  return rankLists.filter(list=>list.scrollTop>0&&list.clientHeight).map(list=>{
    const top=list.getBoundingClientRect().top;
    const row=Array.from(list.children).find(item=>item.getBoundingClientRect().bottom>top);
    return {list,scroll:list.scrollTop,bottom:list.scrollHeight-list.clientHeight-list.scrollTop<1,
      key:row?.rowKey,offset:row?row.getBoundingClientRect().top-top:0};
  });
}
function fitRankWindows(positions=[]){
  if($('overview').hidden||$('app-view').hidden)return;
  const rows=new Map();
  const limit=Math.max(compactScreen.matches?300:380,Math.min(480,Math.round(innerHeight*.44)));
  // Measure the content, not scrollHeight: a previously stretched list can be taller than its rows.
  for(const list of rankLists){
    if(!list.firstElementChild||!list.offsetWidth)continue;
    const panel=list.closest('.panel'),rect=panel.getBoundingClientRect();
    const first=list.firstElementChild.getBoundingClientRect();
    const last=list.lastElementChild.getBoundingClientRect();
    const style=getComputedStyle(panel);
    const frame=list.getBoundingClientRect().top-rect.top+parseFloat(style.paddingBottom)+parseFloat(style.borderBottomWidth);
    const top=Math.round(rect.top);
    if(!rows.has(top))rows.set(top,[]);
    rows.get(top).push({panel,natural:frame+last.bottom-first.top,minimum:frame+Math.min(first.height,128)});
  }
  for(const row of rows.values()){
    // Don't let an empty neighbour squeeze a populated list below one readable entry.
    const shortest=Math.min(...row.map(item=>item.natural));
    const readable=Math.max(...row.map(item=>item.minimum));
    const height=Math.ceil(Math.max(readable,Math.min(shortest,limit)))+'px';
    for(const {panel} of row)if(panel.style.height!==height)panel.style.height=height;
  }
  for(const {list,scroll,bottom,key,offset} of positions){
    const item=key!=null&&Array.from(list.children).find(node=>node.rowKey===key);
    if(bottom)list.scrollTop=list.scrollHeight;
    else if(item)list.scrollTop+=item.getBoundingClientRect().top-list.getBoundingClientRect().top-offset;
    else list.scrollTop=scroll;
  }
  for(const sync of syncScrollbars)sync();
}
let rankFrame=0;
function scheduleRankFit(){
  cancelAnimationFrame(rankFrame);
  rankFrame=requestAnimationFrame(()=>fitRankWindows(rankPositions()));
}
window.addEventListener('resize',scheduleRankFit);
document.fonts?.addEventListener('loadingdone',scheduleRankFit);
function readingAnchor(){
  if(!scrollY)return null;
  for(const node of document.querySelectorAll('.rank-group-title,.rank-group .panel,#storage-health')){
    const rect=node.getBoundingClientRect();
    if(rect.height&&rect.bottom>0&&rect.top<innerHeight)return {node,top:rect.top};
  }
  return null;
}
async function connections(signal,page,filter){
  const query=new URLSearchParams({...filter,page:String(page),limit:String(state.limit)});
  const data=await api('ips?'+query,{signal});
  if(signal.aborted)return;
  state.page=data.page;state.filter=filter;
  const pages=Math.max(1,Math.ceil(data.total/data.limit));
  const body=$('connection-rows');body.replaceChildren();
  if(!data.items.length){const row=el('tr');const cell=el('td',t('暂无连接记录'),'empty');cell.colSpan=7;row.append(cell);body.append(row);}
  const cell=(label,text)=>{const n=el('td',text);n.dataset.label=label;if([t('来源'),t('连接时间')].includes(label))n.dataset.wide='true';return n;};
  for(const c of data.items){const row=el('tr');const source=cell(t('来源 IP'),c.ip);source.className='ip-source';source.append(geoNode(c.ip,c.geo));if(c.client_mark==='parallel_slow')source.append(el('span',t('同 IP 并发慢速策略'),'badge client-mark'));row.append(source,cell(t('连接次数'),number(c.connections)),cell(t('当前在线'),number(c.active)),cell(t('最近连接'),date(c.last_seen)),cell(t('认证次数'),number(c.auth_attempts)),cell(t('最长在线时长'),liveDuration(c.longest_ms)));const action=cell(t('操作'));const button=el('button',t('查看连接'),'quiet');button.addEventListener('click',()=>ipDetail(c.ip));action.append(button);row.append(action);body.append(row);}
  data.items.forEach((item,i)=>{
    const source=body.children[i].firstElementChild;
    if(filter.sort==='first')source.append(el('span',t('首次连接')+' · '+date(item.first_seen),'ip-geo'));
    if(filter.sort==='delay'||filter.delay_min||filter.delay_max)source.append(el('span',t('累计实际拖延')+' · '+liveDuration(item.delayed_ms||0),'ip-geo'));
    if(filter.sort==='traffic'||filter.traffic_min||filter.traffic_max)source.append(el('span',t('收发合计')+' · '+trafficBytes(item.traffic_bytes),'ip-geo'));
  });
  $('record-count').textContent=t('共 {count} 个 IP',{count:number(data.total)});$('page-number').textContent=state.page+' / '+pages;for(const id of ['previous','latest'])$(id).disabled=state.page<=1;for(const id of ['next','oldest'])$(id).disabled=state.page>=pages;
}
const ipState={ip:'',page:1,total:0,limit:25,filter:{},request:0};
async function ipDetail(ip,filter=state.filter){ipState.ip=ip;ipState.page=1;ipState.filter=filter;$('ip-title').textContent=ip;$('ip-rows').replaceChildren();if(!$('ip-dialog').open)$('ip-dialog').showModal();await ipConnections();}
async function ipConnections(){
  const request=++ipState.request;const query=new URLSearchParams({...ipState.filter,ip:ipState.ip,page:String(ipState.page),limit:String(ipState.limit)});
  try{const data=await api('connections?'+query);if(request!==ipState.request)return;$('ip-geo').textContent=geoSummary(data.items[0]?.geo);$('ip-error').textContent='';ipState.page=data.page;ipState.total=data.total;const body=$('ip-rows');body.replaceChildren();
  const cell=(label,text)=>{const n=el('td',text);n.dataset.label=label;if([t('来源'),t('连接时间')].includes(label))n.dataset.wide='true';return n;};
  if(!data.items.length){const row=el('tr');const value=cell('',t('暂无连接记录'));value.colSpan=7;row.append(value);body.append(row);}
  for(const c of data.items){const row=el('tr');row.append(cell(t('连接编号'),'#'+c.id),cell(t('来源'),c.peer),cell(t('连接时间'),date(c.started_at)));const status=cell(t('状态'));status.append(statusBadge(c));if(c.client_mark)status.append(el('span',clientMark(c),'badge client-mark'));row.append(status,cell(t('认证次数'),number(c.auth_attempts)),cell(t('持续时间'),liveDuration(c.duration_ms)));const action=cell(t('操作'));const button=el('button',t('认证详情'),'quiet');button.addEventListener('click',()=>detail(c.id));action.append(button);row.append(action);body.append(row);}
  if(['traffic','delay'].includes(ipState.filter.sort))data.items.forEach((c,i)=>body.children[i].firstElementChild.append(el('span',ipState.filter.sort==='delay'?liveDuration(c.delayed_ms):trafficBytes(c.bytes_sent+c.bytes_received),'ip-geo')));
  const pages=Math.max(1,Math.ceil(data.total/data.limit));$('ip-count').textContent=t('共 {count} 条连接',{count:number(data.total)});$('ip-page-number').textContent=data.page+' / '+pages;for(const id of ['ip-latest','ip-previous'])$(id).disabled=data.page<=1;for(const id of ['ip-oldest','ip-next'])$(id).disabled=data.page>=pages;
  }catch(err){if(request===ipState.request)$('ip-error').textContent=err.message;}
}
$('close-ip').addEventListener('click',()=>$('ip-dialog').close());
for(const [id,destination]of [['ip-latest',()=>1],['ip-previous',()=>Math.max(1,ipState.page-1)],['ip-next',()=>ipState.page+1],['ip-oldest',()=> 'last']])$(id).addEventListener('click',()=>{ipState.page=destination();ipConnections();});
async function detail(id){try{const {connection:c,attempts}=await api('connections/'+id);$('detail-title').textContent='#'+c.id+' · '+c.ip;const meta=$('detail-meta');meta.replaceChildren();for(const [label,value] of [[t('来源地址'),c.peer],[t('IP 归属'),geoSummary(c.geo)],[t('ASN / 组织'),c.geo?.asn?'AS'+c.geo.asn+' · '+(c.geo.organization||'—'):'—'],[t('运营商 / 网络类型'),[c.geo?.isp,c.geo?.network_type].filter(Boolean).join(' · ')||'—'],[t('归属数据来源'),c.geo?.source||'—'],[t('连接时间'),date(c.started_at)],[t('结束时间'),date(c.ended_at)],[t('状态'),statusNames[c.status]||c.status],[t('关闭原因'),c.reason==='no_credentials'?t('本连接未提交登录凭据，已作为探针回收（不标记 IP）'):c.reason==='emergency_drop'?t('管理员紧急释放连接，暂停 SSH 处理 60 秒'):c.reason==='ssh_keepalive_timeout'?t('SSH 存活检查无响应，已回收连接'):c.reason==='connection_capacity'?t('连接数达上限，按需回收'):c.reason==='peer_closed_during_cooldown_auth_delay'?t('冷却重连认证等待期间由客户端中断'):c.reason==='peer_closed_during_auth_delay'?t('认证等待期间由客户端中断'):c.reason||'—'],[t('协议模式'),c.mode],[t('客户端声明用户名'),c.username||'—'],[t('客户端标识'),c.client_version||'—'],[t('客户端标记'),clientMark(c)],[t('标记到期'),date(c.mark_expires_at)],[t('存活核验'),c.liveness?(c.liveness.pending?t('等待 SSH 响应 · 已错过 {missed} / {max} 个响应窗口',{missed:number(c.liveness.missed),max:number(c.liveness.count_max)}):c.liveness.last_verified_at?t('最近检查收到 SSH 响应'):t('尚未完成 SSH 响应确认')):'—'],[t('最近 SSH 响应'),date(c.liveness?.last_verified_at||c.session?.last_verified_at)],[t('最近接收数据'),date(c.liveness?.last_received_at||c.session?.last_received_at)],[t('发送 / 接收'),number(c.bytes_sent)+' / '+number(c.bytes_received)+' bytes']]){const entry=el('dd',value);if(value==='—')entry.classList.add('detail-unavailable');else if([t('来源地址'),t('ASN / 组织'),t('客户端声明用户名'),t('发送 / 接收')].includes(label))entry.classList.add('detail-emphasis');if(label===t('状态'))entry.replaceChildren(statusBadge(c));meta.append(el('dt',label),entry);}const list=$('detail-attempts');list.replaceChildren();if(!attempts.length)list.append(el('p',t('此连接未提交认证信息。'),'empty'));for(const a of attempts){const item=el('article',undefined,'attempt');item.dataset.result=a.result;const head=el('header');head.append(el('span',a.method+' · '+(a.result==='simulated_success'?t('仿真成功'):I18n.language==='en'?a.result:({rejected:'拒绝',interrupted:'中断',pending:'待处理',probe:'探测'}[a.result]||a.result))),el('span',date(a.at)));item.append(head,el('p',t('用户名：')+(a.username||t('（空）'))));if(a.fingerprint)item.append(el('p',t('公钥指纹：')+a.fingerprint));item.append(el('p',a.public_key?t('公钥正文：'):(a.method==='password'?t('密码：'):t('交互回答：'))+(a.encoding==='base64'?t('（Base64 原始字节）'):''),'credential-label'),el('pre',a.public_key||a.credential||(a.method==='password'?t('（空密码）'):t('（无内容）')),'credential-value'));if(a.truncated)item.append(el('p',t('记录超出字段上限，内容已截断。'),'muted'));list.append(item);}renderSessionTrace(c);if(!$('detail-dialog').open)$('detail-dialog').showModal();}catch(err){$('app-error').textContent=err.message;}}
$('close-detail').addEventListener('click',()=>$('detail-dialog').close());
function currentFilter(){return Object.fromEntries([...new FormData($('filter-form'))].filter(([,value])=>value!==''));}
async function refresh(page=state.page,filter=state.filter,automatic=false){
  if(!state.loggedIn)return;
  if(state.view!=='overview')cancelParts();
  if(!automatic)storageTick?.abort();
  activeRefresh?.abort();
  const request=new AbortController();
  activeRefresh=request;
  const timeout=setTimeout(()=>request.abort(),30000);
  try{
    $('app-error').textContent='';
    if(state.view==='overview')await overview(automatic);
    else if(state.view==='connections')await connections(request.signal,page,filter);
    else await loadSettings(request.signal);
    if(state.view!=='overview'&&!request.signal.aborted)$('updated').textContent=t('更新于 ')+new Date().toLocaleTimeString(I18n.locale,{hour12:false});
  }catch(err){
    if(activeRefresh===request&&state.loggedIn)$('app-error').textContent=request.signal.aborted?t('刷新超时，请重试。'):err.message;
  }finally{
    clearTimeout(timeout);
    if(activeRefresh===request){activeRefresh=null;refreshDue=Date.now()+refreshSeconds*1000;}
  }
}
document.addEventListener('console-logout',()=>{activeRefresh?.abort();activeRefresh=null;ipState.request++;});
function tab(view){state.view=view;$('overview').hidden=view!=='overview';$('connections-view').hidden=view!=='connections';$('settings-view').hidden=view!=='settings';for(const v of ['overview','connections','settings']){$('tab-'+v).classList.toggle('active',v===view);$('tab-'+v).setAttribute('aria-selected',String(v===view));}refresh();}
$('tab-overview').addEventListener('click',()=>tab('overview'));$('tab-connections').addEventListener('click',()=>tab('connections'));$('refresh').addEventListener('click',()=>refresh());
$('filter-form').addEventListener('submit',e=>{e.preventDefault();state.limit=Number($('records-limit').value)||25;refresh(1,currentFilter());});
$('filter-form').addEventListener('reset',()=>{state.limit=25;refresh(1,{});});
$('previous').addEventListener('click',()=>refresh(Math.max(1,state.page-1)));
$('next').addEventListener('click',()=>refresh(state.page+1));
$('latest').addEventListener('click',()=>refresh(1));$('oldest').addEventListener('click',()=>refresh('last'));
document.addEventListener('DOMContentLoaded',()=>enter().catch(()=>showLogin()));

const activityKey='wzxjdssh-last-activity:'+location.pathname;
let lastBroadcast=0;
async function sendActivity(){
  if(!state.loggedIn||state.activityPending)return;
  state.activityPending=true;state.lastSignal=Date.now();
  try{await api('activity',{method:'POST'});}catch(err){if(state.loggedIn)$('app-error').textContent=err.message;}finally{state.activityPending=false;}
}
function checkIdle(){
  if(!state.loggedIn||Date.now()-state.lastActivity<state.idleTimeout)return false;
  showLogin();$('login-error').textContent=t('闲置超时，请重新登录。');
  fetch('api/logout',{method:'POST',credentials:'same-origin'}).catch(()=>{});return true;
}
function userActivity(event){
  if(!event.isTrusted||!state.loggedIn||checkIdle())return;
  const now=Date.now();state.lastActivity=now;
  if(now-lastBroadcast>1000){lastBroadcast=now;try{localStorage.setItem(activityKey,String(now));}catch{}}
  clearTimeout(activityTimer);
  if(now-state.lastSignal>=30000)sendActivity();else activityTimer=setTimeout(sendActivity,1000);
}
for(const name of ['pointerdown','pointermove','keydown','wheel','touchstart','input'])document.addEventListener(name,userActivity,{passive:true});
addEventListener('focus',userActivity);
document.addEventListener('visibilitychange',()=>{if(!document.hidden&&!checkIdle())autoRefresh(true);});
addEventListener('storage',event=>{if(event.key===activityKey){const at=Number(event.newValue);if(at>state.lastActivity&&at<=Date.now()+5000)state.lastActivity=at;}});
setInterval(checkIdle,5000);
const intervalKey='wzxjdssh-refresh-seconds:'+location.pathname;
const intervals=[0,5,10,30,60,300];
try{
  const saved=localStorage.getItem(intervalKey);
  if(saved!==null&&intervals.includes(Number(saved)))refreshSeconds=Number(saved);
  else if(localStorage.getItem('wzxjdssh-auto-update')==='false')refreshSeconds=0;
}catch{}
for(const seconds of intervals){
  const label=seconds===0?t('关'):seconds>=60?seconds/60+t(' 分钟'):seconds+t(' 秒');
  $('auto-refresh').add(new Option(label,String(seconds)));
}
$('auto-refresh').value=String(refreshSeconds);
function autoRefresh(immediate=false){
  if(!state.loggedIn||document.hidden)return;
  const editing=state.view==='connections'&&document.activeElement.matches('#filter-form input, #filter-form select');
  const unapplied=state.view==='connections'&&(JSON.stringify(currentFilter())!==JSON.stringify(state.filter)||Number($('records-limit').value)!==state.limit);
  const paused=!refreshSeconds||state.view==='settings'||!navigator.onLine||editing||unapplied||$('detail-dialog').open||$('ip-dialog').open;
  document.querySelector('.live-dot').classList.toggle('paused',paused);
  const left=Math.max(0,Math.ceil((refreshDue-Date.now())/1000));
  $('refresh-countdown').textContent=paused||activeRefresh||!left?'':t('{seconds} 秒后刷新',{seconds:left});
  if(!paused&&!activeRefresh&&(immediate||left===0))refresh(state.page,state.filter,!immediate);
}
$('auto-refresh').addEventListener('change',()=>{
  refreshSeconds=Number($('auto-refresh').value);
  try{localStorage.setItem(intervalKey,String(refreshSeconds));}catch{}
  autoRefresh(true);
});
addEventListener('online',()=>autoRefresh(true));
setInterval(autoRefresh,1000);
function durationLabel(ms){if(ms>=3600000&&ms%3600000===0)return number(ms/3600000)+t(' 小时');if(ms>=60000&&ms%60000===0)return number(ms/60000)+t(' 分钟');if(ms>=1000)return number(ms/1000)+t(' 秒');return number(ms)+t(' 毫秒');}
function renderStrategy(policy){
  const fields=$('strategy-fields');fields.replaceChildren();if(!policy){$('strategy-mode').textContent=t('暂不可用');return;}
  const banner=policy.mode==='banner';$('strategy-mode').textContent=banner?t('慢速横幅'):t('SSH 认证延迟');
  $('strategy-description').textContent=banner?t('首行等待 {delay} 为基准，每次加入 ±{jitter}% 随机扰动后发送横幅。',{delay:durationLabel(policy.delay_ms),jitter:number(policy.delay_jitter_percent)}):t('先完成 SSH 握手，接收认证后等待 {delay} 为基准，加入 ±{jitter}% 随机扰动后拒绝认证。',{delay:durationLabel(policy.delay_ms),jitter:number(policy.delay_jitter_percent)});
  const retryItems=[[t('单次认证重试阈值'),policy.single_auth_retry_threshold===0?t('禁用'):t('{count} 次连续单次密码拒绝后退出',{count:number(policy.single_auth_retry_threshold)})],[t('单次认证重试窗口'),durationLabel(policy.single_auth_retry_window_ms)+t(' · 按 IP 与完整 SSH 标识')],[t('单次认证重试冷却'),durationLabel(policy.single_auth_retry_cooldown_ms)+t(' · 重连不续期')]];
  const items=[...retryItems,[t('仿真 SSH 存活检查'),t('认证成功后立即核验，随后每 {delay} 核验',{delay:durationLabel(policy.ssh_keepalive_interval_ms)})],[t('存活响应窗口'),durationLabel(policy.ssh_keepalive_timeout_ms)+' × '+number(policy.ssh_keepalive_count_max)+t('，扣除服务端主动延迟')],[banner?t('首行 / 行间隔'):t('每次认证延迟'),durationLabel(policy.delay_ms)],[t('普通拖延随机范围'),durationLabel(policy.delay_min_ms)+' – '+durationLabel(policy.delay_max_ms)+' (±'+number(policy.delay_jitter_percent)+'%)'],banner?[t('横幅最大行长'),number(policy.max_line_length)+t(' 字节')]:[t('单连接认证上限'),policy.max_auth_tries?number(policy.max_auth_tries)+t(' 次'):t('不限次数')],[t('连接最长持续'),policy.slow_connection_lifetime==='unlimited'?t('不限时'):durationLabel(policy.max_connection_time_ms)],[t('满载回收'),t('新连接到达且容量满时，回收保持最久的慢速连接')],[t('握手超时'),durationLabel(policy.handshake_timeout_ms)],[t('凭据提交期限（单连接）'),durationLabel(policy.credential_timeout_ms)],[t('认证空闲超时'),durationLabel(policy.idle_timeout_ms)],[t('认证中断标记冷却'),durationLabel(policy.client_cooldown_ms)],[t('冷却重连认证初始等待'),durationLabel(policy.cooldown_auth_delay_ms)],[t('自适应认证范围'),durationLabel(policy.cooldown_auth_delay_min_ms)+' – '+durationLabel(policy.cooldown_auth_delay_max_ms)],[t('认证等待调整'),t('提前退出减少、继续会话增加 {step}；每连接一次',{step:durationLabel(policy.cooldown_auth_delay_step_ms)})],[t('认证等待随机扰动'),'±'+number(policy.cooldown_auth_jitter_percent)+t('%，实际值不低于下限')],[t('首次中断采样'),t('首次及冷却重连的本次认证等待减去一步调整量，直接下调；仍守下限')],[t('增加认证等待的条件'),t('shell / exec 接受后保持至少 {delay}，并收到 SSH 存活响应；仅经过时间不计',{delay:durationLabel(policy.cooldown_auth_success_hold_ms)})],[t('认证等待学习'),t('仅存内存，标记冷却后废弃，重启重置')],[t('冷却期间重连'),policy.cooldown_return_mode==='network_jitter'?t('延迟认证后仿真登录，响应随机迟滞'):t('认证成功后立即断开')],[t('同 IP 并发判定'),t('{count} 条连接在 {delay} 内重叠',{count:number(policy.parallel_connections),delay:durationLabel(policy.parallel_window_ms)})],[t('并发 IP 处理'),t('全部连接延迟拒绝，不标记认证超时')],[t('并发慢速标记冷却'),t('最后连接断开后闲置 {delay}',{delay:durationLabel(policy.parallel_cooldown_ms)})],[t('无凭据探针'),t('按单连接判定，只释放该连接，不标记 IP')],[t('旧版探针冷却兼容'),durationLabel(policy.probe_cooldown_ms)+t('；新无凭据规则不累计 IP 次数')],[t('总连接上限'),number(policy.max_clients)],[t('每 IP 并发上限'),policy.max_clients_per_ip?number(policy.max_clients_per_ip):t('不限制')],[t('每 IP 每分钟接入'),policy.connections_per_minute?number(policy.connections_per_minute):t('不限制')]];
  if(!banner&&policy.network_jitter){const p=policy.network_jitter;items.push([t('仿真响应常规延迟'),durationLabel(p.short_min_ms)+' – '+durationLabel(p.short_max_ms)],[t('仿真响应偶发停顿'),durationLabel(p.stall_min_ms)+' – '+durationLabel(p.stall_max_ms)+' ('+number(p.stall_percent)+'%)']);}
  for(const[label,value]of items){const pair=el('div');pair.append(el('dt',label),el('dd',value));fields.append(pair);}
}
let resizeTimer=0;addEventListener('resize',()=>{clearTimeout(resizeTimer);resizeTimer=setTimeout(()=>{if(state.loggedIn&&state.view==='overview'&&state.daily){chart(state.daily);}},100);});
function renderSettings(settings){
  if(document.activeElement!==$('idle-minutes'))$('idle-minutes').value=settings.idle_timeout_minutes;
  state.idleTimeout=settings.idle_timeout_seconds*1000;
  renderStrategy(settings.strategy);
}
$('tab-settings').addEventListener('click',()=>tab('settings'));
$('settings-form').addEventListener('submit',async event=>{event.preventDefault();const button=event.currentTarget.querySelector('button');const message=$('settings-message');button.disabled=true;message.textContent='';try{const settings=await api('settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({idle_timeout_minutes:Number($('idle-minutes').value)})});state.idleTimeout=settings.idle_timeout_seconds*1000;state.lastActivity=Date.now();$('idle-minutes').value=settings.idle_timeout_minutes;message.className='muted';message.textContent=t('设置已保存并生效。');try{localStorage.setItem('wzxjdssh-idle-timeout:'+location.pathname,String(state.idleTimeout));}catch{}}catch(err){message.className='error';message.textContent=err.message;}finally{button.disabled=false;}});
addEventListener('storage',event=>{if(event.key==='wzxjdssh-idle-timeout:'+location.pathname){const ms=Number(event.newValue);if(ms>=60000&&ms<=86400000)state.idleTimeout=ms;}});

function liveDuration(ms){
	ms=Number.isFinite(ms)?Math.max(0,ms):0;
  const seconds=Math.floor(Math.max(0,ms)/1000);
  if(seconds<60)return (ms/1000).toFixed(1)+t(' 秒');
  if(seconds<3600)return Math.floor(seconds/60)+t(' 分 ')+seconds%60+t(' 秒');
  return Math.floor(seconds/3600)+t(' 小时 ')+Math.floor(seconds%3600/60)+t(' 分');
}
function renderLive(live){
  const delays=live.longest_connections.map((item,index)=>{
    const row=el('li');const info=el('div',undefined,'live-rank-info');const source=el('div',item.peer,'live-source');
    const meta=el('div',t('在线 ')+liveDuration(item.duration_ms)+' · '+(item.delaying?t('正在延迟响应'):item.delayed_ms?t('等待客户端'):t('握手 / 等待认证')),'muted');
    if(item.simulated)meta.append(el('span',t(' · 仿真已确认 ')+liveDuration(item.verified_post_auth_ms)+t(' · 待核验 ')+liveDuration(item.unverified_post_auth_ms)));
    info.append(source,geoNode(item.ip),meta);
    if(item.connection_id){const button=el('button','#'+item.connection_id+t(' · 详情'),'quiet live-detail');button.addEventListener('click',()=>detail(item.connection_id));info.append(button);}
    const metric=el('div',undefined,'rank-count live-delay-metric');
    metric.title=t('只累计服务端主动等待，包含当前延迟；不包含等待客户端和心跳间隔。');
    metric.append(el('span',t('累计主动延迟'),'live-delay-label'),el('span',liveDuration(item.delayed_ms),'live-delay-value'));
    row.append(el('span',String(index+1).padStart(2,'0'),'rank-number'),info,metric);row.rowKey=item.connection_id;return row;
  });
  const concurrency=live.ip_concurrency.map((item,index)=>{
    const row=el('li');const info=el('div',undefined,'live-rank-info');info.append(el('div',item.ip,'live-source'),geoNode(item.ip),el('div',t('其中拖延中 {count} 条',{count:number(item.delaying_connections)}),'muted'));
    row.rowKey=item.ip;
    const count=item.connections===1?t('{count} 条连接',{count:number(1)}):number(item.connections)+t(' 条');
    row.append(el('span',String(index+1).padStart(2,'0'),'rank-number'),info,el('span',count,'rank-count'));return row;
  });
  for(const [id,rows] of [['rank-delays',delays],['rank-concurrency',concurrency]]){
    updateRows(id,rows.length?rows:[el('li',t('暂无在线连接'),'empty')]);
  }
}

function clientMark(c){if(c.client_mark==='handshake_probe')return t('握手探针 · 静默冷却至 ')+date(c.mark_expires_at);if(c.client_mark==='parallel_slow')return t('同 IP 并发 · 慢速策略');const labels={single_auth_retry:t('单次认证反复重试'),auth_interrupted:t('认证延迟中断（可能超时）'),cooldown:t('冷却标记'),simulated_success:t('旧版仿真后断开'),simulated_network:t('仿真网络迟滞')};return c.client_mark?(labels[c.client_mark]||c.client_mark)+(c.mark_expires_at<Date.now()?t(' · 已冷却'):t(' · 冷却中')):'—';}

function renderIPDelays(items){
  const rows=items.map((item,index)=>{
    const row=el('li'),info=el('div',undefined,'live-rank-info');
    row.rowKey=item.ip;
    info.append(el('div',item.ip,'live-source'),geoNode(item.ip));
    const meta=el('div',undefined,'rank-inline-meta');
    meta.append(el('span',t('累计实际拖延 ')+liveDuration(item.delayed_ms),'muted'));
    const button=el('button',t('查看连接'),'quiet live-detail');
    button.addEventListener('click',()=>ipDetail(item.ip,historyDates()));meta.append(button);
    if(item.longest_connection_id){
      const longest=el('button',t('最长 #')+item.longest_connection_id,'quiet live-detail');
      longest.addEventListener('click',()=>detail(item.longest_connection_id));meta.append(longest);
    }
    info.append(meta);
    row.append(el('span',String(index+1).padStart(2,'0'),'rank-number'),info,el('span',liveDuration(item.longest_ms),'rank-count'));
    return row;
  });
  updateRows('rank-ip-delays',rows.length?rows:[el('li',t('暂无拖延记录'),'empty')]);
}

const sessionStages={authenticated:t('仿真认证完成'),global_request:t('收到全局请求'),channel_requested:t('收到通道请求'),channel_rejected:t('通道被拒绝'),channel_confirmation_failed:t('通道确认未送达'),channel_confirmed:t('通道确认已发送'),request_received:t('收到会话请求'),request_reply_failed:t('会话请求回复失败'),request_accepted:t('会话请求已接受'),request_rejected:t('会话请求被拒绝'),channel_closed:t('会话通道已关闭'),session_held:t('SSH 响应已确认且会话达到学习门槛')};
function renderSessionTrace(c){const section=$('detail-session');const trace=c.session;section.hidden=!trace&&!['simulated_network','simulated_closed'].includes(c.status);const meta=$('session-meta'),events=$('session-events');meta.replaceChildren();events.replaceChildren();if(!trace){if(!section.hidden){meta.append(el('dt',t('阶段记录')),el('dd',t('此历史连接未采集阶段信息。')));}return;}for(const [label,value]of [[t('仿真认证完成'),date(trace.authenticated_at)],[t('认证前耗时'),liveDuration(Math.max(0,trace.authenticated_at-c.started_at))],[t('认证后经过'),liveDuration(trace.post_auth_ms)],...(trace.verification_version===1?[[t('仿真已确认在线'),liveDuration(trace.verified_post_auth_ms)],[t('待核验 / 未确认尾段'),liveDuration(trace.unverified_post_auth_ms)]]:[[t('仿真已确认在线'),t('旧记录未采集，不补算')]]),[t('最后记录阶段'),sessionStages[trace.last_stage]||trace.last_stage],[t('结束信息'),trace.ended_at?(trace.end_error||t('连接结束')):(c.liveness?t('服务端仍持有连接；是否响应见存活核验，经过时间不等于实际拖延'):t('旧记录未采集存活核验，不能据此确认当前响应'))]])meta.append(el('dt',label),el('dd',value));for(const e of trace.events||[]){const item=el('li');item.append(el('span','+'+liveDuration(Math.max(0,e.at-trace.authenticated_at)),'muted'),el('span',(sessionStages[e.stage]||e.stage)+(e.kind?' · '+e.kind:'')));events.append(item);}}

let emergencyState=null,emergencyEnds=0,emergencyBusy=false;
function renderEmergency(data){emergencyState=data;emergencyEnds=performance.now()+Math.max(0,data.remaining_ms||0);updateEmergency();}
function updateEmergency(){if(!emergencyState)return;const left=Math.max(0,Math.ceil((emergencyEnds-performance.now())/1000));const button=$('emergency-drop');button.disabled=emergencyBusy||!emergencyState.available||left>0;button.textContent=left>0?t('SSH 暂停中 · {seconds} 秒后恢复',{seconds:left}):t('释放全部连接 · 暂停 SSH 60 秒');$('emergency-status').textContent=left>0?t('SSH 端口 {port} 的新接入直接关闭，管理网页可继续使用。',{port:emergencyState.port}):emergencyState.available?t('可用 · 仅影响 SSH 端口 {port}；点击后立即生效。',{port:emergencyState.port}):I18n.serverText(emergencyState.reason)||t('当前无法使用紧急连接释放。');}
$('emergency-drop').addEventListener('click',async()=>{if(emergencyBusy)return;emergencyBusy=true;updateEmergency();try{renderEmergency(await api('emergency',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'}));}catch(err){$('emergency-status').textContent=err.message;}finally{emergencyBusy=false;const left=Math.max(0,emergencyEnds-performance.now());$('emergency-drop').disabled=!emergencyState?.available||left>0;}});
setInterval(()=>{if(state.loggedIn&&state.view==='settings')updateEmergency();},1000);
setInterval(()=>{if(state.loggedIn&&state.view==='settings'&&!document.hidden&&!emergencyBusy)api('emergency').then(renderEmergency).catch(()=>{});},5000);
