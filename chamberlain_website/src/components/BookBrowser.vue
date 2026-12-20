<template>
  <div class="page book-page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">{{ meta.eyebrow }}</span>
        <h1 class="page-title">{{ meta.title }}</h1>
        <p class="page-desc">
          {{ meta.description }}
          <span class="mono path-hint" v-if="listing.directory">/mnt/d/Books/{{ listing.directory }}</span>
        </p>
      </div>
      <div class="page-actions">
        <Button label="刷新目录" icon="pi pi-refresh" class="p-button-secondary"
                :disabled="loading" @click="refresh"/>
      </div>
    </header>

    <section v-if="!selectedFile" class="panel library-panel">
      <div class="panel-head">
        <div>
          <span class="eyebrow">BOOKSHELF</span>
          <h2>{{ currentDirectory }}</h2>
        </div>
        <span class="panel-meta">
          <span class="led" :class="error ? 'status-error' : 'status-ok'"></span>
          <template v-if="keyword">{{ filteredEntries.length }} / {{ entries.length }} 项</template>
          <template v-else>{{ entries.length }} 项</template>
        </span>
      </div>

      <div class="library-toolbar">
        <div class="breadcrumb-group">
          <Button v-if="canGoUp" label="上级" icon="pi pi-arrow-left"
                  class="p-button-secondary p-button-sm" @click="goUp"/>
          <nav class="breadcrumbs" aria-label="书籍目录路径">
            <template v-for="(crumb, index) in breadcrumbs" :key="crumb.path || 'root'">
              <button type="button" class="crumb"
                      :class="{'is-current': index === breadcrumbs.length - 1}"
                      :disabled="index === breadcrumbs.length - 1"
                      @click="goBreadcrumb(crumb)">{{ crumb.name }}</button>
              <i v-if="index < breadcrumbs.length - 1" class="pi pi-angle-right crumb-sep"></i>
            </template>
          </nav>
        </div>
        <div class="search-box">
          <i class="pi pi-search"></i>
          <input v-model="keyword" type="search" placeholder="筛选当前目录..." aria-label="筛选当前目录"/>
        </div>
      </div>

      <div v-if="loading" class="empty-wrap">
        <div class="empty-state">
          <i class="pi pi-spin pi-spinner"></i>
          <span>正在读取书籍目录...</span>
        </div>
      </div>
      <div v-else-if="error" class="empty-wrap">
        <div class="empty-state error-state">
          <i class="pi pi-exclamation-triangle"></i>
          <span>{{ error }}</span>
          <Button label="重试" icon="pi pi-refresh" class="p-button-secondary p-button-sm"
                  @click="refresh"/>
        </div>
      </div>
      <div v-else-if="filteredEntries.length === 0" class="empty-wrap">
        <div class="empty-state">
          <i class="pi pi-inbox"></i>
          <span>{{ keyword ? "没有匹配的书籍或目录" : "这个目录还没有书籍" }}</span>
        </div>
      </div>
      <div v-else class="book-list">
        <div v-for="entry in filteredEntries" :key="entry.path"
             class="book-row" :class="{'is-dir': entry.isDir}"
             role="button" tabindex="0"
             @click="openEntry(entry)"
             @keydown.enter.prevent="openEntry(entry)"
             @keydown.space.prevent="openEntry(entry)">
          <span class="book-icon">
            <i :class="fileIcon(entry)"></i>
          </span>
          <div class="book-main">
            <div class="book-name" :title="entry.name">{{ entry.name }}</div>
            <div class="book-meta">
              <span class="chip">{{ entry.isDir ? "目录" : (entry.extension || "文件").toUpperCase() }}</span>
              <span v-if="!entry.isDir">{{ formatSize(entry.size) }}</span>
              <span v-if="entry.modTime">{{ formatTime(entry.modTime) }}</span>
            </div>
          </div>
          <div class="book-actions">
            <template v-if="!entry.isDir">
              <a class="p-button p-button-secondary p-button-sm" :href="fileUrl(entry)"
                 target="_blank" rel="noopener" @click.stop>
                <i class="pi pi-external-link"></i><span>新窗口</span>
              </a>
              <a class="p-button p-button-text p-button-sm" :href="fileUrl(entry, true)"
                 :title="'下载 ' + entry.name" @click.stop>
                <i class="pi pi-download"></i>
              </a>
            </template>
            <span class="book-open-hint">
              <template v-if="entry.isDir">
                <span>进入</span><i class="pi pi-angle-right"></i>
              </template>
              <template v-else>
                <i class="pi pi-book"></i><span>阅读</span>
              </template>
            </span>
          </div>
        </div>
      </div>
    </section>

    <section v-else class="panel reader-panel">
      <div class="panel-head reader-head">
        <div class="reader-title">
          <span class="eyebrow">{{ meta.eyebrow }} · READING</span>
          <h2 :title="selectedFile.name">{{ selectedFile.name }}</h2>
          <div class="reader-meta">
            <span class="chip">{{ (selectedFile.extension || "文件").toUpperCase() }}</span>
            <span>{{ formatSize(selectedFile.size) }}</span>
            <span v-if="selectedFile.modTime">{{ formatTime(selectedFile.modTime) }}</span>
          </div>
        </div>
        <div class="page-actions">
          <Button label="返回列表" icon="pi pi-arrow-left" class="p-button-secondary p-button-sm"
                  @click="closeReader"/>
          <a class="p-button p-button-secondary p-button-sm" :href="readerUrl"
             target="_blank" rel="noopener">
            <i class="pi pi-external-link"></i><span>新窗口</span>
          </a>
          <a class="p-button p-button-sm" :href="downloadUrl">
            <i class="pi pi-download"></i><span>下载</span>
          </a>
        </div>
      </div>
      <div class="reader-body">
        <iframe v-if="previewKind === 'pdf' || previewKind === 'text' || previewKind === 'html'"
                :key="readerUrl" class="doc-frame" :src="readerUrl" :title="selectedFile.name"></iframe>
        <div v-else-if="previewKind === 'image'" class="image-viewer">
          <img :src="readerUrl" :alt="selectedFile.name"/>
        </div>
        <div v-else class="reader-fallback">
          <i class="pi pi-file"></i>
          <p>该文件格式暂不支持在线预览，请下载或在新窗口中打开。</p>
          <div class="reader-fallback-actions">
            <Button label="返回列表" icon="pi pi-arrow-left" class="p-button-secondary"
                    @click="closeReader"/>
            <a class="p-button" :href="downloadUrl">
              <i class="pi pi-download"></i><span>下载文件</span>
            </a>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script>
