<template>
  <div class="page photo-page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">GALLERY · PHOTO LIBRARY</span>
        <h1 class="page-title">照片浏览</h1>
        <p class="page-desc">
          浏览 <span class="mono path-hint">/mnt/d/Photo</span> 中的照片与视频，支持缩略图、列表详情及大图查看。
        </p>
      </div>
      <div class="page-actions">
        <div class="view-toggle" role="group" aria-label="查看方式">
          <button type="button" :class="{'is-active': viewMode === 'grid'}" @click="viewMode = 'grid'">
            <i class="pi pi-th-large"></i><span>缩略图</span>
          </button>
          <button type="button" :class="{'is-active': viewMode === 'list'}" @click="viewMode = 'list'">
            <i class="pi pi-list"></i><span>列表详情</span>
          </button>
        </div>
        <Button label="刷新" icon="pi pi-refresh" class="p-button-secondary"
                :disabled="loading" @click="refresh"/>
      </div>
    </header>

    <section class="panel gallery-panel">
      <div class="panel-head gallery-head">
        <div>
          <span class="eyebrow">PHOTO ARCHIVE</span>
          <h2>{{ currentDirectory }}</h2>
        </div>
        <span class="panel-meta">
          <span class="led" :class="error ? 'status-error' : 'status-ok'"></span>
          <template v-if="breadcrumbs.length > 1">{{ listing.dirCount }} 个子目录 · </template>
          {{ listing.imageCount }} 张照片 · {{ listing.videoCount }} 个视频
        </span>
      </div>

      <div class="gallery-toolbar">
        <div class="breadcrumb-group">
          <Button v-if="canGoUp" label="上级" icon="pi pi-arrow-left"
                  class="p-button-secondary p-button-sm" @click="goUp"/>
          <nav class="breadcrumbs" aria-label="照片目录路径">
            <template v-for="(crumb, index) in breadcrumbs" :key="crumb.path || 'root'">
              <button type="button" class="crumb"
                      :class="{'is-current': index === breadcrumbs.length - 1}"
                      :disabled="index === breadcrumbs.length - 1"
                      @click="goBreadcrumb(crumb)">{{ crumb.name }}</button>
              <i v-if="index < breadcrumbs.length - 1" class="pi pi-angle-right crumb-sep"></i>
            </template>
          </nav>
        </div>
        <div class="toolbar-filters">
          <div class="kind-tabs" role="tablist" aria-label="媒体类型">
            <button type="button" :class="{'is-active': kind === 'all'}" @click="changeKind('all')">
              <i class="pi pi-th-large"></i><span>全部</span><em>{{ totalMediaCount }}</em>
            </button>
            <button type="button" :class="{'is-active': kind === 'image'}" @click="changeKind('image')">
              <i class="pi pi-image"></i><span>照片</span><em>{{ listing.imageCount }}</em>
            </button>
            <button type="button" :class="{'is-active': kind === 'video'}" @click="changeKind('video')">
              <i class="pi pi-video"></i><span>视频</span><em>{{ listing.videoCount }}</em>
            </button>
          </div>
          <div class="search-box">
            <i class="pi pi-search"></i>
            <input v-model="keyword" type="search" placeholder="搜索当前目录..."
                   aria-label="搜索当前目录" @input="onSearchInput"/>
          </div>
        </div>
      </div>

      <div v-if="loading" class="empty-wrap">
        <div class="empty-state">
          <i class="pi pi-spin pi-spinner"></i>
          <span>正在加载照片目录...</span>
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
      <div v-else-if="entries.length === 0" class="empty-wrap">
        <div class="empty-state">
          <i class="pi pi-images"></i>
          <span>{{ keyword ? "没有匹配的照片或目录" : "这个目录里还没有照片" }}</span>
        </div>
      </div>

      <div v-else-if="viewMode === 'grid'" class="photo-grid">
        <div v-for="entry in entries" :key="entry.path"
             class="photo-card" :class="{'is-dir': entry.isDir, 'is-video': entry.kind === 'video'}"
             role="button" tabindex="0"
             @click="openEntry(entry)"
             @keydown.enter.prevent="openEntry(entry)"
             @keydown.space.prevent="openEntry(entry)">
          <div class="thumb-wrap">
            <img v-if="hasThumb(entry)" class="thumb-img" :src="thumbUrl(entry)"
                 :alt="entry.name" loading="lazy" decoding="async"
                 @error="onThumbError(entry)"/>
            <div v-else class="thumb-placeholder" :class="{'folder-placeholder': entry.isDir}">
              <i :class="entryIcon(entry)"></i>
            </div>
            <span class="thumb-badge" v-if="entry.isDir">{{ entry.mediaCount || 0 }} 项</span>
            <span class="thumb-badge" v-else>{{ (entry.extension || entry.kind).toUpperCase() }}</span>
            <a v-if="!entry.isDir" class="thumb-download" :href="downloadUrl(entry)"
               :title="'下载 ' + entry.name" @click.stop>
              <i class="pi pi-download"></i>
            </a>
            <span v-if="entry.kind === 'video'" class="play-mark"><i class="pi pi-play"></i></span>
          </div>
          <div class="photo-card-body">
            <div class="photo-card-name" :title="entry.name">{{ entry.name }}</div>
            <div class="photo-card-meta">
              <template v-if="entry.isDir"><span>文件夹</span></template>
              <template v-else-if="entry.width && entry.height">
                <span>{{ entry.width }} × {{ entry.height }}</span>
              </template>
              <template v-else><span>{{ entry.kind === 'video' ? '视频' : formatSize(entry.size) }}</span></template>
              <span>{{ formatDate(entry.modTime) }}</span>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="photo-list">
        <div class="photo-list-head">
          <span>名称</span><span>类型</span><span>尺寸 / 大小</span><span>修改时间</span><span>操作</span>
        </div>
        <div v-for="entry in entries" :key="entry.path"
             class="photo-list-row" :class="{'is-dir': entry.isDir}"
             role="button" tabindex="0"
             @click="openEntry(entry)"
             @keydown.enter.prevent="openEntry(entry)"
             @keydown.space.prevent="openEntry(entry)">
          <div class="list-name-cell">
            <div class="list-thumb">
              <img v-if="hasThumb(entry)" :src="thumbUrl(entry)" :alt="entry.name"
                   loading="lazy" decoding="async" @error="onThumbError(entry)"/>
              <i v-else :class="entryIcon(entry)"></i>
            </div>
            <div class="list-name-copy">
              <span class="list-name" :title="entry.name">{{ entry.name }}</span>
              <span class="list-path">
                {{ entry.isDir ? "文件夹" :
                  (entry.width && entry.height ? entry.width + " × " + entry.height + " px" : formatSize(entry.size)) }}
              </span>
            </div>
          </div>
          <div class="list-cell"><span class="chip">{{ entry.isDir ? "目录" : entryTypeLabel(entry) }}</span></div>
          <div class="list-cell mono">{{ entry.isDir ? ((entry.mediaCount || 0) + " 项媒体") : formatSize(entry.size) }}</div>
          <div class="list-cell mono">{{ formatTime(entry.modTime) }}</div>
          <div class="list-actions">
            <a v-if="!entry.isDir" class="p-button p-button-secondary p-button-sm" :href="originalUrl(entry)"
               target="_blank" rel="noopener" @click.stop>
              <i class="pi pi-external-link"></i><span>原图</span>
            </a>
            <a v-if="!entry.isDir" class="p-button p-button-text p-button-sm"
               :href="downloadUrl(entry)" :title="'下载 ' + entry.name" @click.stop>
              <i class="pi pi-download"></i>
            </a>
            <span class="list-enter"><i class="pi pi-angle-right"></i></span>
          </div>
        </div>
      </div>

      <div v-if="!loading && !error && listing.total > 0" class="gallery-foot">
        <span class="foot-info">共 {{ listing.total }} 项</span>
        <div v-if="listing.totalPages > 1" class="page-controls">
          <Button label="上一页" icon="pi pi-angle-left" class="p-button-secondary p-button-sm"
                  :disabled="page <= 1" @click="changePage(page - 1)"/>
          <span class="page-info">第 <strong>{{ page }}</strong> / {{ listing.totalPages }} 页</span>
          <Button label="下一页" icon="pi pi-angle-right" iconPos="right"
                  class="p-button-secondary p-button-sm"
                  :disabled="page >= listing.totalPages" @click="changePage(page + 1)"/>
        </div>
      </div>
    </section>

    <Teleport to="body">
      <div v-if="selectedEntry" class="lightbox-backdrop" @click.self="closeLightbox">
        <div class="lightbox" role="dialog" aria-modal="true" :aria-label="selectedEntry.name">
          <header class="lightbox-top">
            <div class="lightbox-title">
              <span class="eyebrow">PHOTO VIEWER</span>
              <h3 :title="selectedEntry.name">{{ selectedEntry.name }}</h3>
              <span class="lightbox-counter">
                {{ lightboxPosition }}<template v-if="listing.totalPages > 1"> · 第 {{ page }} / {{ listing.totalPages }} 页</template>
              </span>
            </div>
            <div class="lightbox-actions">
              <Button :label="lightboxDetails ? '隐藏详情' : '详情'" icon="pi pi-info-circle"
                      class="p-button-secondary p-button-sm" @click="lightboxDetails = !lightboxDetails"/>
              <a class="p-button p-button-secondary p-button-sm" :href="originalUrl(selectedEntry)"
                 target="_blank" rel="noopener">
                <i class="pi pi-external-link"></i><span>原图</span>
              </a>
              <a class="p-button p-button-sm" :href="downloadUrl(selectedEntry)">
                <i class="pi pi-download"></i><span>下载</span>
              </a>
              <Button icon="pi pi-times" class="p-button-text p-button-sm"
                      aria-label="关闭大图" @click="closeLightbox"/>
            </div>
          </header>
          <div class="lightbox-content" :class="{'with-details': lightboxDetails}">
            <div class="lightbox-stage" @wheel.prevent="onZoomWheel" @dblclick="toggleZoom">
              <img v-if="selectedEntry.kind === 'image'" :key="selectedEntry.path"
                   class="lightbox-image" :class="{'is-zoomed': zoom > 1, 'is-dragging': dragging}"
                   :src="originalUrl(selectedEntry)" :alt="selectedEntry.name"
                   :style="{transform: 'translate(' + panX + 'px, ' + panY + 'px) scale(' + zoom + ')'}"
                   draggable="false" @mousedown.prevent="startPan"/>
              <video v-else-if="isPlayableVideo(selectedEntry)" :key="selectedEntry.path"
                     class="lightbox-video" :src="originalUrl(selectedEntry)"
                     controls autoplay playsinline @dblclick.stop></video>
              <div v-else class="lightbox-fallback">
                <i class="pi pi-video"></i>
                <p>该视频格式暂不支持在浏览器中直接播放，请下载后查看。</p>
                <a class="p-button" :href="downloadUrl(selectedEntry)">
                  <i class="pi pi-download"></i><span>下载视频</span>
                </a>
              </div>
              <div class="lightbox-nav lightbox-nav-left">
                <Button icon="pi pi-angle-left" class="p-button-secondary" aria-label="上一张"
                        :disabled="atFirstPhoto" @click.stop="stepPhoto(-1)"/>
              </div>
              <div class="lightbox-nav lightbox-nav-right">
                <Button icon="pi pi-angle-right" class="p-button-secondary" aria-label="下一张"
                        :disabled="atLastPhoto" @click.stop="stepPhoto(1)"/>
              </div>
              <div v-if="selectedEntry.kind === 'image'" class="lightbox-zoom" @click.stop @dblclick.stop>
                <Button icon="pi pi-search-minus" class="p-button-secondary p-button-sm"
                        aria-label="缩小" :disabled="zoom <= 1" @click="changeZoom(-0.25)"/>
                <span class="zoom-label">{{ Math.round(zoom * 100) }}%</span>
                <Button icon="pi pi-search-plus" class="p-button-secondary p-button-sm"
                        aria-label="放大" :disabled="zoom >= 4" @click="changeZoom(0.25)"/>
                <Button label="适应窗口" class="p-button-secondary p-button-sm"
                        :disabled="zoom === 1 && panX === 0 && panY === 0" @click="resetZoom"/>
              </div>
            </div>
            <aside v-if="lightboxDetails" class="lightbox-details">
              <span class="eyebrow">DETAILS</span>
              <h4>照片详情</h4>
              <dl class="detail-list">
                <dt>文件名</dt>
                <dd>{{ selectedEntry.name }}</dd>
                <dt>路径</dt>
                <dd class="mono">/mnt/d/Photo/{{ selectedEntry.path }}</dd>
                <dt>类型</dt>
                <dd>{{ entryTypeLabel(selectedEntry) }}</dd>
                <template v-if="selectedEntry.width && selectedEntry.height">
                  <dt>尺寸</dt>
                  <dd>{{ selectedEntry.width }} × {{ selectedEntry.height }} px</dd>
                </template>
                <dt>大小</dt>
                <dd>{{ formatSize(selectedEntry.size) }}</dd>
                <dt>修改时间</dt>
                <dd>{{ formatTime(selectedEntry.modTime) }}</dd>
              </dl>
              <div class="detail-actions">
                <a class="p-button p-button-sm" :href="downloadUrl(selectedEntry)">
                  <i class="pi pi-download"></i><span>下载原文件</span>
                </a>
                <a class="p-button p-button-secondary p-button-sm" :href="originalUrl(selectedEntry)"
                   target="_blank" rel="noopener">
                  <i class="pi pi-external-link"></i><span>新窗口打开</span>
                </a>
              </div>
            </aside>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script>
