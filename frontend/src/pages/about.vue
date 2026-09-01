<script setup lang="ts">
import { ref } from "vue";
import { RouterLink } from "vue-router";

const copied = ref("");
const installCommand = "npx @larksuite/cli@latest install";
const authCommand = 'lark-cli auth login --scope "docs:document.content:read docs:document:export drive:drive.metadata:readonly"';
const verifyCommand = "lark-cli --version && lark-cli auth status";

async function copy(label: string, command: string) {
  await navigator.clipboard.writeText(command);
  copied.value = label;
  window.setTimeout(() => { if (copied.value === label) copied.value = ""; }, 1600);
}
</script>

<template>
  <main class="guide-shell">
    <nav><RouterLink to="/">← 返回下载器</RouterLink><span>使用说明</span></nav>
    <header class="guide-hero">
      <div class="guide-icon"><img src="/lark-docs.svg" alt="飞书文档下载器图标" /></div>
      <div class="guide-copy"><p class="eyebrow">QUICK START</p><h1>三步开始下载</h1><p>安装飞书 CLI，授权读取与导出文档，即可开始使用。</p></div>
    </header>
    <section class="steps">
      <article class="step-card"><div class="step-number">1</div><div class="step-content"><h2>安装飞书 CLI</h2><p>打开系统终端，运行安装命令，并按提示完成应用配置。</p><div class="command"><code>{{ installCommand }}</code><button @click="copy('install', installCommand)">{{ copied === 'install' ? '已复制' : '复制' }}</button></div></div></article>
      <article class="step-card featured"><div class="step-number">2</div><div class="step-content"><h2>授权文档权限 <span>必需</span></h2><p>运行后在浏览器确认授权。下载器仅申请读取内容、导出文档和读取文件元数据的权限。</p><div class="command"><code>{{ authCommand }}</code><button @click="copy('auth', authCommand)">{{ copied === 'auth' ? '已复制' : '复制' }}</button></div><div class="scope-list"><span>读取文档内容</span><span>导出文档</span><span>读取云盘元数据</span></div></div></article>
      <article class="step-card"><div class="step-number">3</div><div class="step-content"><h2>确认安装与授权</h2><p>能看到 CLI 版本和当前账号信息，即表示准备完成。</p><div class="command"><code>{{ verifyCommand }}</code><button @click="copy('verify', verifyCommand)">{{ copied === 'verify' ? '已复制' : '复制' }}</button></div></div></article>
    </section>
    <section class="ready-card"><div><strong>准备完成</strong><p>粘贴飞书 Wiki 链接，选择保存目录，然后开始下载。</p></div></section>
    <p class="tip">遇到 <code>missing_scope</code> 时，重新执行第 2 步并在浏览器完成授权即可。</p>
  </main>
</template>

<style scoped>
.guide-shell{max-width:920px;margin:0 auto;padding:38px 42px 48px}.guide-shell nav{display:flex;justify-content:space-between;align-items:center;color:#8a959d;font-size:12px}.guide-shell nav a{color:#52616c;text-decoration:none;font-weight:700}.guide-hero{text-align:center;padding:44px 20px 30px}.guide-icon{width:66px;height:66px;margin:0 auto 18px;border-radius:20px;background:#fff;box-shadow:0 14px 35px #3b83ff24;display:grid;place-items:center}.guide-icon img{width:58px;height:58px}.guide-hero h1{font-size:34px}.guide-hero>p:last-child{max-width:560px;margin:10px auto 0;color:#75828b;line-height:1.7}.steps{display:grid;gap:14px}.step-card{display:flex;gap:18px;padding:24px;background:#fffffff2;border:1px solid #e3e9eb;border-radius:20px;box-shadow:0 12px 35px #32444f0a}.step-card.featured{border-color:#cadbff;box-shadow:0 14px 38px #3b83ff12}.step-number{flex:0 0 36px;width:36px;height:36px;display:grid;place-items:center;border-radius:11px;background:#edf3ff;color:#3b83ff;font-weight:850}.step-content{min-width:0;flex:1}.step-content h2{margin:1px 0 6px;font-size:16px}.step-content h2 span{margin-left:6px;padding:3px 7px;border-radius:999px;background:#eaf8f4;color:#078477;font-size:9px;vertical-align:2px}.step-content>p{margin:0 0 14px;color:#77848c;font-size:12px;line-height:1.6}.command{display:flex;align-items:center;gap:12px;padding:12px 13px;border-radius:12px;background:#17212b;color:#dce7ed}.command code{flex:1;padding:0;background:none;color:inherit;font:11px/1.6 ui-monospace,SFMono-Regular,Menlo,monospace;word-break:break-all}.command button{flex:0 0 auto;border:0;border-radius:7px;padding:7px 10px;background:#ffffff16;color:#fff;font-size:10px;cursor:pointer}.scope-list{display:flex;flex-wrap:wrap;gap:7px;margin-top:10px}.scope-list span{padding:5px 8px;border-radius:7px;background:#f1f5f9;color:#687781;font-size:10px}.ready-card{display:flex;align-items:center;justify-content:space-between;margin-top:18px;padding:22px 25px;border-radius:20px;background:linear-gradient(135deg,#3578f6,#5b93ff);color:#fff;box-shadow:0 15px 35px #3578f62b}.ready-card strong{font-size:16px}.ready-card p{margin:5px 0 0;color:#e8f0ff;font-size:11px}.ready-card a{padding:10px 14px;border-radius:10px;background:#fff;color:#326fe0;text-decoration:none;font-size:12px;font-weight:800}.tip{text-align:center;color:#859198;font-size:11px;margin:18px 0 0}.tip code{color:#52616c}@media(max-width:700px){.guide-shell{padding:25px 18px}.guide-hero{padding-top:32px}.step-card{padding:18px}.ready-card{align-items:flex-start;gap:14px}.command{align-items:flex-start}}
</style>

<style scoped>
.guide-shell { max-width: 1080px; height: 100%; padding: 50px 30px 12px; overflow-x: hidden; overflow-y: auto; overscroll-behavior: contain; }
.guide-hero { display: flex; align-items: center; justify-content: center; gap: 16px; text-align: left; padding: 8px 12px 12px; }
.guide-copy .eyebrow { margin-bottom: 2px; }
.guide-copy h1 { font-size: 25px; }
.guide-copy > p:last-child { margin: 3px 0 0; color: #75828b; font-size: 11px; }
.guide-icon { flex: 0 0 auto; width: 54px; height: 54px; margin: 0; }
.guide-icon img { width: 48px; height: 48px; }
.steps { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; }
.step-card { flex-direction: column; gap: 7px; padding: 12px 14px; }
.step-number { width: 30px; height: 30px; flex-basis: 30px; }
.step-content h2 { margin-bottom: 3px; font-size: 14px; }
.step-content > p { margin-bottom: 8px; font-size: 10px; line-height: 1.45; }
.command { align-items: flex-start; }
.command { padding: 9px 10px; }
.command code { font-size: 9px; line-height: 1.45; }
.command button { padding: 5px 8px; }
.scope-list { gap: 4px; margin-top: 6px; }
.scope-list span { padding: 3px 6px; font-size: 8px; }
.ready-card { margin-top: 9px; padding: 10px 18px; }
.ready-card p { margin-top: 2px; }
.ready-card a { padding: 8px 12px; }
.tip { margin-top: 7px; font-size: 9px; }
</style>
