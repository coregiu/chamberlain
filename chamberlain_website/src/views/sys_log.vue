<template>
  <div class="page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">SYSTEM · AUDIT</span>
        <h1 class="page-title">操作日志</h1>
        <p class="page-desc">追踪系统内的登录、变更与删除操作，支持按操作人与功能检索。</p>
      </div>
      <div class="page-actions">
        <Button label="批量删除" icon="pi pi-trash" class="p-button-danger" @click="openDeleteSyslogDialog"/>
      </div>
    </header>

    <section class="panel table-panel">
      <div class="table-toolbar">
        <div class="toolbar-left">
          <span class="panel-title">系统操作日志</span>
          <span class="count-pill">{{ syslogList ? syslogList.length : 0 }}</span>
        </div>
        <div class="toolbar-right">
          <span class="p-input-icon-left">
            <i class="pi pi-search"/>
            <InputText v-model="username" placeholder="操作人" @keyup.enter="queryByCondition"/>
          </span>
          <span class="p-input-icon-left">
            <i class="pi pi-search"/>
            <InputText v-model="operation" placeholder="操作功能" @keyup.enter="queryByCondition"/>
          </span>
          <Button label="查询" icon="pi pi-search" class="p-button-secondary p-button-sm" @click="queryByCondition"/>
        </div>
      </div>

      <DataTable ref="syslogTable" :value="syslogList" :paginator="true" :rows="10"
                 dataKey="LogId" :rowHover="true"
                 :loading="loading"
                 paginatorTemplate="FirstPageLink PrevPageLink PageLinks NextPageLink LastPageLink CurrentPageReport RowsPerPageDropdown"
                 :rowsPerPageOptions="[10,25,50]"
                 currentPageReportTemplate="第 {first}–{last} 条 / 共 {totalRecords} 条"
                 v-model:selection="selectedLogIds" selectionMode="multiple">
        <template #empty>
          无数据
        </template>
        <template #loading>
          正在加载数据，请稍等...
        </template>

        <Column selectionMode="multiple" headerStyle="width: 3em"></Column>
        <Column field="LogId" header="日志ID" :sortable="true" sortField="LogId">
          <template #body="logData">
            <span class="mono">{{ logData.data.LogId }}</span>
          </template>
        </Column>
        <Column field="Username" header="操作人" :sortable="true" sortField="Username"/>
        <Column field="OpClient" header="客户端" :sortable="true" sortField="OpClient">
          <template #body="logData">
            <span class="mono">{{ logData.data.OpClient }}</span>
          </template>
        </Column>
        <Column field="Operation" header="操作功能" :sortable="true" sortField="Operation">
          <template #body="logData">
            <span class="mono">{{ logData.data.Operation }}</span>
          </template>
        </Column>
        <Column field="OpTime" header="操作时间" :sortable="true" sortField="OpTime">
          <template #body="logData">
            <span class="mono">{{ this.formatDate(logData.data.OpTime) }}</span>
          </template>
        </Column>
        <Column field="OpResult" header="操作结果" :sortable="true" sortField="OpResult">
          <template #body="logData">
            <span class="badge" :class="logData.data.OpResult === 'SUCCESS' ? 'badge-ok' : 'badge-danger'">
              {{ logData.data.OpResult === "SUCCESS" ? "成功" : (logData.data.OpResult === "FAILED" ? "失败" : logData.data.OpResult) }}
            </span>
          </template>
        </Column>
        <Column field="Description" header="描述" :sortable="true" sortField="Description"/>
      </DataTable>
    </section>

    <Dialog v-model:visible="isDeleteInputDialogOpen" :style="{width: '420px'}" header="确认" :modal="true">
      <div class="confirmation-content">
        <i class="pi pi-exclamation-triangle p-mr-3" style="font-size: 2rem"/>
        <span v-if="selectedLogIds">你确认要删除这些日志吗?</span>
        <span v-if="!selectedLogIds">请先选择要删除的日志！</span>
      </div>
      <template #footer>
        <Button label="否" icon="pi pi-times" class="p-button-text" @click="isDeleteInputDialogOpen = false"/>
        <Button label="是" icon="pi pi-check" class="p-button-danger" @click="deleteSyslog"/>
      </template>
    </Dialog>
    <Dialog v-model:visible="tipDisplay" header="系统日志管理提示">{{ tipMessage }}</Dialog>
  </div>
</template>

<script>
import SyslogService from '../api/sys_log.ts';

export default {
  name: "syslog",
  data() {
    return {
      username: "",
      operation: "",
      selectedLogIds: null,
      syslogList: null,
      loading: true,
      tipDisplay: false,
      tipMessage: "",
      isDeleteInputDialogOpen: false,
    }
  },
  syslogService: null,
  created() {
    this.syslogService = new SyslogService();
  },
  mounted() {
    this.syslogService.getSyslogList("", "", 1000, 0).then(data => this.syslogList = data);
    this.loading = false;
  },
  methods: {
    openDeleteSyslogDialog() {
      this.isDeleteInputDialogOpen = true;
    },

    queryByCondition() {
      this.syslogService.getSyslogList(this.username, this.operation, 1000, 0).then(data => this.syslogList = data);
    },

    async deleteSyslog() {
      this.isDeleteInputDialogOpen = false
      if (!this.selectedLogIds || this.selectedLogIds.length === 0) {
        return
      }
      let res = await this.syslogService.deleteSyslog(this.selectedLogIds)
      if ((typeof res == "string") && (res.indexOf("err:") === 0)) {
        this.tipDisplay = true;
        this.tipMessage = "删除失败！";
      } else {
        location.reload()
      }
    },

    formatDate(time) {
      let date = new Date(time)
      let year = date.getFullYear()
      let month = date.getMonth() + 1 //月份是从0开始的
      let day = date.getDate()
      let pad = (value) => String(value).padStart(2, "0")
      return year + '-' + pad(month) + '-' + pad(day) + " " + pad(date.getHours()) + ":" + pad(date.getMinutes()) + ":" + pad(date.getSeconds())
    }
  }
}
</script>
