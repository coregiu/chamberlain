<template>
  <div class="page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">WORKBENCH · TASKS</span>
        <h1 class="page-title">我的待办</h1>
        <p class="page-desc">按时间、优先级与状态跟踪任务进度，保持工作节奏清晰可控。</p>
      </div>
      <div class="page-actions">
        <Button label="添加待办" icon="pi pi-plus" @click="addNotebookDialog"/>
        <Button label="导出" icon="pi pi-download" class="p-button-secondary" @click="exportCSV($event)"/>
      </div>
    </header>

    <section class="panel table-panel">
      <div class="table-toolbar">
        <div class="toolbar-left">
          <span class="panel-title">待办列表</span>
          <span class="count-pill">{{ notebookList ? notebookList.length : 0 }}</span>
        </div>
        <div class="toolbar-right">
          <span class="toolbar-label">筛选</span>
          <Dropdown v-model="currentQueryObject" :options="queryOptions" optionLabel="name"
                    :placeholder="currentQueryObject.code" @change="changeQuery"/>
        </div>
      </div>

      <DataTable ref="notebookTable" :value="notebookList" :paginator="true" :rows="10"
                 dataKey="NoteId" :rowHover="true"
                 :loading="loading"
                 paginatorTemplate="FirstPageLink PrevPageLink PageLinks NextPageLink LastPageLink CurrentPageReport RowsPerPageDropdown"
                 :rowsPerPageOptions="[10,25,50]"
                 currentPageReportTemplate="第 {first}–{last} 条 / 共 {totalRecords} 条">
        <template #empty>
          无数据
        </template>
        <template #loading>
          正在加载数据，请稍等...
        </template>

        <Column header="任务时间" field="NoteTime" :sortable="true" sortField="NoteTime">
          <template #body="noteData">
            <span class="mono">{{ this.selfFormat.formatDate(noteData.data.NoteTime) }}</span>
          </template>
        </Column>
        <Column field="Content" header="内容" :sortable="true" sortField="Content">
          <template #body="notebookInfo">
            <span :title="notebookInfo.data.Content">{{ notebookInfo.data.Content && notebookInfo.data.Content.length > 40 ? notebookInfo.data.Content.substring(0, 40) + " ..." : notebookInfo.data.Content }}</span>
          </template>
        </Column>
        <Column field="Level" header="级别" :sortable="true" sortField="Level">
          <template #body="noteData">
            <span class="badge badge-danger" v-if="noteData.data.Level === 'H'">高</span>
            <span class="badge badge-warn" v-if="noteData.data.Level === 'M'">中</span>
            <span class="badge badge-cyan" v-if="noteData.data.Level === 'L'">低</span>
          </template>
        </Column>
        <Column field="Status" header="状态" :sortable="true" sortField="Status">
          <template #body="noteData">
            <span class="badge badge-warn" v-if="noteData.data.Status === 'NEW'">未启动</span>
            <span class="badge badge-cyan" v-if="noteData.data.Status === 'DOING'">进行中</span>
            <span class="badge badge-ok" v-if="noteData.data.Status === 'CLOSED'">已完成</span>
          </template>
        </Column>
        <Column field="FinishTime" header="计划完成时间" :sortable="true" sortField="FinishTime">
          <template #body="noteData">
            <span class="mono text-danger" v-if="!this.compareTodayTime(noteData.data.FinishTime, noteData.data.Status)">
              {{ this.selfFormat.formatDate(noteData.data.FinishTime) }}
            </span>
            <span class="mono" v-if="this.compareTodayTime(noteData.data.FinishTime, noteData.data.Status)">
              {{ this.selfFormat.formatDate(noteData.data.FinishTime) }}
            </span>
          </template>
        </Column>
        <Column field="Owner" header="责任人" :sortable="true" sortField="Owner"/>
        <Column field="RealFinishTime" header="实际完成时间" :sortable="true" sortField="RealFinishTime">
          <template #body="noteData">
            <span class="mono">{{ noteData.data.Status === 'CLOSED' ? this.selfFormat.formatDate(noteData.data.RealFinishTime) : "" }}</span>
          </template>
        </Column>
        <Column header="操作" headerStyle="width: 8rem; text-align: center" bodyStyle="text-align: center; overflow: visible">
          <template #body="notebookInfo">
            <Button type="button" icon="pi pi-pencil" class="p-button-secondary p-button-sm" title="修改"
                    @click="openUpdateNotebookDialog(notebookInfo)"/>
            <Button type="button" icon="pi pi-trash" class="p-button-danger p-button-sm" title="删除"
                    @click="openDeleteNotebookDialog(notebookInfo)"/>
          </template>
        </Column>
      </DataTable>
    </section>

    <Dialog v-model:visible="isNewNotebookDialogOpen" :style="{width: '560px'}" header="待办信息" :modal="true"
            class="p-fluid">
      <div class="p-field">
        <label for="Description">待办内容:</label>
        <Textarea id="Description" v-model.trim="notebookInfo.Content" rows="6" cols="60"
                  :class="{'p-invalid': submitted && !notebookInfo.Content}"/>
        <small class="p-invalid" v-if="submitted && !notebookInfo.Content">**待办内容必须填写**</small>
      </div>
      <div class="p-field">
        <label class="p-mb-3">优先级:</label>
        <div class="p-formgrid p-grid">
          <div class="p-field-radiobutton p-col-6">
            <RadioButton id="category1" name="category" value="H" v-model="notebookInfo.Level"
                         :class="{'p-invalid': submitted && !notebookInfo.Level}"/>
            <label for="category1">高</label>
            <RadioButton id="category2" name="category" value="M" v-model="notebookInfo.Level"
                         :class="{'p-invalid': submitted && !notebookInfo.Level}"/>
            <label for="category2">中</label>
            <RadioButton id="category3" name="category" value="L" v-model="notebookInfo.Level"
                         :class="{'p-invalid': submitted && !notebookInfo.Level}"/>
            <label for="category3">低</label>
          </div>
          <small class="p-invalid" v-if="submitted && !notebookInfo.Level">**优先级必须填写**</small>
        </div>
      </div>
      <div class="p-field">
        <label for="NoteId">计划完成时间: </label>
        <Calendar id="NoteId" v-model="notebookInfo.FinishTime" dateFormat="yy-mm-dd" showIcon
                  :class="{'p-invalid': submitted && !notebookInfo.FinishTime}"/>
        <small class="p-invalid" v-if="submitted && !notebookInfo.FinishTime">**计划完成时间必须填写**</small>
      </div>
      <div class="p-field">
        <label for="Owner">责任人:</label>
        <InputText id="Owner" v-model.trim="notebookInfo.Owner"/>
      </div>
      <div class="p-field" v-if="!isAddOperation">
        <label class="p-mb-3">当前状态:</label>
        <div class="p-formgrid p-grid">
          <div class="p-field-radiobutton p-col-6">
            <RadioButton id="todoStatus1" name="todoStatus" value="NEW" v-model="notebookInfo.Status"
                         :class="{'p-invalid': submitted && !notebookInfo.Status}"/>
            <label for="todoStatus1">未启动</label>
            <RadioButton id="todoStatus2" name="todoStatus" value="DOING" v-model="notebookInfo.Status"
                         :class="{'p-invalid': submitted && !notebookInfo.Status}"/>
            <label for="todoStatus2">进行中</label>
            <RadioButton id="todoStatus3" name="todoStatus" value="CLOSED" v-model="notebookInfo.Status"
                         :class="{'p-invalid': submitted && !notebookInfo.Status}"/>
            <label for="todoStatus3">已完成</label>
          </div>
          <small class="p-invalid" v-if="submitted && !notebookInfo.Level">**优先级必须填写**</small>
        </div>
      </div>
      <template #footer>
        <Button label="取消" icon="pi pi-times" class="p-button-text" @click="hideDialog"/>
        <Button label="保存" icon="pi pi-check" @click="saveNotebook"/>
      </template>
    </Dialog>

    <Dialog v-model:visible="isDeleteNotebookDialogOpen" :style="{width: '420px'}" header="确认" :modal="true">
      <div class="confirmation-content">
        <i class="pi pi-exclamation-triangle p-mr-3" style="font-size: 2rem"/>
        <span v-if="notebookInfo">你确认要删除吗?</span>
      </div>
      <template #footer>
        <Button label="否" icon="pi pi-times" class="p-button-text" @click="isDeleteNotebookDialogOpen = false"/>
        <Button label="是" icon="pi pi-check" class="p-button-danger" @click="deleteNotebook"/>
      </template>
    </Dialog>

    <Dialog v-model:visible="tipDisplay" header="事务跟踪提示">{{ tipMessage }}</Dialog>
  </div>