import {listPhotos, photoThumbnailUrl, photoFileUrl} from "../api/photos"

const PAGE_SIZE = 60
const PLAYABLE_VIDEO_EXTENSIONS = ["mp4", "m4v", "webm", "mov"]

function emptyListing() {
  return {
    path: "",
    breadcrumbs: [],
    page: 1,
    pageSize: PAGE_SIZE,
    total: 0,
    totalPages: 0,
    kind: "all",
    dirCount: 0,
    imageCount: 0,
    videoCount: 0,
    entries: []
  }
}

export default {
  name: "PhotoBrowser",
  data() {
    return {
      loading: true,
      error: "",
      listing: emptyListing(),
      currentPath: "",
      page: 1,
      kind: "all",
      keyword: "",
      searchTimer: null,
      viewMode: "grid",
      lightboxIndex: -1,
      lightboxDetails: true,
      zoom: 1,
      panX: 0,
      panY: 0,
      dragging: false,
      dragStartX: 0,
      dragStartY: 0,
      panStartX: 0,
      panStartY: 0,
      requestSeq: 0
    }
  },
  computed: {
    entries() {
      return this.listing.entries || []
    },
    breadcrumbs() {
      return this.listing.breadcrumbs || []
    },
    canGoUp() {
      return this.breadcrumbs.length > 1
    },
    currentDirectory() {
      if (this.breadcrumbs.length === 0) {
        return "照片浏览"
      }
      return this.breadcrumbs[this.breadcrumbs.length - 1].name
    },
    mediaEntries() {
      return this.entries.filter(entry => !entry.isDir)
    },
    selectedEntry() {
      if (this.lightboxIndex < 0 || this.lightboxIndex >= this.mediaEntries.length) {
        return null
      }
      return this.mediaEntries[this.lightboxIndex]
    },
    lightboxPosition() {
      if (!this.selectedEntry) {
        return ""
      }
      return (this.lightboxIndex + 1) + " / " + this.mediaEntries.length
    },
    atFirstPhoto() {
      return this.page <= 1 && this.lightboxIndex <= 0
    },
    atLastPhoto() {
      if (!this.selectedEntry) {
        return true
      }
      return this.page >= Math.max(1, this.listing.totalPages) &&
        this.lightboxIndex >= this.mediaEntries.length - 1
    },
    totalMediaCount() {
      return (this.listing.imageCount || 0) + (this.listing.videoCount || 0)
    }
  },
  watch: {
    selectedEntry(value) {
      document.body.style.overflow = value ? "hidden" : ""
    }
  },
  mounted() {
    this.loadListing()
    window.addEventListener("keydown", this.handleKeydown)
  },
  beforeUnmount() {
    document.body.style.overflow = ""
    window.removeEventListener("keydown", this.handleKeydown)
    this.stopPan()
    if (this.searchTimer) {
      clearTimeout(this.searchTimer)
    }
  },
  methods: {
    async loadListing() {
      let seq = ++this.requestSeq
      this.loading = true
      this.error = ""
      try {
        let result = await listPhotos(this.currentPath, this.page, PAGE_SIZE, this.kind, this.keyword)
        if (seq !== this.requestSeq) {
          return
        }
        this.listing = result
        this.page = result.page || 1
      } catch (err) {
        if (seq !== this.requestSeq) {
          return
        }
        let message = err && err.message ? err.message : "无法读取照片目录"
        if (message.indexOf("not found") !== -1) {
          message = "照片目录不存在或尚未挂载，请检查 /mnt/d/Photo 目录。"
        } else if (message.indexOf("invalid photo path") !== -1) {
          message = "照片路径无效。"
        } else if (message.indexOf("Failed to fetch") !== -1 || message.indexOf("NetworkError") !== -1) {
          message = "无法连接照片服务，请确认后端服务已启动。"
        }
        this.listing = {
          ...emptyListing(),
          path: this.currentPath,
          kind: this.kind,
          breadcrumbs: this.fallbackBreadcrumbs()
        }
        this.error = message
      } finally {
        if (seq === this.requestSeq) {
          this.loading = false
        }
      }
    },
    fallbackBreadcrumbs() {
      let crumbs = [{name: "照片浏览", path: ""}]
      let accumulated = ""
      ;(this.currentPath || "").split("/").filter(Boolean).forEach(segment => {
        accumulated = accumulated ? accumulated + "/" + segment : segment
        crumbs.push({name: segment, path: accumulated})
      })
      return crumbs
    },
    refresh() {
      this.loadListing()
    },
    loadDirectory(path) {
      this.currentPath = path || ""
      this.page = 1
      this.keyword = ""
      this.lightboxIndex = -1
      this.resetZoom()
      if (this.searchTimer) {
        clearTimeout(this.searchTimer)
        this.searchTimer = null
      }
      this.loadListing()
    },
    goBreadcrumb(crumb) {
      if (crumb.path === this.currentPath) {
        return
      }
      this.loadDirectory(crumb.path)
    },
    goUp() {
      if (!this.canGoUp) {
        return
      }
      this.loadDirectory(this.breadcrumbs[this.breadcrumbs.length - 2].path)
    },
    changeKind(kind) {
      if (this.kind === kind) {
        return
      }
      this.kind = kind
      this.page = 1
      this.lightboxIndex = -1
      this.loadListing()
    },
    changePage(newPage) {
      if (this.loading || newPage < 1 || newPage > this.listing.totalPages) {
        return
      }
      this.page = newPage
      this.lightboxIndex = -1
      this.loadListing()
    },
    onSearchInput() {
      if (this.searchTimer) {
        clearTimeout(this.searchTimer)
      }
      this.searchTimer = setTimeout(() => {
        this.searchTimer = null
        this.page = 1
        this.lightboxIndex = -1
        this.loadListing()
      }, 350)
    },
    openEntry(entry) {
      if (entry.isDir) {
        this.loadDirectory(entry.path)
        return
      }
      let index = this.mediaEntries.findIndex(item => item.path === entry.path)
      if (index >= 0) {
        this.openLightbox(index)
      }
    },
    openLightbox(index) {
      this.lightboxIndex = index
      this.resetZoom()
    },
    closeLightbox() {
      this.lightboxIndex = -1
      this.resetZoom()
    },
    async stepPhoto(delta) {
      if (!this.selectedEntry) {
        return
      }
      let nextIndex = this.lightboxIndex + delta
      if (nextIndex >= 0 && nextIndex < this.mediaEntries.length) {
        this.lightboxIndex = nextIndex
        this.resetZoom()
        return
      }
      if (delta > 0 && this.page < this.listing.totalPages) {
        this.page = this.page + 1
        this.lightboxIndex = -1
        await this.loadListing()
        if (this.mediaEntries.length > 0) {
          this.lightboxIndex = 0
          this.resetZoom()
        }
      } else if (delta < 0 && this.page > 1) {
        this.page = this.page - 1
        this.lightboxIndex = -1
        await this.loadListing()
        if (this.mediaEntries.length > 0) {
          this.lightboxIndex = this.mediaEntries.length - 1
          this.resetZoom()
        }
      }
    },
    handleKeydown(event) {
      if (!this.selectedEntry) {
        return
      }
      if (event.key === "Escape") {
        event.preventDefault()
        this.closeLightbox()
      } else if (event.key === "ArrowLeft") {
        event.preventDefault()
        this.stepPhoto(-1)
      } else if (event.key === "ArrowRight") {
        event.preventDefault()
        this.stepPhoto(1)
      } else if (event.key === "+" || event.key === "=") {
        event.preventDefault()
        this.changeZoom(0.25)
      } else if (event.key === "-") {
        event.preventDefault()
        this.changeZoom(-0.25)
      } else if (event.key === "0") {
        event.preventDefault()
        this.resetZoom()
      }
    },
    resetZoom() {
      this.zoom = 1
      this.panX = 0
      this.panY = 0
      this.stopPan()
    },
    changeZoom(delta) {
      let nextZoom = Math.round((this.zoom + delta) * 100) / 100
      if (nextZoom < 1) {
        nextZoom = 1
      }
      if (nextZoom > 4) {
        nextZoom = 4
      }
      this.zoom = nextZoom
      if (nextZoom === 1) {
        this.panX = 0
        this.panY = 0
      }
    },
    onZoomWheel(event) {
      if (!this.selectedEntry || this.selectedEntry.kind !== "image") {
        return
      }
      this.changeZoom(event.deltaY < 0 ? 0.25 : -0.25)
    },
    toggleZoom() {
      if (!this.selectedEntry || this.selectedEntry.kind !== "image") {
        return
      }
      if (this.zoom > 1) {
        this.resetZoom()
      } else {
        this.zoom = 2
      }
    },
    startPan(event) {
      if (this.zoom <= 1 || !this.selectedEntry || this.selectedEntry.kind !== "image") {
        return
      }
      this.dragging = true
      this.dragStartX = event.clientX
      this.dragStartY = event.clientY
      this.panStartX = this.panX
      this.panStartY = this.panY
      window.addEventListener("mousemove", this.onPanMove)
      window.addEventListener("mouseup", this.stopPan)
    },
    onPanMove(event) {
      if (!this.dragging) {
        return
      }
      this.panX = this.panStartX + event.clientX - this.dragStartX
      this.panY = this.panStartY + event.clientY - this.dragStartY
    },
    stopPan() {
      if (!this.dragging) {
        return
      }
      this.dragging = false
      window.removeEventListener("mousemove", this.onPanMove)
      window.removeEventListener("mouseup", this.stopPan)
    },
    hasThumb(entry) {
      if (entry.thumbError) {
        return false
      }
      if (entry.isDir) {
        return !!entry.coverPath
      }
      return entry.kind === "image"
    },
    thumbUrl(entry) {
      let path = entry.isDir ? entry.coverPath : entry.path
      return path ? photoThumbnailUrl(path, 360) : ""
    },
    originalUrl(entry) {
      return photoFileUrl(entry.path)
    },
    downloadUrl(entry) {
      return photoFileUrl(entry.path, true)
    },
    onThumbError(entry) {
      entry.thumbError = true
    },
    entryIcon(entry) {
      if (entry.isDir) {
        return "pi pi-folder"
      }
      if (entry.kind === "video") {
        return "pi pi-video"
      }
      return "pi pi-image"
    },
    entryTypeLabel(entry) {
      if (entry.isDir) {
        return "文件夹"
      }
      let extension = (entry.extension || "").toUpperCase()
      if (entry.kind === "video") {
        return extension ? extension + " 视频" : "视频"
      }
      return extension ? extension + " 图片" : "图片"
    },
    isPlayableVideo(entry) {
      return PLAYABLE_VIDEO_EXTENSIONS.indexOf((entry.extension || "").toLowerCase()) !== -1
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
    formatDate(time) {
      if (!time) {
        return ""
      }
      let date = new Date(time)
      if (isNaN(date.getTime())) {
        return ""
      }
      let pad = value => String(value).padStart(2, "0")
      return date.getFullYear() + "-" + pad(date.getMonth() + 1) + "-" + pad(date.getDate())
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
      return this.formatDate(time) + " " + pad(date.getHours()) + ":" + pad(date.getMinutes())
    }
  }
}
</script>

<style scoped>
.path-hint {
  color: var(--cyan);
  font-size: 11px;
}

.view-toggle {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(15, 30, 48, 0.55);
}

.view-toggle button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 10px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--muted);
  font-family: var(--sans);
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
  transition: color 0.18s ease, background 0.18s ease;
}

