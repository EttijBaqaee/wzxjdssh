'use strict';
// Only display preferences are persistent. Query results live for one session.
const periods={all:'全部',today:'今天',yesterday:'昨天','7d':'近 7 天','30d':'近 30 天','90d':'近 90 天',custom:'自定义'};
const trendNames={counts:'连接与认证趋势',ips:'独立来源 IP',delay:'累计实际拖延',traffic:'总发送 / 总接收',peak:'在线连接峰值'};
const statsView={range:'all',dates:{},loaded:{},failures:{},pending:{},day:'',runtime:null,summary:null,rankGeo:{},liveGeo:{}};
const utcDate=ms=>new Date(ms).toISOString().slice(0,10);
const utcMinute=ms=>new Date(ms).toISOString().slice(0,16).replace('T',' ');
function historyDates(){
  const w=statsView.ranksWindow||statsView.summary?.window;
  return w&&w.name!=='all'?{from:utcDate(w.from),to:utcDate(w.until-1)}:{};
}
function trendPresentation(){
  switch($('trend-metric').value){
    case 'traffic':return {labels:[t('发送'),t('接收')],format:trafficBytes,axis:n=>trafficBytes(n).replace(/\.\d+ /,' ')};
    case 'delay':return {labels:[t('累计实际拖延')],format:liveDuration,axis:n=>n>=3600000?(n/3600000).toFixed(1)+'h':n>=60000?(n/60000).toFixed(1)+'m':n>=1000?(n/1000).toFixed(1)+'s':n+'ms'};
    case 'peak':return {labels:[t('在线连接峰值')],format:number};
    case 'ips':return {labels:[t('独立来源 IP')],format:number};
    default:return {labels:[t('连接'),t('认证尝试')],format:number};
  }
}
function resetTrend(){
  state.hideTrend?.();state.updateTrend=null;state.daily=null;state.trendDay=null;
  $('trend').replaceChildren();$('trend-subtitle').textContent='';
  $('trend-title').removeAttribute('data-i18n');$('trend-title').textContent=t(trendNames[$('trend-metric').value]);
  const {labels}=trendPresentation();document.querySelectorAll('.trend-panel .legend span').forEach((n,i)=>{n.hidden=!labels[i];n.textContent=labels[i]||'';});
}
function compareMetrics(data){
  const w=data.window,prev=data.before;
  const label=$('period-label');
  if(!prev){label.textContent=t('全部保留数据 · UTC');return;}
  label.textContent=utcDate(w.from)+' – '+utcMinute(w.until-1)+' UTC · '+t('对比')+' '+utcDate(w.previous)+' – '+utcMinute(w.previous_until-1)+(data.partial?' · '+t('对比时段记录可能不完整'):'');
  const series=d=>[d.stored.connections,null,null,null,d.total_delayed_ms,d.total_verified_post_auth_ms,d.stored.attempts,d.stored.unique_ips,null,d.stored.auth_rejected,d.stored.rejected+d.stored.probe_blocked,d.traffic.bytes_sent+d.traffic.bytes_received];
  const previous=series(prev);
  series(data).forEach((current,i)=>{
    if(current===null)return;
    const card=$('cards').children[i],old=previous[i];let line=card.querySelector('.metric-delta');
    if(!line){line=el('div',undefined,'metric-delta');card.append(line);}
    const change=current-old,percent=old?Math.abs(change/old*100).toLocaleString(I18n.locale,{maximumFractionDigits:1})+'%':change?t('新增'):'0%';
    const prior=i===11?trafficBytes(old):[4,5].includes(i)?shortTime(old):number(old);
    const text=(i===11?t('收发合计')+' · ':'')+($('period-compare').value==='year'?t('去年同期'):t('上期'))+' '+prior+'  '+(data.partial?'—':(change>0?'↑ ':change<0?'↓ ':'')+percent);
    setText(line,text);line.title=text;line.dataset.direction=data.partial?'':change>0?'up':change<0?'down':'';
  });
}
function paintPart(part,data){
  const anchor=readingAnchor(),positions=rankPositions();
  if(part==='live'){
    statsView.runtime=data.runtime;statsView.liveGeo=data.ip_geo||{};
    state.geo={...statsView.rankGeo,...statsView.liveGeo};renderLive(data.runtime.live);
    setText($('storage-health'),t('实时指标与今日连接不受范围影响。时长与流量按连接开始日归组，认证按发生日统计。存储错误：')+number(data.runtime.storage_errors));
  }else if(part==='summary')statsView.summary=data;
  else if(part==='ranks'){
    statsView.ranksWindow=data.window;statsView.rankGeo=data.ip_geo||{};state.geo={...statsView.liveGeo,...statsView.rankGeo};
    const s=data.stored;rank('rank-sources',s.sources);rank('rank-users',s.usernames);rank('rank-methods',s.methods);
    rank('rank-clients',s.client_versions);rank('rank-passwords',s.passwords,t('（空密码）'));renderIPDelays(data.ip_delays||[]);
  }else{
    $('trend-subtitle').textContent=t(({day:'按天',hour:'按小时',week:'按周',weeks:'按多周'})[data.bucket])+' · UTC';chart(data.stored.daily);
  }
  if(part==='live'||part==='summary'){
    const summary=statsView.summary,runtime=statsView.runtime;
    renderMetrics({stored:{},...summary,runtime:runtime||{live:{}}});
    if(summary)compareMetrics(summary);
    for(const [i,card] of Array.from($('cards').children).entries()){
      if([1,2,3].includes(i)?runtime:summary)continue;
      for(const node of card.querySelectorAll('.value,.traffic-number,.duration-exact')){
        setText(node,'—');node.removeAttribute('title');node.removeAttribute('aria-label');
      }
      setText(card.querySelector('.card-hint'),t('正在读取…'));
    }
    const traffic=$('cards').querySelector('.traffic-card .card-hint');if(traffic)setText(traffic,t('所选时段开始的连接，含在线连接'));
  }
  if(part==='ranks'||part==='live')fitRankWindows(positions);
  if(anchor){const shift=anchor.node.getBoundingClientRect().top-anchor.top;if(Math.abs(shift)>=1)window.scrollBy(0,shift);}
}
function resetHistory(){
  statsView.loaded={};statsView.failures={};statsView.summary=null;statsView.ranksWindow=null;statsView.rankGeo={};
  $('cards').replaceChildren();$('period-label').textContent=t('正在读取…');$('period-error').textContent='';
  for(const list of rankLists)if(!list.classList.contains('live-rank-list')||list.id==='rank-ip-delays')list.replaceChildren();
  resetTrend();
  if(statsView.runtime)paintPart('live',{runtime:statsView.runtime,ip_geo:statsView.liveGeo});
}
function choosePeriod(range,dates={}){
  statsView.range=range;statsView.dates=dates;
  $('period-compare').hidden=range==='all';
  for(const b of $('period-options').children)b.setAttribute('aria-pressed',String(b.value===range));
  resetHistory();refresh();
}
function toggleDates(show){
  $('period-dates').hidden=!show;
  for(const input of $('period-dates').querySelectorAll('input')){input.disabled=!show;input.max=utcDate(Date.now());}
}
for(const [key,title] of Object.entries(periods)){
  const b=el('button',t(title),'quiet');b.type='button';b.value=key;b.setAttribute('aria-pressed',String(key==='all'));
  b.addEventListener('click',()=>{
    toggleDates(key==='custom');
    if(key==='custom'){$('period-from').value||=utcDate(Date.now()-6*86400000);$('period-to').value||=utcDate(Date.now());$('period-from').focus();}
    else choosePeriod(key);
  });$('period-options').append(b);
}
$('period-compare').addEventListener('change',()=>choosePeriod(statsView.range,statsView.dates));
$('period-form').addEventListener('submit',e=>{
  e.preventDefault();const from=$('period-from').value,to=$('period-to').value;
  if(!from||!to||from>to||Date.parse(to)-Date.parse(from)>=366*86400000){$('period-error').textContent=t('请选择先后正确且不超过 366 天的日期。');return;}
  choosePeriod('custom',{from,to});
});
for(const [key,title] of Object.entries(trendNames))$('trend-metric').add(new Option(t(title),key));
$('trend-metric').addEventListener('change',()=>{statsView.pending.trend?.abort();delete statsView.pending.trend;resetTrend();delete statsView.loaded.trend;refresh(state.page,state.filter,true);});
resetTrend();
// Slow historical reads must not block later live ticks. Each part owns one
// cancellable flight, and changing range or leaving the tab cancels all four.
const partCadence={live:0,summary:15000,ranks:30000,trend:60000};
function cancelParts(){for(const ctl of Object.values(statsView.pending))ctl.abort();statsView.pending={};}
function overview(automatic=false){
  if(!automatic)cancelParts();
  const day=utcDate(Date.now());if(day!==statsView.day){cancelParts();statsView.day=day;resetHistory();}
  const tasks=[];
  for(const [part,interval] of Object.entries(partCadence)){
    if(automatic&&statsView.pending[part])continue;
    if(automatic&&Date.now()-(statsView.loaded[part]||0)<Math.max(0,interval-300))continue;
    const ctl=new AbortController();statsView.pending[part]=ctl;
    const params=new URLSearchParams({part});if(part!=='live'){
      params.set('range',statsView.range);for(const [key,value] of Object.entries(statsView.dates))params.set(key,value);
      if(part==='summary')params.set('compare',$('period-compare').value);
      if(part==='trend')params.set('metric',$('trend-metric').value);
    }
    const timer=setTimeout(()=>ctl.abort(),14500);
    const task=api('stats?'+params,{signal:ctl.signal}).then(data=>{
      if(ctl.signal.aborted||statsView.pending[part]!==ctl||!state.loggedIn||state.view!=='overview')return;
      paintPart(part,data);statsView.loaded[part]=Date.now();delete statsView.failures[part];
      if(part==='live')$('updated').textContent=t('更新于 ')+new Date().toLocaleTimeString(I18n.locale,{hour12:false});
    }).catch(err=>{
      if(statsView.pending[part]===ctl&&state.loggedIn)statsView.failures[part]=t(({live:'实时连接',summary:'统计概览',ranks:'历史榜单',trend:'趋势指标'})[part])+': '+(ctl.signal.aborted?t('刷新超时，请重试。'):err.message);
    }).finally(()=>{
      clearTimeout(timer);if(statsView.pending[part]!==ctl)return;delete statsView.pending[part];
      $('period-error').textContent=Object.values(statsView.failures).join(' · ');
    });
    if(part==='live')tasks.push(task);
  }
  return Promise.all(tasks);
}
document.addEventListener('console-logout',()=>{
  cancelParts();statsView.runtime=null;statsView.liveGeo={};state.geo={};resetHistory();
  for(const list of rankLists)list.replaceChildren();
});

