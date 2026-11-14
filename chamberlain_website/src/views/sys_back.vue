<template>
  <div class="page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">SYSTEM · OVERVIEW</span>
        <h1 class="page-title">系统统计</h1>
        <p class="page-desc">服务器资源、网络与数据库运行状态的聚合视图。</p>
      </div>
      <div class="page-actions">
        <span class="status-pill status-ok"><span class="dot"></span>运行良好</span>
      </div>
    </header>

    <section class="panel health-hero">
      <div class="health-main">
        <div class="health-orb"><i class="pi pi-check"></i></div>
        <div>
          <span class="eyebrow">SYSTEM HEALTH</span>
          <h2>系统当前运行状态良好</h2>
          <p>磁盘、算力、内存与数据库连接均在正常阈值内，服务持续可用。</p>
        </div>
      </div>
      <div class="health-side">
        <span class="status-pill"><span class="dot"></span>ALL SYSTEMS NOMINAL</span>
        <small>SYSTEM SNAPSHOT</small>
      </div>
    </section>

    <div class="stat-grid">
      <article class="stat-card">
        <div class="stat-top">
          <span class="stat-icon"><i class="pi pi-folder"></i></span>
          <span class="stat-label">剩余磁盘空间</span>
        </div>
        <div class="stat-value">{{ diskRemain }}</div>
        <div class="stat-sub">可用存储容量</div>
      </article>

      <article class="stat-card">
        <div class="stat-top">
          <span class="stat-icon"><i class="pi pi-chart-bar"></i></span>
          <span class="stat-label">平均 CPU 使用率</span>
        </div>
        <div class="stat-value">{{ cpuUsage }}</div>
        <div class="meter"><span :style="{width: cpuPercent + '%'}"></span></div>
        <div class="stat-sub">近期平均占用</div>
      </article>

      <article class="stat-card">
        <div class="stat-top">
          <span class="stat-icon"><i class="pi pi-desktop"></i></span>
          <span class="stat-label">平均内存使用</span>
        </div>
        <div class="stat-value">{{ memUsed }}</div>
        <div class="stat-sub">常驻内存占用</div>
      </article>

      <article class="stat-card">
        <div class="stat-top">
          <span class="stat-icon"><i class="pi pi-globe"></i></span>
          <span class="stat-label">网络时延</span>
        </div>
        <div class="stat-value">{{ netDelay }}</div>
        <div class="stat-sub">服务链路连通性</div>
      </article>

      <article class="stat-card">
        <div class="stat-top">
          <span class="stat-icon"><i class="pi pi-check-circle"></i></span>
          <span class="stat-label">数据库状态</span>
        </div>
        <div class="stat-value">{{ dbStatus }}</div>
        <div class="stat-sub">主数据源可用性</div>
      </article>
    </div>

    <div class="health-detail-grid">
      <section class="panel">
        <div class="panel-head">
          <div>
            <span class="eyebrow">METRICS DETAIL</span>
            <h2>运行指标明细</h2>
          </div>
          <span class="panel-meta">5 CHECKS</span>
        </div>
        <div class="check-list">
          <div class="check-row">
            <span class="check-icon"><i class="pi pi-folder"></i></span>
            <div class="check-copy"><strong>磁盘空间</strong><small>剩余可用容量</small></div>
            <span class="badge badge-ok">正常</span>
            <span class="check-value mono">{{ diskRemain }}</span>
          </div>
          <div class="check-row">
            <span class="check-icon"><i class="pi pi-chart-bar"></i></span>
            <div class="check-copy"><strong>CPU 负载</strong><small>平均使用率</small></div>
            <span class="badge badge-ok">正常</span>
            <span class="check-value mono">{{ cpuUsage }}</span>
          </div>
          <div class="check-row">
            <span class="check-icon"><i class="pi pi-desktop"></i></span>
            <div class="check-copy"><strong>内存占用</strong><small>常驻内存使用</small></div>
            <span class="badge badge-ok">正常</span>
            <span class="check-value mono">{{ memUsed }}</span>
          </div>
          <div class="check-row">
            <span class="check-icon"><i class="pi pi-globe"></i></span>
            <div class="check-copy"><strong>网络链路</strong><small>服务连通性</small></div>
            <span class="badge badge-ok">正常</span>
            <span class="check-value mono">{{ netDelay }}</span>
          </div>
          <div class="check-row">
            <span class="check-icon"><i class="pi pi-check-circle"></i></span>
            <div class="check-copy"><strong>数据库连接</strong><small>主数据源可用性</small></div>
            <span class="badge badge-ok">正常</span>
            <span class="check-value mono">{{ dbStatus }}</span>
          </div>
        </div>
      </section>

      <section class="panel">
        <div class="panel-head">
          <div>
            <span class="eyebrow">SHORTCUTS</span>
            <h2>运维入口</h2>
          </div>
        </div>
        <div class="quick-list">
          <a href="#/sys_log" class="quick-link">
            <span class="quick-icon"><i class="pi pi-clock"></i></span>
            <span class="quick-copy"><strong>操作日志</strong><small>查看系统操作记录</small></span>
            <i class="pi pi-angle-right quick-arrow"></i>
          </a>
          <a href="#/user_mgmt" class="quick-link">
            <span class="quick-icon"><i class="pi pi-users"></i></span>
            <span class="quick-copy"><strong>用户管理</strong><small>维护账号与权限</small></span>
            <i class="pi pi-angle-right quick-arrow"></i>
          </a>
          <a href="#/notebook" class="quick-link">
            <span class="quick-icon"><i class="pi pi-briefcase"></i></span>
            <span class="quick-copy"><strong>工作台</strong><small>返回待办与便笺</small></span>
            <i class="pi pi-angle-right quick-arrow"></i>
          </a>
        </div>
      </section>
    </div>
  </div>