.view-toggle button:hover {
  color: var(--text);
}

.view-toggle button.is-active {
  color: #a5f3fc;
  background: rgba(34, 211, 238, 0.12);
}

.gallery-head {
  flex-wrap: wrap;
}

.gallery-toolbar {
  padding: 14px 20px;
  border-bottom: 1px solid rgba(125, 211, 252, 0.09);
}

.breadcrumb-group {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px;
  min-width: 0;
  margin-bottom: 10px;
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

.toolbar-filters {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
}

.kind-tabs {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid rgba(125, 211, 252, 0.16);
  border-radius: 10px;
  background: rgba(4, 12, 22, 0.55);
}

.kind-tabs button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 9px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--muted);
  font-family: var(--sans);
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.18s ease, background 0.18s ease;
}

.kind-tabs button:hover {
  color: var(--text);
}

.kind-tabs button.is-active {
  color: #a5f3fc;
  background: rgba(34, 211, 238, 0.12);
}

.kind-tabs button em {
  font-style: normal;
  color: var(--dim);
  font-family: var(--mono);
  font-size: 9px;
}

.kind-tabs button.is-active em {
  color: rgba(165, 243, 252, 0.7);
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
  flex: 0 1 260px;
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

.photo-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
  gap: 12px;
  padding: 16px;
}

