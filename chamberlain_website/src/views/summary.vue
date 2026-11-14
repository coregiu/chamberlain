<template>
  <div class="page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">LIBRARY · TECH NOTES</span>
        <h1 class="page-title">技术总结</h1>
        <p class="page-desc">工程实践、系统设计与问题排查的经验沉淀，以在线书库的形式整理。</p>
      </div>
      <div class="page-actions">
        <a class="p-button p-button-secondary" href="../books/summary/_build/html/index.html"
           target="_blank" rel="noopener">
          <i class="pi pi-external-link"></i><span>新窗口打开</span>
        </a>
      </div>
    </header>

    <section class="panel iframe-panel">
      <div class="panel-head">
        <div>
          <span class="eyebrow">PUBLISHED BOOK</span>
          <h2>技术总结 · 在线书库</h2>
        </div>
        <span class="panel-meta">EMBEDDED HTML</span>
      </div>
      <div class="iframe-wrap">
        <iframe id="iframeContent" class="doc-frame" src="../books/summary/_build/html/index.html"
                title="技术总结在线书库"></iframe>
      </div>
    </section>
  </div>
</template>

<script>
export default {
  name: "summary",
  data() {

  }
}
</script>

<style scoped>
.iframe-panel {
  overflow: hidden;
}

.iframe-wrap {
  padding: 12px;
}

.doc-frame {
  display: block;
  width: 100%;
  height: clamp(480px, calc(100vh - 330px), 920px);
  border: 1px solid rgba(125, 211, 252, 0.14);
  border-radius: 12px;
  background: #0a1626;
}
</style>
