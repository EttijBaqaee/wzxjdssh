'use strict';
let clearingDatabase=false,updatingIPDB=false,clearPoll=0,clearGeneration=0,storageGeneration=0;
function cancelClearPoll(){
 clearTimeout(clearPoll);
 clearGeneration++;
}
document.addEventListener('console-logout',()=>{
 cancelClearPoll();storageGeneration++;clearingDatabase=false;
 $('clear-db-status').textContent='';$('clear-database').disabled=true;
});
function scheduleClearPoll(delay){
 cancelClearPoll();
 const generation=clearGeneration;
 clearPoll=setTimeout(async()=>{
  if(!state.loggedIn||state.view!=='settings')return;
  if(document.hidden||!navigator.onLine){scheduleClearPoll(2000);return;}
  const controller=new AbortController();
  const timer=setTimeout(()=>controller.abort(),10000);
  try{
   const data=await api('database/clear',{signal:controller.signal});
   if(generation===clearGeneration)renderClearDB(data);
  }catch{
   if(generation!==clearGeneration||!state.loggedIn)return;
   retryClearStatus(Math.min(delay*2,15000));
  }finally{clearTimeout(timer);}
 },delay);
}
function retryClearStatus(delay){
 $('clear-database').disabled=true;
 $('clear-db-status').className='muted';
 $('clear-db-status').textContent=t('暂时无法确认清理状态，{seconds} 秒后重新查询。',{seconds:delay/1000});
 scheduleClearPoll(delay);
}
function renderIPDB(data){
 updatingIPDB=!!data.updating;
 $('ipdb-update').disabled=!data.enabled||updatingIPDB;
 $('ipdb-update').textContent=updatingIPDB?t('正在更新…'):t('更新数据库');
 const list=$('ipdb-status');list.replaceChildren();
 list.closest('.ipdb-panel').classList.toggle('ipdb-disabled',!data.enabled);
 if(!data.enabled){
  list.append(el('strong',t('IP 归属查询未启用。')),el('span',t('如需启用，请在编排环境中设置：'),'muted'),el('code','WZXJDSSH_IPDB_ENABLED=true'));
  return;
 }
 for(const item of data.databases||[]){const row=el('div',undefined,'ipdb-row');row.append(el('strong',item.name),el('span',item.ready?t('已加载 · ')+number(item.bytes/1048576)+' MiB':t('未加载'),item.ready?'':'error'),el('span',item.ready?t('库构建于 ')+date(item.build_at):I18n.serverText(item.error)||t('等待后台下载'),'muted'));if(item.ready&&item.error)row.append(el('span',I18n.serverText(item.error),'error'));list.append(row);}
 list.append(el('p',t('缓存 {entries} / {max} 项 · 闲置 {seconds} 秒失效',{entries:number(data.cache_entries),max:number(data.cache_max),seconds:number(data.cache_ttl_seconds)})+' · '+(data.auto_update?t('每 {days} 天更新过期库',{days:number(data.update_days)}):t('自动更新已关闭')),'muted'));
}
function renderClearDB(data){
 cancelClearPoll();
 const wasRunning=clearingDatabase;clearingDatabase=!!data.running;$('clear-database').disabled=clearingDatabase;
 $('clear-db-status').textContent=clearingDatabase?t('正在释放连接并清理记录，请稍候…'):I18n.serverText(data.error)||(data.cleared?t('已清空 {count} 条连接及关联认证、标签记录。',{count:number(data.deleted_connections)}):'');
 if(!clearingDatabase&&data.finished_at)$('clear-db-status').append(' · '+date(data.finished_at));
 $('clear-db-status').className=data.error?'error':'muted';
 if(wasRunning&&!clearingDatabase){
  if(data.cleared){state.page=1;for(const id of ['detail-dialog','ip-dialog'])if($(id).open)$(id).close();$('detail-attempts').replaceChildren();}
  if(state.view==='settings')loadStorage().catch(()=>{});
 }
 if(clearingDatabase)scheduleClearPoll(1000);
}
let bannerDirty=false,bannerLoaded=false,pendingBanner='';
function renderBanner(data,replaceInput=false){
 $('banner-current').textContent=data.server_version;
 if(replaceInput||!bannerDirty){$('banner-value').value=data.server_version.slice('SSH-2.0-'.length);bannerDirty=false;}
 bannerLoaded=true;$('banner-save').disabled=false;
}
async function loadStorage(signal){
 const generation=++storageGeneration;
 try{
  const data=await api('database/storage',{signal});
  if(generation!==storageGeneration||signal?.aborted)return;
  const limit=data.max_bytes,ratio=limit?data.bytes/limit:0;
  $('storage-size').textContent=trafficBytes(data.bytes);
  $('storage-limit').textContent=limit?trafficBytes(limit):t('未启用');
  $('storage-days').textContent=data.retention_days===1?t('1 天'):t('{days} 天',{days:number(data.retention_days)});
  $('storage-deleted').textContent=number(data.capacity_deleted);
  $('storage-meter').hidden=!limit;
  $('storage-meter').value=Math.min(1,ratio);
  const percent=ratio>0&&ratio<0.001?'<0.1%':(ratio*100).toFixed(1)+'%';
  $('storage-ratio').textContent=limit?percent:t('按天保留');
  $('storage-panel').classList.toggle('near-limit',ratio>=0.9);
  $('storage-note').textContent=limit?t('主库、WAL 和 SHM 合计。清理阈值不是磁盘硬配额，回收期间可能暂时超出。'):t('未启用容量清理。仅按保留天数清理，另请关注磁盘剩余空间。');
  $('storage-error').textContent='';
 }catch(err){
  if(generation===storageGeneration&&!signal?.aborted)$('storage-error').textContent=err.message;
  throw err;
 }
}
async function loadSettings(signal){
 cancelClearPoll();
 const generation=clearGeneration;
 const modules=[
  ['settings',renderSettings,t('管理设置')],['emergency',renderEmergency,t('紧急保护')],
  ['ipdb',renderIPDB,t('IP 归属数据库')],['banner',data=>renderBanner(data),t('SSH 横幅')],
  ['database/clear',data=>{if(generation===clearGeneration)renderClearDB(data);},t('清理数据库')]
 ];
 const tasks=modules.map(async([path,render])=>{
  try{
   const data=await api(path,{signal});
   if(!signal.aborted)render(data);
  }catch(err){
   if(path==='database/clear'&&generation===clearGeneration&&state.loggedIn&&state.view==='settings'&&activeRefresh?.signal===signal){retryClearStatus(2000);return;}
   throw err;
  }
 });
 const results=await Promise.allSettled([...tasks,loadStorage(signal)]);
 if(signal.aborted)throw new Error(t('刷新超时，请重试。'));
 const failures=results.flatMap((result,i)=>result.status==='rejected'?[modules[i]?.[2]||t('数据库与存储')]:[]);
 if(failures.length)throw new Error(t('以下模块未能刷新：{modules}',{modules:failures.join(' · ')}));
}
$('banner-value').addEventListener('input',()=>{bannerDirty=true;$('banner-message').textContent='';});
$('banner-form').addEventListener('submit',async event=>{
 event.preventDefault();if(!bannerLoaded)return;pendingBanner='SSH-2.0-'+$('banner-value').value;$('banner-pending').textContent=pendingBanner;$('banner-error').textContent='';$('banner-password').value='';$('banner-dialog').showModal();$('banner-password').focus();
});
$('cancel-banner').addEventListener('click',()=>$('banner-dialog').close());
$('banner-dialog').addEventListener('close',()=>{$('banner-password').value='';$('banner-error').textContent='';$('banner-pending').textContent='';pendingBanner='';});
$('banner-confirm-form').addEventListener('submit',async event=>{
 event.preventDefault();const button=$('banner-confirm'),message=$('banner-message');button.disabled=true;$('banner-error').textContent='';message.textContent='';
 const password=$('banner-password').value.trim(),server_version=pendingBanner;$('banner-password').value='';
 try{const data=await api('banner',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({password,server_version})});$('banner-dialog').close();renderBanner(data,true);message.className='muted';message.textContent=t('横幅已修改，新 SSH 连接立即生效。');}
 catch(err){$('banner-error').textContent=err.message;}
 finally{button.disabled=false;}
});
document.addEventListener('console-logout',()=>{if($('banner-dialog').open)$('banner-dialog').close();$('banner-password').value='';$('banner-value').value='';$('banner-current').textContent='—';$('banner-message').textContent='';bannerDirty=false;bannerLoaded=false;$('banner-save').disabled=true;});
$('ipdb-update').addEventListener('click',async()=>{const button=$('ipdb-update');button.disabled=true;$('ipdb-message').textContent='';try{renderIPDB(await api('ipdb/update',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'}));$('ipdb-message').textContent=t('后台更新已提交；下载失败时保留原库，SSH 服务不受影响。');}catch(err){$('ipdb-message').textContent=err.message;button.disabled=false;}});
$('clear-database').addEventListener('click',()=>{$('clear-db-error').textContent='';$('clear-db-password').value='';$('clear-db-dialog').showModal();$('clear-db-password').focus();});
$('cancel-clear-db').addEventListener('click',()=>$('clear-db-dialog').close());
$('clear-db-dialog').addEventListener('close',()=>{$('clear-db-password').value='';$('clear-db-error').textContent='';});
$('clear-db-form').addEventListener('submit',async event=>{
 event.preventDefault();const button=event.currentTarget.querySelector('button');button.disabled=true;$('clear-db-error').textContent='';
  const password=$('clear-db-password').value.trim();$('clear-db-password').value='';
  cancelClearPoll();
  const generation=clearGeneration;
  const controller=new AbortController();
  const timeout=setTimeout(()=>controller.abort(),15000);
  try{
   const data=await api('database/clear',{method:'POST',signal:controller.signal,headers:{'Content-Type':'application/json'},body:JSON.stringify({password,confirm:'CLEAR_DATABASE'})});
   if(generation!==clearGeneration)return;
   $('clear-db-dialog').close();renderClearDB(data);
  }catch(err){
   if(generation!==clearGeneration)return;
   if(controller.signal.aborted||err instanceof TypeError){$('clear-db-dialog').close();retryClearStatus(2000);}
   else $('clear-db-error').textContent=err.message;
  }finally{clearTimeout(timeout);button.disabled=false;}
});
setInterval(()=>{if(state.loggedIn&&state.view==='settings'&&!document.hidden&&updatingIPDB)api('ipdb').then(renderIPDB).catch(()=>{});},3000);
