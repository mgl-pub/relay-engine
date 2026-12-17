<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'

type FileMap = {id:number;name:string;path_prefix:string;source_type:string;backend_url?:string;local_root?:string;auth_mode:string;token_source:string;token_header?:string;token_cookie?:string;jwt_secret_configured:boolean;jwt_issuer?:string;jwt_audience?:string;remote_auth_url?:string;image_enabled:boolean;image_format:string;image_quality:number;image_signing_secret_configured:boolean;image_strip_metadata:boolean;enabled:boolean}
const token=ref(sessionStorage.getItem('relay_admin_token')||'')
const authenticated=ref(false)
const maps=ref<FileMap[]>([])
const loading=ref(false)
const dialog=ref(false)
const editing=ref<number|null>(null)
const form=ref<any>({})
const view=ref<'maps'|'settings'>('maps')
const serviceSettings=ref({cache_ttl_seconds:3600,cache_max_bytes:536870912})
const cacheTTLMinutes=computed({get:()=>serviceSettings.value.cache_ttl_seconds/60,set:(value:number)=>serviceSettings.value.cache_ttl_seconds=Math.round(value*60)})
const cacheMaxMiB=computed({get:()=>serviceSettings.value.cache_max_bytes/(1024*1024),set:(value:number)=>serviceSettings.value.cache_max_bytes=Math.round(value*1024*1024)})
const activeCount=computed(()=>maps.value.filter(m=>m.enabled).length)
const imageCount=computed(()=>maps.value.filter(m=>m.image_enabled).length)
const defaults=()=>({name:'',path_prefix:'/images/',source_type:'http',backend_url:'',local_root:'',auth_mode:'none',token_source:'bearer',token_header:'',token_cookie:'',jwt_secret:'',jwt_issuer:'',jwt_audience:'',remote_auth_url:'',image_enabled:false,image_format:'original',image_quality:82,image_signing_secret:'',image_strip_metadata:true,enabled:true})
const headers=()=>({Authorization:'Bearer '+token.value,'Content-Type':'application/json'})
async function api(path:string,init:RequestInit={}){const res=await fetch('/api/v1'+path,{...init,headers:{...headers(),...(init.headers||{})}});if(!res.ok){const body=await res.json().catch(()=>({}));throw new Error(body.error||res.statusText)}return res.status===204?null:res.json()}
async function loadSettings(){try{serviceSettings.value=await api('/settings')}catch(e:any){ElMessage.error('读取服务设置失败：'+e.message)}}
async function load(){loading.value=true;try{const data=await api('/file-maps');maps.value=data.items;authenticated.value=true;await loadSettings()}catch(e:any){authenticated.value=false;if(e.message!=='unauthorized')ElMessage.error(e.message)}finally{loading.value=false}}
async function saveSettings(){try{serviceSettings.value=await api('/settings',{method:'PUT',body:JSON.stringify(serviceSettings.value)});ElMessage.success('缓存设置已保存并立即生效')}catch(e:any){ElMessage.error(e.message)}}
function login(){sessionStorage.setItem('relay_admin_token',token.value);load()}
function openCreate(){editing.value=null;form.value=defaults();dialog.value=true}
function openEdit(row:FileMap){editing.value=row.id;form.value={...defaults(),...row,jwt_secret:'',image_signing_secret:''};dialog.value=true}
async function save(){try{await api(editing.value?'/file-maps/'+editing.value:'/file-maps',{method:editing.value?'PUT':'POST',body:JSON.stringify(form.value)});ElMessage.success('映射已保存并生效');dialog.value=false;await load()}catch(e:any){ElMessage.error(e.message)}}
async function remove(row:FileMap){try{await ElMessageBox.confirm('删除映射「'+row.name+'」？','确认删除',{type:'warning'});await api('/file-maps/'+row.id,{method:'DELETE'});ElMessage.success('已删除');await load()}catch(e:any){if(e!=='cancel')ElMessage.error(e.message)}}
onMounted(()=>{if(token.value)load()})
</script>
<template>
<div class="shell">
  <aside class="sidebar">
    <div class="brand"><div class="brand-mark">R</div><div><b>Relay Engine</b><small>CONTENT PROCESSING</small></div></div>
    <div class="nav" :class="{active:view==='maps'}" @click="view='maps'">▦ <span>File Map</span></div>
    <div class="nav" :class="{active:view==='settings'}" @click="view='settings'">⚙ <span>服务设置</span></div>
    <div class="sidebar-foot">MVP · Content Resource Engine</div>
  </aside>
  <main class="main">
    <header class="topbar"><span>控制台 <i>/</i> {{view==='maps'?'File Map':'服务设置'}}</span><el-tag type="success" effect="light">服务运行中</el-tag></header>
    <section class="page-head"><div><h1>{{view==='maps'?'文件映射':'服务设置'}}</h1><p>{{view==='maps'?'管理内容资源入口、来源与处理策略。普通流量仍由 Nginx 处理。':'配置全局派生缓存策略，保存后立即应用于运行中的缓存。'}}</p></div><el-button v-if="view==='maps'" type="primary" size="large" @click="openCreate" :disabled="!authenticated">＋ 新增映射</el-button></section>
    <template v-if="!authenticated">
      <el-card class="login-card" shadow="never"><h2>管理认证</h2><p>请输入部署时设置的 RELAY_ADMIN_TOKEN。</p><el-input v-model="token" type="password" show-password placeholder="管理令牌" @keyup.enter="login"/><el-button type="primary" @click="login">连接管理服务</el-button></el-card>
    </template>
    <template v-else>
      <template v-if="view==='maps'">
      <section class="stats">
        <div class="stat"><small>映射总数</small><strong>{{maps.length}}</strong><span>已配置资源入口</span></div>
        <div class="stat"><small>已启用</small><strong>{{activeCount}}</strong><span>正在生效</span></div>
        <div class="stat"><small>图片处理</small><strong>{{imageCount}}</strong><span>启用 libvips 处理</span></div>
      </section>
      <el-card class="table-card" shadow="never">
        <div class="table-head"><div><h3>File Map</h3><p>配置保存在 SQLite，请求直接读取内存快照</p></div><el-button @click="load" :loading="loading">刷新</el-button></div>
        <el-table :data="maps" v-loading="loading" empty-text="还没有映射，创建第一条 File Map">
          <el-table-column label="名称" min-width="150"><template #default="{row}"><b>{{row.name}}</b><small class="sub">{{row.source_type.toUpperCase()}}</small></template></el-table-column>
          <el-table-column prop="path_prefix" label="访问路径" min-width="170"/>
          <el-table-column label="资源来源" min-width="240"><template #default="{row}">{{row.source_type==='http'?row.backend_url:row.local_root}}</template></el-table-column>
          <el-table-column label="认证" width="110"><template #default="{row}"><el-tag :type="row.auth_mode==='none'?'info':'warning'">{{row.auth_mode}}</el-tag></template></el-table-column>
          <el-table-column label="图片处理" width="110"><template #default="{row}"><el-tag :type="row.image_enabled?'success':'info'">{{row.image_enabled?'已启用':'关闭'}}</el-tag></template></el-table-column>
          <el-table-column label="状态" width="90"><template #default="{row}"><el-tag :type="row.enabled?'success':'info'">{{row.enabled?'启用':'停用'}}</el-tag></template></el-table-column>
          <el-table-column label="操作" width="150" fixed="right"><template #default="{row}"><el-button link type="primary" @click="openEdit(row)">编辑</el-button><el-button link type="danger" @click="remove(row)">删除</el-button></template></el-table-column>
        </el-table>
      </el-card>
      </template>
      <el-card v-else class="table-card settings-card" shadow="never">
        <div class="table-head"><div><h3>图片缓存</h3><p>仅影响派生处理结果缓存，不会修改源文件。</p></div></div>
        <el-form label-position="top" class="settings-form">
          <el-form-item label="缓存有效期（分钟）"><el-input-number v-model="cacheTTLMinutes" :min="1" :max="43200" :step="60" controls-position="right"/></el-form-item>
          <el-form-item label="缓存最大容量（MiB）"><el-input-number v-model="cacheMaxMiB" :min="16" :max="1048576" :step="128" controls-position="right"/></el-form-item>
          <p class="field-hint">有效期范围：1 分钟至 30 天。容量范围：16 MiB 至 1 TiB。达到容量上限后，系统按最早修改时间清理缓存；过期缓存会在读取或清理时移除。</p>
          <el-button type="primary" @click="saveSettings">保存并应用</el-button>
        </el-form>
      </el-card>
    </template>
  </main>
  <el-dialog v-model="dialog" :title="editing?'编辑映射':'新增文件映射'" width="min(680px,94vw)" destroy-on-close>
    <el-form :model="form" label-position="top">
      <div class="section-title">基础信息</div>
      <el-form-item label="映射名称" required><el-input v-model="form.name" placeholder="例如：图片资源"/></el-form-item>
      <el-form-item label="访问路径" required><el-input v-model="form.path_prefix" placeholder="/images/"/></el-form-item>
      <el-form-item label="来源类型"><el-radio-group v-model="form.source_type"><el-radio-button value="http">HTTP 后端</el-radio-button><el-radio-button value="local">本地目录</el-radio-button></el-radio-group></el-form-item>
      <el-form-item v-if="form.source_type==='http'" label="后端地址" required><el-input v-model="form.backend_url" placeholder="http://files:8080/assets/"/></el-form-item>
      <el-form-item v-else label="本地绝对目录" required><el-input v-model="form.local_root" placeholder="/data/assets/"/></el-form-item>
      <div class="section-title">认证策略</div>
      <el-form-item label="认证模式"><el-radio-group v-model="form.auth_mode"><el-radio-button value="none">不认证</el-radio-button><el-radio-button value="jwt">本地 JWT</el-radio-button><el-radio-button value="remote">远程认证</el-radio-button></el-radio-group></el-form-item>
      <template v-if="form.auth_mode!=='none'">
        <el-form-item label="Token 位置"><el-radio-group v-model="form.token_source"><el-radio-button value="bearer">Authorization Bearer</el-radio-button><el-radio-button value="header">自定义 Header</el-radio-button><el-radio-button value="cookie">Cookie</el-radio-button></el-radio-group></el-form-item>
        <el-form-item v-if="form.token_source==='header'" label="Header 名称" required><el-input v-model="form.token_header" placeholder="例如：X-Access-Token"/></el-form-item>
        <el-form-item v-if="form.token_source==='cookie'" label="Cookie 名称" required><el-input v-model="form.token_cookie" placeholder="例如：access_token"/></el-form-item>
      </template>
      <template v-if="form.auth_mode==='jwt'"><el-form-item label="HMAC 密钥"><el-input v-model="form.jwt_secret" type="password" show-password :placeholder="editing?'留空则保留现有密钥':'JWT signing secret'"/></el-form-item><el-form-item label="Issuer（可选）"><el-input v-model="form.jwt_issuer"/></el-form-item><el-form-item label="Audience（可选）"><el-input v-model="form.jwt_audience"/></el-form-item></template>
      <el-form-item v-if="form.auth_mode==='remote'" label="认证服务 URL"><el-input v-model="form.remote_auth_url" placeholder="https://auth.example.com/introspect"/></el-form-item>
      <div class="section-title">内容处理</div>
      <el-form-item>
        <el-switch v-model="form.image_enabled" active-text="启用 libvips 图片处理" inactive-text="仅返回原始内容"/>
        <div v-if="form.image_enabled" class="image-options">
          <el-form-item label="默认输出编码"><el-select v-model="form.image_format" style="width:100%"><el-option label="保持原格式" value="original"/><el-option label="自动协商（AVIF / WebP）" value="auto"/><el-option label="WebP" value="webp"/><el-option label="AVIF" value="avif"/><el-option label="JPEG" value="jpeg"/><el-option label="PNG" value="png"/></el-select></el-form-item>
          <el-form-item label="默认编码质量"><div class="quality-control"><el-slider v-model="form.image_quality" :min="1" :max="100"/><el-input-number v-model="form.image_quality" :min="1" :max="100" controls-position="right"/></div></el-form-item>
          <el-form-item label="图片 URL 加密密钥"><el-input v-model="form.image_signing_secret" type="password" show-password :placeholder="editing && form.image_signing_secret_configured ? '留空则保留现有密钥' : '至少 32 个字符，用于生成不透明加密令牌'"/></el-form-item>
          <el-form-item><el-switch v-model="form.image_strip_metadata" active-text="转换时移除 EXIF / GPS 等元数据"/></el-form-item>
          <p class="field-hint">默认 URL 不需要处理参数。需要单独变换时，由你的服务端生成短期加密令牌，客户端只传一个 t 参数；明文 w/h/q 等参数会被拒绝。</p>
        </div>
      </el-form-item>
      <el-form-item><el-switch v-model="form.enabled" active-text="立即启用映射"/></el-form-item>
    </el-form>
    <template #footer><el-button @click="dialog=false">取消</el-button><el-button type="primary" @click="save">保存并生效</el-button></template>
  </el-dialog>
</div>
</template>