function searchTools(){
  const form=$('filter-form'),submit=form.querySelector('[type=submit]');
  const tools=el('div',undefined,'sort-tools'),advanced=el('details',undefined,'advanced-search');
  const fields=el('div',undefined,'search-fields');
  advanced.append(el('summary',t('高级筛选')),fields);
  const field=(parent,label,control)=>{const node=el('label');node.append(el('span',t(label)),control);parent.append(node);};
  function select(parent,name,label,values){
    const node=el('select');if(name)node.name=name;
    for(const [key,text] of values)node.add(new Option(t(text),key));field(parent,label,node);return node;
  }
  function input(name,label,type='text',hint=''){
    const node=el('input');node.type=type;node.name=name;node.placeholder=hint;
    if(type==='number'){node.min='0';node.step='1';node.max='9007199254740991';}
    if(type==='date')node.min='1970-01-01';field(fields,label,node);
  }
  select(tools,'sort','排序依据',[['','最近连接'],['first','首次连接'],['connections','连接次数'],['active','当前在线'],['attempts','认证次数'],['duration','最长在线时长'],['delay','累计实际拖延'],['traffic','收发合计']]);
  select(tools,'dir','排序方向',[['','降序'],['asc','升序']]);
  select(tools,'','每页条数',[['25','25'],['50','50'],['100','100']]).id='records-limit';
  input('from','开始日期 · UTC','date');input('to','结束日期 · UTC','date');
  select(fields,'online','在线状态',[['','全部'],['1','仅在线'],['0','已结束']]);
  select(fields,'method','认证方式',[['','全部'],['password','password'],['publickey','publickey'],['keyboard-interactive','keyboard-interactive']]);
  input('country','国家、地区或省份','text',t('名称或国家代码'));input('asn','ASN','text','AS1234');
  input('reason','关闭原因','text',t('精确原因代码'));
  for(const [key,low,high] of [['duration','最短时长 (ms)','最长时长 (ms)'],['delay','最小拖延 (ms)','最大拖延 (ms)'],['traffic','最小收发合计 (B)','最大收发合计 (B)']]){
    input(key+'_min',low,'number');input(key+'_max',high,'number');
  }
  submit.before(tools);form.append(advanced);
  const note=form.nextElementSibling;note.replaceChildren(el('span',t('仅汇总匹配的连接。时间按连接开始日筛选；明细继承筛选条件。')));
  for(const id of ['latest','ip-latest'])$(id).textContent=t('首页');
  for(const id of ['oldest','ip-oldest'])$(id).textContent=t('末页');
  $('ip-geo').nextElementSibling.textContent=t('仅显示符合筛选条件的连接。');
  form.addEventListener('reset',()=>{advanced.open=false;});
  form.addEventListener('invalid',e=>{if(fields.contains(e.target))advanced.open=true;},true);
}
document.addEventListener('DOMContentLoaded',searchTools);
let storageTick=null;
setInterval(async()=>{
  if(storageTick||!state.loggedIn||document.hidden||!navigator.onLine||!refreshSeconds||state.view!=='settings'||activeRefresh)return;
  const ctl=new AbortController();storageTick=ctl;const timer=setTimeout(()=>ctl.abort(),12000);
  try{await loadStorage(ctl.signal);}catch{/* loadStorage displays errors in the storage panel. */}finally{clearTimeout(timer);storageTick=null;}
},60000);
document.addEventListener('console-logout',()=>storageTick?.abort());