.photo-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid rgba(125, 211, 252, 0.12);
  border-radius: 12px;
  background: rgba(8, 19, 33, 0.55);
  cursor: pointer;
  outline: none;
  transition: border-color 0.18s ease, transform 0.18s ease, box-shadow 0.18s ease, background 0.18s ease;
}

.photo-card:hover,
.photo-card:focus-visible {
  border-color: rgba(34, 211, 238, 0.4);
  background: rgba(34, 211, 238, 0.05);
  box-shadow: 0 12px 28px rgba(0, 0, 0, 0.35);
  transform: translateY(-2px);
}

.thumb-wrap {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  aspect-ratio: 4 / 3;
  overflow: hidden;
  background:
    radial-gradient(circle at 50% 42%, rgba(34, 211, 238, 0.09), transparent 65%),
    rgba(4, 12, 22, 0.7);
}

.thumb-img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.photo-card:hover .thumb-img {
  transform: scale(1.04);
}

.thumb-placeholder {
  display: grid;
  place-items: center;
  width: 100%;
  height: 100%;
  color: var(--cyan);
  font-size: 2rem;
  opacity: 0.85;
}

.folder-placeholder {
  color: #fbbf24;
}

.thumb-badge {
  position: absolute;
  top: 8px;
  left: 8px;
  padding: 2px 7px;
  border: 1px solid rgba(125, 211, 252, 0.2);
  border-radius: 6px;
  background: rgba(4, 12, 22, 0.78);
  color: #cfe6f5;
  font-family: var(--mono);
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 0.05em;
}