</template>

<script>
export default {
  name: "sys_back",
  data() {
    return {
      diskRemain: "100G",
      cpuUsage: "58%",
      memUsed: "2048M",
      netDelay: "正常",
      dbStatus: "正常"
    }
  },
  computed: {
    cpuPercent() {
      let value = parseInt(this.cpuUsage)
      if (isNaN(value)) {
        return 0
      }
      return Math.min(100, Math.max(0, value))
    }
  }
}
</script>

<style scoped>
.health-detail-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(280px, 0.65fr);
  gap: 16px;
  align-items: start;
}

.check-list {
  padding: 6px 18px 14px;
}

.check-row {
  display: grid;
  grid-template-columns: 32px minmax(0, 1fr) auto 74px;
  align-items: center;
  gap: 12px;
  padding: 13px 2px;
  border-bottom: 1px dashed rgba(125, 211, 252, 0.09);
}

.check-row:last-child {
  border-bottom: 0;
}

.check-icon {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: 1px solid rgba(34, 211, 238, 0.18);
  border-radius: 9px;
  background: rgba(34, 211, 238, 0.06);
  color: var(--cyan);
  font-size: 0.8rem;
}

.check-copy {
  min-width: 0;
}

.check-copy strong {
  display: block;
  color: #dceeff;
  font-size: 12.5px;
  font-weight: 700;
}

.check-copy small {
  display: block;
  margin-top: 2px;
  color: var(--dim);
  font-size: 10px;
}

.check-value {
  color: #cfe6f7;
  font-size: 12px;
  text-align: right;
  white-space: nowrap;
}

.quick-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 14px 16px;
}

.quick-link {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 11px 10px;
  border: 1px solid transparent;
  border-radius: 10px;
  color: var(--muted);
  transition: color 0.18s ease, background 0.18s ease, border-color 0.18s ease;
}

.quick-link:hover {
  color: var(--text);
  border-color: rgba(34, 211, 238, 0.2);
  background: rgba(34, 211, 238, 0.06);
}

.quick-icon {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  flex: none;
  border: 1px solid rgba(34, 211, 238, 0.18);
  border-radius: 9px;
  background: rgba(34, 211, 238, 0.06);
  color: var(--cyan);
  font-size: 0.8rem;
}

.quick-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1;
}

.quick-copy strong {
  color: #dceeff;
  font-size: 12px;
  font-weight: 700;
}

.quick-copy small {
  margin-top: 2px;
  color: var(--dim);
  font-size: 10px;
}

.quick-arrow {
  color: var(--dim);
  font-size: 0.65rem;
}

.quick-link:hover .quick-arrow {
  color: var(--cyan);
}

@media (max-width: 900px) {
  .health-detail-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 520px) {
  .check-row {
    grid-template-columns: 30px minmax(0, 1fr) auto;
    gap: 10px;
  }

  .check-value {
    display: none;
  }
}
</style>