import {listBooks, bookFileUrl} from "../api/books";

const CATEGORY_META = {
  philosophy: {
    title: "人生哲学",
    eyebrow: "LIBRARY · PHILOSOPHY",
    description: "浏览“哲学”目录下的书籍，支持文件夹进入与 PDF 在线阅读。"
  },
  technology: {
    title: "技术总结",
    eyebrow: "LIBRARY · TECHNOLOGY",
    description: "浏览“技术”目录下的书籍，支持文件夹进入与 PDF 在线阅读。"
  }
}

export default {
  name: "BookBrowser",
  props: {
    category: {
      type: String,
      required: true
    }
  },
  data() {
    return {
      loading: true,
      error: "",
      listing: {
        category: "",
        categoryName: "",
        directory: "",
        path: "",
        breadcrumbs: [],
        entries: []
      },
      currentPath: "",
      keyword: "",
      selectedFile: null
    }
  },
  computed: {
    meta() {
      return CATEGORY_META[this.category] || {
        title: "书籍学习",
        eyebrow: "LIBRARY",
        description: "浏览本地书籍目录。"
      }
    },
    entries() {
      return this.listing.entries || []
    },
    filteredEntries() {
      let keyword = this.keyword.trim().toLowerCase()
      if (!keyword) {
        return this.entries
      }
      return this.entries.filter(entry => entry.name.toLowerCase().indexOf(keyword) !== -1)
    },
    breadcrumbs() {
      return this.listing.breadcrumbs || []
    },
    canGoUp() {
      return this.breadcrumbs.length > 1
    },
    currentDirectory() {
      if (this.breadcrumbs.length === 0) {
        return this.meta.title
      }
      return this.breadcrumbs[this.breadcrumbs.length - 1].name
    },
    previewKind() {
      return this.selectedFile ? this.selectedFile.previewType : ""
    },
    readerUrl() {
      return this.selectedFile ? bookFileUrl(this.category, this.selectedFile.path) : ""
    },
    downloadUrl() {
      return this.selectedFile ? bookFileUrl(this.category, this.selectedFile.path, true) : ""
    }
  },
  mounted() {
    this.loadDirectory("")
  },
  watch: {
    category() {
      this.keyword = ""
      this.selectedFile = null
      this.loadDirectory("")
    }
  },
  methods: {
    async loadDirectory(path) {
      this.loading = true
      this.error = ""
      this.selectedFile = null
      try {
        let listing = await listBooks(this.category, path)
        this.listing = listing
        this.currentPath = listing.path || ""
      } catch (err) {
        let message = err && err.message ? err.message : "无法读取书籍目录"
        if (message.indexOf("not found") !== -1) {
          message = "目录不存在或尚未挂载，请检查 /mnt/d/Books 下的书籍目录。"
        } else if (message.indexOf("unknown book category") !== -1) {
          message = "未知的书籍分类。"
        } else if (message.indexOf("Failed to fetch") !== -1 || message.indexOf("NetworkError") !== -1) {
          message = "无法连接书籍服务，请确认后端服务已启动。"
        }
        this.listing = {
          category: this.category,
          categoryName: this.listing.categoryName || this.meta.title,
          directory: this.listing.directory || "",
          path: path || "",
          breadcrumbs: [{name: this.listing.categoryName || this.meta.title, path: ""}],
          entries: []
        }
        this.currentPath = path || ""
        this.error = message
      } finally {
        this.loading = false
      }
    },
    async refresh() {
      await this.loadDirectory(this.currentPath)
    },
    openEntry(entry) {
      if (entry.isDir) {
        this.keyword = ""
        this.loadDirectory(entry.path)
      } else {
        this.selectedFile = entry
      }
    },
    closeReader() {
      this.selectedFile = null
    },
    goBreadcrumb(breadcrumb) {
      this.keyword = ""
      this.loadDirectory(breadcrumb.path)
    },
    goUp() {
      if (!this.canGoUp) {
        return
      }
      this.keyword = ""
      this.loadDirectory(this.breadcrumbs[this.breadcrumbs.length - 2].path)
    },
    fileUrl(entry, download) {
      return bookFileUrl(this.category, entry.path, !!download)
    },
    fileIcon(entry) {
      if (entry.isDir) {
        return "pi pi-folder"
      }
      switch (entry.previewType) {
        case "pdf":
          return "pi pi-file-pdf"
        case "image":
          return "pi pi-image"
        case "text":
          return "pi pi-file-edit"
        case "html":
          return "pi pi-code"
        default:
          return "pi pi-file"
      }
    },
    formatSize(size) {
      if (!size) {
        return "0 B"
      }
      let units = ["B", "KB", "MB", "GB", "TB"]
      let value = size
      let index = 0
      while (value >= 1024 && index < units.length - 1) {
        value = value / 1024
        index++
      }
      let display = index === 0 ? String(value) : value.toFixed(value >= 100 ? 0 : value >= 10 ? 1 : 2)
      return display + " " + units[index]
    },
    formatTime(time) {
      if (!time) {
        return ""
      }
      let date = new Date(time)
      if (isNaN(date.getTime())) {
        return ""
      }
      let pad = value => String(value).padStart(2, "0")
      return date.getFullYear() + "-" + pad(date.getMonth() + 1) + "-" + pad(date.getDate())
        + " " + pad(date.getHours()) + ":" + pad(date.getMinutes())
    }
  }
}
</script>

