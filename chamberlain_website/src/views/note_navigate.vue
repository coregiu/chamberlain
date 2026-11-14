<template>
  <div class="workbench">
    <aside class="panel side-nav">
      <div class="side-head">
        <span class="eyebrow">WORKBENCH</span>
        <h2>工作台</h2>
      </div>

      <router-link :to="{name:'NoteBook'}" class="side-link" active-class="is-active">
        <span class="side-icon"><i class="pi pi-check-square"></i></span>
        <span class="side-copy">
          <strong>待办事务</strong>
          <small>TASKS</small>
        </span>
        <i class="pi pi-angle-right side-arrow"></i>
      </router-link>

      <router-link :to="{name:'NoteSummary'}" class="side-link" active-class="is-active">
        <span class="side-icon"><i class="pi pi-book"></i></span>
        <span class="side-copy">
          <strong>工作便笺</strong>
          <small>NOTES</small>
        </span>
        <i class="pi pi-angle-right side-arrow"></i>
      </router-link>

      <div class="side-foot">
        <span class="led status-ok"></span>
        <span>本地工作区 · 自动保存</span>
      </div>
    </aside>

    <div class="workbench-content">
      <router-view></router-view>
    </div>
  </div>
</template>

<script>
export default {
  name: "note-navigate",
}
</script>

<style scoped>
.workbench {
  display: grid;
  grid-template-columns: 232px minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}

.side-nav {
  position: sticky;
  top: 88px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 16px;
}

.side-head {
  padding: 2px 6px 12px;
  border-bottom: 1px solid rgba(125, 211, 252, 0.09);
  margin-bottom: 8px;
}

.side-head h2 {
  margin: 6px 0 0;
  font-size: 17px;
  letter-spacing: 0.03em;
}

.side-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  border: 1px solid transparent;
  border-radius: 10px;
  color: var(--muted);
  transition: color 0.18s ease, background 0.18s ease, border-color 0.18s ease;
}

.side-link:hover {
  color: var(--text);
  border-color: rgba(34, 211, 238, 0.18);
  background: rgba(34, 211, 238, 0.06);
}

.side-link.is-active {
  color: #a5f3fc;
  border-color: rgba(34, 211, 238, 0.28);
  background: rgba(34, 211, 238, 0.1);
}

.side-icon {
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

.side-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1;
}

.side-copy strong {
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.03em;
}

.side-copy small {
  margin-top: 1px;
  color: var(--dim);
  font-family: var(--mono);
  font-size: 8px;
  letter-spacing: 0.12em;
}

.side-link.is-active .side-copy small {
  color: rgba(165, 243, 252, 0.6);
}

.side-arrow {
  color: var(--dim);
  font-size: 0.65rem;
}

.side-link.is-active .side-arrow {
  color: var(--cyan);
}

.side-foot {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-top: 10px;
  padding: 11px 8px 2px;
  border-top: 1px dashed rgba(125, 211, 252, 0.12);
  color: var(--dim);
  font-size: 9px;
  letter-spacing: 0.03em;
}

.workbench-content {
  min-width: 0;
}

@media (max-width: 900px) {
  .workbench {
    grid-template-columns: 1fr;
  }

  .side-nav {
    position: static;
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    padding: 10px;
  }

  .side-head,
  .side-foot {
    display: none;
  }

  .side-link {
    padding: 9px 10px;
  }

  .side-arrow {
    display: none;
  }
}
</style>