.thumb-download {
  position: absolute;
  top: 8px;
  right: 8px;
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  border: 1px solid rgba(125, 211, 252, 0.22);
  border-radius: 8px;
  background: rgba(4, 12, 22, 0.78);
  color: #cfe6f5;
  font-size: 0.72rem;
  opacity: 0;
  transition: opacity 0.18s ease, color 0.18s ease, border-color 0.18s ease;
}

.photo-card:hover .thumb-download,
.photo-card:focus-within .thumb-download {
  opacity: 1;
}

.thumb-download:hover {
  color: var(--cyan);
  border-color: rgba(34, 211, 238, 0.5);
}

.play-mark {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  pointer-events: none;
}

.play-mark i {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border: 1px solid rgba(34, 211, 238, 0.4);
  border-radius: 50%;
  background: rgba(4, 12, 22, 0.72);
  color: #a5f3fc;
  font-size: 1rem;
}

.photo-card-body {
  min-width: 0;
  padding: 9px 11px 10px;
}

.photo-card-name {
  overflow: hidden;
  color: var(--text);
  font-size: 11.5px;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.photo-card-meta {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  margin-top: 4px;
  color: var(--muted);
  font-family: var(--mono);
  font-size: 9px;
}

.photo-card-meta span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.photo-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px 16px 18px;
}