<style scoped>
.path-hint {
  margin-left: 6px;
  color: var(--dim);
  font-size: 10px;
}

.library-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
  padding: 14px 20px;
  border-bottom: 1px solid rgba(125, 211, 252, 0.09);
}

.breadcrumb-group {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px;
  min-width: 0;
}

.breadcrumbs {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px;
  min-width: 0;
}

.crumb {
  padding: 4px 7px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--muted);
  font-family: var(--sans);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.18s ease, background 0.18s ease;
}

.crumb:hover:not(:disabled) {
  color: var(--text);
  background: rgba(34, 211, 238, 0.08);
}

.crumb.is-current {
  color: #a5f3fc;
  cursor: default;
}

.crumb-sep {
  color: var(--dim);
  font-size: 0.6rem;
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
  flex: 0 1 280px;
  min-width: 210px;
}

.search-box i {
  position: absolute;
  left: 11px;
  color: var(--dim);
  font-size: 0.78rem;
  pointer-events: none;
}

.search-box input {
  width: 100%;
  height: 36px;
  padding: 0 12px 0 32px;
  border: 1px solid rgba(125, 211, 252, 0.18);
  border-radius: 10px;
  background: rgba(4, 12, 22, 0.72);
  color: var(--text);
  font-family: var(--sans);
  font-size: 12px;
  outline: none;
  transition: border-color 0.18s ease, box-shadow 0.18s ease;
}

