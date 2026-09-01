<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { Events } from "@wailsio/runtime";
import { AppService } from "../../bindings/changeme";
import { RouterLink } from "vue-router";

type Progress = { completed: number; total: number; title: string; status: string; message: string };
const wikiURL = ref(""); const outputDir = ref(""); const concurrency = ref(4); const retries = ref(3);
const resume = ref(true); const profile = ref(""); const running = ref(false); const error = ref("");
const progress = ref<Progress>({ completed: 0, total: 0, title: "", status: "idle", message: "" });
const logs = ref<string[]>([]);
const result = ref<{ total: number; success: number; failed: number; skipped: number; manifestPath: string } | null>(null);
const percent = computed(() => progress.value.total ? Math.round(progress.value.completed / progress.value.total * 100) : 0);
const canStart = computed(() => !!wikiURL.value.trim() && !!outputDir.value.trim() && !running.value);

const unsubscribe = Events.On("download:progress", (event: { data: Progress }) => {
  progress.value = event.data;
  const label = event.data.status === "success" ? "完成" : event.data.status === "skipped" ? "跳过" : "失败";
  logs.value.unshift(`${label} · ${event.data.title}${event.data.message ? ` · ${event.data.message}` : ""}`);
});
onBeforeUnmount(() => unsubscribe());
onMounted(async () => {
  try { outputDir.value = await AppService.DefaultDownloadDirectory(); }
  catch (reason) { error.value = messageOf(reason); }
});
const messageOf = (reason: unknown) => reason instanceof Error ? reason.message : String(reason);

async function chooseDirectory() {
  try { const selected = await AppService.SelectOutputDirectory(); if (selected) outputDir.value = selected; }
  catch (reason) { error.value = messageOf(reason); }
}
async function startDownload() {
  if (!canStart.value) return;
  running.value = true; error.value = ""; result.value = null; logs.value = [];
  progress.value = { completed: 0, total: 0, title: "正在读取 Wiki 目录…", status: "running", message: "" };
  try {
    result.value = await AppService.StartDownload({ url: wikiURL.value.trim(), outputDir: outputDir.value.trim(),
      concurrency: concurrency.value, retries: retries.value, resume: resume.value, profile: profile.value.trim() });
  } catch (reason) { error.value = messageOf(reason); } finally { running.value = false; }
}
async function cancelDownload() { await AppService.CancelDownload(); logs.value.unshift("正在停止下载…"); }
</script>

<template>
  <main class="shell">
    <header class="hero">
      <div class="brand-mark"><img src="/lark-docs.svg" alt="飞书文档下载器图标" /></div>
      <div><h2>飞书文档下载器</h2><p class="subtitle">并发下载整个 Wiki 目录，保留层级、图片与独立资源目录。</p></div>
      <div class="hero-actions"><RouterLink class="guide-link" to="/about">使用说明</RouterLink><div class="status-pill" :class="{ active: running }"><span></span>{{ running ? "下载中" : "就绪" }}</div></div>
    </header>
    <section class="grid">
      <div class="card form-card">
        <label>飞书 Wiki 链接</label><n-input v-model:value="wikiURL" size="large" placeholder="https://your-team.feishu.cn/wiki/..." clearable />
        <label>保存位置</label><div class="directory-row"><n-input v-model:value="outputDir" size="large" placeholder="选择本地目录" /><n-button size="large" @click="chooseDirectory">浏览</n-button></div>
        <div class="options">
          <div><label>并发任务</label><n-input-number v-model:value="concurrency" :min="1" :max="8" /></div>
          <div><label>失败重试</label><n-input-number v-model:value="retries" :min="0" :max="8" /></div>
          <div><label>CLI Profile（可选）</label><n-input v-model:value="profile" placeholder="default" /></div>
        </div>
        <div class="resume-row"><div><strong>断点续传</strong><small>已存在且非空的文档会自动跳过</small></div><n-switch v-model:value="resume" /></div>
        <div class="actions"><n-button v-if="running" size="large" secondary type="error" @click="cancelDownload">停止</n-button><n-button size="large" type="primary" :disabled="!canStart" :loading="running" @click="startDownload">{{ running ? "正在下载" : "开始下载" }}</n-button></div>
        <p v-if="error" class="error-box">{{ error }}</p>
      </div>
      <aside class="card progress-card">
        <div class="progress-head"><span>任务进度</span><strong>{{ percent }}%</strong></div><n-progress type="line" :percentage="percent" :show-indicator="false" :height="10" />
        <p class="current">{{ progress.title || "等待开始" }}</p><p class="counter">{{ progress.completed }} / {{ progress.total || "—" }} 篇文档</p>
        <div v-if="result" class="result-grid"><div><strong>{{ result.success }}</strong><span>成功</span></div><div><strong>{{ result.skipped }}</strong><span>跳过</span></div><div><strong>{{ result.failed }}</strong><span>失败</span></div></div>
        <div class="log-list"><p v-if="!logs.length">运行记录会显示在这里</p><div v-for="(item, index) in logs.slice(0, 8)" :key="index">{{ item }}</div></div>
        <p v-if="result" class="manifest">Manifest：{{ result.manifestPath }}</p>
      </aside>
    </section>
  </main>
</template>

<style scoped>
.brand-mark { background: #fff; box-shadow: 0 12px 30px #3b83ff26; overflow: hidden; }
.brand-mark img { width: 52px; height: 52px; display: block; }
.eyebrow { color: #3b83ff; }
.hero h2 { margin: 0; font-family: "PingFang SC", "Microsoft YaHei", sans-serif; font-size: 16px; font-weight: 900 !important; -webkit-text-stroke: .25px currentColor; }
.hero-actions { margin-left: auto; display: flex; align-items: center; gap: 10px; }
.guide-link { color: #3b83ff; text-decoration: none; font-size: 12px; font-weight: 750; padding: 9px 13px; border: 1px solid #d9e5ff; border-radius: 999px; background: #f5f8ff; }
</style>