</template>

<script>
import NotebookService from '../api/notebook.ts';
import SelfFormat from "../util/format_util.ts"
import Uuid from "../util/uuid.ts"

export default {
  name: "notebook",
  data() {
    return {
      currentQueryObject: {"name": "全部", "code": "all"},
      queryOptions: [{"name": "全部", "code": "all"},
        {"name": "今日待办", "code": "today"},
        {"name": "未完成", "code": "unfin"},
        {"name": "今日未完", "code": "tounfin"}],
      notebookList: null,
      loading: true,
      notebookInfo: null,
      isNewNotebookDialogOpen: false,
      submitted: false,
      tipDisplay: false,
      tipMessage: "",
      isDeleteNotebookDialogOpen: false,
      isAddOperation: true
    }
  },
  notebookService: null,
  selfFormat: null,
  uuid: null,
  created() {
    this.notebookService = new NotebookService();
    this.selfFormat = new SelfFormat();
    this.uuid = new Uuid();
  },
  mounted() {
    this.notebookService.getNotebookList("", "", 10000, 0).then(data => this.notebookList = data);
    this.loading = false;
  },
  methods: {
    addNotebookDialog() {
      let today = new Date()
      today.setHours(0)
      today.setMinutes(0)
      today.setSeconds(0)
      this.notebookInfo = {"Level": "H", "FinishTime": today}
      this.submitted = false;
      this.isNewNotebookDialogOpen = true;
      this.isAddOperation = true;
    },

    hideDialog() {
      this.isNewNotebookDialogOpen = false;
      this.submitted = false;
    },

    async saveNotebook() {
      this.submitted = true;
      if (this.isAddOperation) {
        this.notebookInfo.NoteId = this.uuid.getUuid()
        this.notebookInfo.NoteTime = new Date()
        this.notebookInfo.Status = "NEW"
        this.notebookInfo.RealFinishTime = new Date(this.notebookInfo.FinishTime.getFullYear() + 1, this.notebookInfo.FinishTime.getMonth() + 1, this.notebookInfo.FinishTime.getDate(), 0, 0, 0)
      }

      if (!this.notebookInfo.Content
          || !this.notebookInfo.FinishTime
          || !this.notebookInfo.Level) {
        return
      }

      if (this.notebookInfo.Status === "CLOSED") {
        this.notebookInfo.RealFinishTime = new Date()
      }

      let res = ""
      if (this.isAddOperation) {
        res = await this.notebookService.addNotebook(this.notebookInfo);
      } else {
        res = await this.notebookService.updateNotebook(this.notebookInfo)
      }

      if ((typeof res == "string") && (res.indexOf("err:") === 0)) {
        this.tipDisplay = true;
        this.tipMessage = "操作失败，请检查输入信息！";
      } else {
        location.reload()
      }
    },

    openDeleteNotebookDialog(notebookInfo) {
      this.notebookInfo = notebookInfo.data;
      this.isDeleteNotebookDialogOpen = true;
    },
    async deleteNotebook() {
      this.isDeleteNotebookDialogOpen = false;
      let res = await this.notebookService.deleteNotebook(this.notebookInfo)
      if ((typeof res == "string") && (res.indexOf("err:") === 0)) {
        this.tipDisplay = true;
        this.tipMessage = "删除失败！";
      } else {
        this.notebookList = this.notebookList.filter(val => val.NoteId !== this.notebookInfo.NoteId);
        this.notebookInfo = {};
      }
    },

    openUpdateNotebookDialog(notebookInfo) {
      this.isAddOperation = false
      this.notebookInfo = {...notebookInfo.data};
      this.submitted = false;
      this.isNewNotebookDialogOpen = true;
    },

    exportCSV() {
      this.$refs.notebookTable.exportCSV();
    },

    compareTodayTime(time, status) {
      if (status === 'CLOSED') {
        return true
      }
      let compareDate = new Date(time)
      return Date.parse(compareDate) - Date.parse(new Date()) >= 0
    },

    changeQuery() {
      if (this.currentQueryObject.code === 'today') {
        let today = new Date()
        let todayTime = today.getFullYear() * 10000 + (today.getMonth() + 1) * 100 + today.getDate()
        this.notebookService.getNotebookList(todayTime, "", 10000, 0).then(data => this.notebookList = data);
      } else if (this.currentQueryObject.code === 'unfin') {
        this.notebookService.getNotebookList("", "NEW,DOING", 10000, 0).then(data => this.notebookList = data);
      } else if (this.currentQueryObject.code === 'tounfin') {
        let today = new Date()
        let todayTime = today.getFullYear() * 10000 + (today.getMonth() + 1) * 100 + today.getDate()
        this.notebookService.getNotebookList(todayTime, "NEW,DOING", 10000, 0).then(data => this.notebookList = data);
      } else {
        this.notebookService.getNotebookList("", "", 10000, 0).then(data => this.notebookList = data);
      }
    }
  }
}
</script>