.search-box input::placeholder {
  color: var(--dim);
}

.search-box input:focus {
  border-color: rgba(34, 211, 238, 0.68);
  box-shadow: 0 0 0 3px rgba(34, 211, 238, 0.1);
}

.empty-wrap {
  padding: 16px;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 9px;
}

.empty-state .pi {
  font-size: 1.35rem;
  color: var(--dim);
}

.error-state {
  border-color: rgba(239, 68, 68, 0.3);
  color: #fca5a5;
}

.error-state .pi {
  color: #fca5a5;
}

.book-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 14px 16px 18px;
}

.book-row {
  display: flex;
  align-items: center;
  gap: 13px;
  padding: 11px 13px;
  border: 1px solid rgba(125, 211, 252, 0.12);
  border-radius: 12px;
  background: rgba(8, 19, 33, 0.55);
  cursor: pointer;
  outline: none;
  transition: border-color 0.18s ease, background 0.18s ease, transform 0.18s ease;
}

.book-row:hover,
.book-row:focus-visible {
  border-color: rgba(34, 211, 238, 0.36);
  background: rgba(34, 211, 238, 0.07);
  transform: translateY(-1px);
}

.book-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  flex: none;
  border: 1px solid rgba(34, 211, 238, 0.16);
  border-radius: 11px;
  background: rgba(34, 211, 238, 0.06);
  color: var(--cyan);
  font-size: 1.05rem;
}

.book-row.is-dir .book-icon {
  border-color: rgba(245, 158, 11, 0.25);
  background: rgba(245, 158, 11, 0.07);
  color: #fbbf24;
}

.book-main {
  flex: 1;
  min-width: 0;
}

.book-name {
  color: var(--text);
  font-size: 13px;
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.book-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 12px;
  margin-top: 5px;
  color: var(--muted);
  font-family: var(--mono);
  font-size: 10px;
}

.book-meta .chip {
  padding: 2px 7px;
  font-size: 9px;
}

.book-actions {
  display: flex;
  align-items: center;
  gap: 7px;
  flex: none;
}

.book-open-hint {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding-left: 4px;
  color: var(--muted);
  font-size: 11px;
  font-weight: 700;
  white-space: nowrap;
  transition: color 0.18s ease;
}

.book-row:hover .book-open-hint {
  color: var(--cyan);
}

.reader-panel {
  overflow: hidden;
}

.reader-head {
  align-items: center;
  flex-wrap: wrap;
}

.reader-title {
  min-width: 0;
}

.reader-title h2 {
  max-width: min(65vw, 760px);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.reader-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 12px;
  margin-top: 8px;
  color: var(--muted);
  font-family: var(--mono);
  font-size: 10px;
}

.reader-body {
  padding: 12px;
}

.doc-frame {
  display: block;
  width: 100%;
  height: clamp(520px, calc(100vh - 310px), 980px);
  border: 1px solid rgba(125, 211, 252, 0.14);
  border-radius: 12px;
  background: #0a1626;
}

.image-viewer {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 420px;
  padding: 12px;
  border: 1px solid rgba(125, 211, 252, 0.14);
  border-radius: 12px;
  background: #0a1626;
}

.image-viewer img {
  max-width: 100%;
  max-height: calc(100vh - 340px);
  object-fit: contain;
  border-radius: 8px;
}

.reader-fallback {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  min-height: 360px;
  padding: 30px;
  border: 1px dashed rgba(125, 211, 252, 0.16);
  border-radius: 12px;
  color: var(--muted);
  text-align: center;
}

.reader-fallback .pi {
  color: var(--cyan);
  font-size: 2rem;
  opacity: 0.8;
}

.reader-fallback p {
  margin: 0;
  font-size: 12.5px;
}

.reader-fallback-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

@media (max-width: 760px) {
  .breadcrumb-group {
    width: 100%;
  }

  .search-box {
    flex: 1 1 100%;
    max-width: none;
  }

  .book-row {
    flex-wrap: wrap;
    align-items: flex-start;
  }

  .book-actions {
    width: 100%;
    justify-content: flex-end;
  }

  .book-open-hint {
    display: none;
  }

  .reader-title h2 {
    max-width: 100%;
  }

  .doc-frame {
    height: clamp(420px, 68vh, 720px);
  }
}
</style>