.photo-list-head,
.photo-list-row {
  display: grid;
  grid-template-columns: minmax(0, 2.4fr) minmax(90px, 0.8fr) minmax(110px, 0.9fr) minmax(130px, 1fr) 140px;
  align-items: center;
  gap: 12px;
}

.photo-list-head {
  padding: 0 12px 6px;
  color: var(--dim);
  font-family: var(--mono);
  font-size: 9px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.photo-list-row {
  padding: 9px 12px;
  border: 1px solid rgba(125, 211, 252, 0.1);
  border-radius: 11px;
  background: rgba(8, 19, 33, 0.45);
  cursor: pointer;
  outline: none;
  transition: border-color 0.18s ease, background 0.18s ease;
}

.photo-list-row:hover,
.photo-list-row:focus-visible {
  border-color: rgba(34, 211, 238, 0.32);
  background: rgba(34, 211, 238, 0.06);
}

.list-name-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.list-thumb {
  display: grid;
  place-items: center;
  width: 56px;
  height: 42px;
  flex: none;
  overflow: hidden;
  border: 1px solid rgba(125, 211, 252, 0.14);
  border-radius: 7px;
  background: rgba(4, 12, 22, 0.7);
  color: var(--cyan);
}

.list-thumb img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.list-name-copy {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.list-name {
  overflow: hidden;
  color: var(--text);
  font-size: 12px;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.list-path {
  overflow: hidden;
  color: var(--muted);
  font-family: var(--mono);
  font-size: 9px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.list-cell {
  overflow: hidden;
  color: var(--muted);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.list-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
}

.list-enter {
  color: var(--dim);
  font-size: 0.7rem;
}

.gallery-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
  padding: 12px 20px 16px;
  border-top: 1px solid rgba(125, 211, 252, 0.08);
  color: var(--muted);
  font-size: 11px;
}

.foot-info {
  font-family: var(--mono);
  font-size: 10px;
}

.page-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.page-info {
  font-size: 11px;
}

.page-info strong {
  color: var(--cyan);
  font-family: var(--mono);
}

.lightbox-backdrop {
  position: fixed;
  inset: 0;
  z-index: 120;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 18px;
  background: rgba(2, 6, 14, 0.88);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
}

.lightbox {
  display: flex;
  flex-direction: column;
  width: min(1480px, 96vw);
  height: min(920px, 92vh);
  overflow: hidden;
  border: 1px solid rgba(34, 211, 238, 0.28);
  border-radius: 16px;
  background: linear-gradient(180deg, rgba(10, 22, 38, 0.98), rgba(4, 9, 18, 0.98));
  box-shadow: 0 40px 100px rgba(0, 0, 0, 0.7);
}

.lightbox-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
  padding: 12px 16px;
  border-bottom: 1px solid rgba(125, 211, 252, 0.12);
}

.lightbox-title {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
  min-width: 0;
}

.lightbox-title .eyebrow {
  flex: none;
}

.lightbox-title h3 {
  min-width: 0;
  margin: 0;
  overflow: hidden;
  color: var(--text);
  font-size: 14px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.lightbox-counter {
  color: var(--muted);
  font-family: var(--mono);
  font-size: 10px;
  white-space: nowrap;
}

.lightbox-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
}

.lightbox-content {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
}

.lightbox-content.with-details {
  grid-template-columns: minmax(0, 1fr) 290px;
}

.lightbox-stage {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 0;
  overflow: hidden;
  background:
    radial-gradient(circle at 50% 45%, rgba(34, 211, 238, 0.08), transparent 60%),
    #030711;
}

.lightbox-image {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  transform-origin: center center;
  transition: transform 0.18s ease;
  user-select: none;
}

.lightbox-image.is-zoomed {
  cursor: grab;
}

.lightbox-image.is-dragging {
  cursor: grabbing;
  transition: none;
}

.lightbox-video {
  max-width: 100%;
  max-height: 100%;
  background: #000;
  outline: none;
}

.lightbox-fallback {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 30px;
  color: var(--muted);
  text-align: center;
}

.lightbox-fallback .pi {
  color: var(--cyan);
  font-size: 2.4rem;
  opacity: 0.8;
}

.lightbox-nav {
  position: absolute;
  top: 50%;
  z-index: 2;
  transform: translateY(-50%);
}

.lightbox-nav-left {
  left: 12px;
}

.lightbox-nav-right {
  right: 12px;
}

.lightbox-nav .p-button {
  width: 40px;
  min-width: 40px;
  height: 40px;
  padding: 0;
  opacity: 0.85;
}

.lightbox-zoom {
  position: absolute;
  left: 50%;
  bottom: 14px;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px;
  border: 1px solid rgba(125, 211, 252, 0.18);
  border-radius: 10px;
  background: rgba(4, 12, 22, 0.82);
  backdrop-filter: blur(8px);
  transform: translateX(-50%);
}

.zoom-label {
  min-width: 44px;
  color: var(--muted);
  font-family: var(--mono);
  font-size: 10px;
  text-align: center;
}

.lightbox-details {
  padding: 16px;
  overflow: auto;
  border-left: 1px solid rgba(125, 211, 252, 0.12);
  background: rgba(5, 12, 22, 0.5);
}

.lightbox-details h4 {
  margin: 5px 0 14px;
  color: var(--text);
  font-size: 14px;
}

.detail-list {
  display: grid;
  gap: 10px;
  margin: 0;
}

.detail-list dt {
  color: var(--dim);
  font-family: var(--mono);
  font-size: 9px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.detail-list dd {
  margin: 3px 0 0;
  color: #c9dcec;
  font-size: 11.5px;
  line-height: 1.55;
  word-break: break-word;
}

.detail-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 18px;
}

.detail-actions .p-button {
  width: 100%;
}

@media (max-width: 960px) {
  .photo-list-head {
    display: none;
  }

  .photo-list-row {
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 8px;
  }

  .photo-list-row .list-cell {
    display: none;
  }

  .lightbox-content.with-details {
    grid-template-columns: 1fr;
    grid-template-rows: minmax(0, 1fr) auto;
  }

  .lightbox-details {
    max-height: 38%;
    border-top: 1px solid rgba(125, 211, 252, 0.12);
    border-left: 0;
  }
}

@media (max-width: 760px) {
  .gallery-toolbar {
    padding: 12px 14px;
  }

  .toolbar-filters {
    width: 100%;
  }

  .search-box {
    flex: 1 1 100%;
    max-width: none;
  }

  .photo-grid {
    grid-template-columns: repeat(auto-fill, minmax(145px, 1fr));
    gap: 9px;
    padding: 12px;
  }

  .gallery-foot {
    padding: 12px 14px 14px;
  }

  .lightbox-backdrop {
    padding: 0;
  }

  .lightbox {
    width: 100vw;
    height: 100vh;
    border: 0;
    border-radius: 0;
  }

  .lightbox-top {
    padding: 10px 12px;
  }

  .lightbox-title .eyebrow {
    display: none;
  }

  .view-toggle button span {
    display: none;
  }
}
</style>
