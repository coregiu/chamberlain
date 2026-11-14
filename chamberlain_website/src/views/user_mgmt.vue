<template>
  <div class="page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">SYSTEM · USERS</span>
        <h1 class="page-title">用户管理</h1>
        <p class="page-desc">维护系统账号、角色与登录密码，控制访问权限边界。</p>
      </div>
      <div class="page-actions">
        <Button label="添加用户" icon="pi pi-user-plus" @click="addUserDialog"/>
      </div>
    </header>

    <section class="panel table-panel">
      <div class="table-toolbar">
        <div class="toolbar-left">
          <span class="panel-title">用户列表</span>
          <span class="count-pill">{{ userInfoList ? userInfoList.length : 0 }}</span>
        </div>
        <div class="toolbar-right">
          <span class="p-input-icon-left">
            <i class="pi pi-search"/>
            <InputText v-model="filters['global'].value" placeholder="全局检索"/>
          </span>
        </div>
      </div>

      <DataTable :value="userInfoList" :paginator="true" :rows="10"
                 dataKey="Username" :rowHover="true" :filters="filters"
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

        <Column field="Username" header="用户名" :sortable="true" sortField="Username"/>
        <Column field="Role" header="角色" :sortable="true" sortField="Role">
          <template #body="userInfo">
            <span class="badge" :class="userInfo.data.Role === 'admin' ? 'badge-cyan' : 'badge-muted'">
              {{ userInfo.data.Role === "admin" ? "管理员" : "普通用户" }}
            </span>
          </template>
        </Column>
        <Column header="操作" headerStyle="width: 8rem; text-align: center" bodyStyle="text-align: center; overflow: visible">
          <template #body="userInfo">
            <Button type="button" icon="pi pi-pencil" class="p-button-secondary p-button-sm" title="修改"
                    @click="openUpdateUserDialog(userInfo)"/>
            <Button type="button" icon="pi pi-trash" class="p-button-danger p-button-sm" title="删除"
                    @click="openDeleteUserDialog(userInfo)"/>
          </template>
        </Column>
      </DataTable>
    </section>

    <Dialog v-model:visible="isNewUserDialogOpen" :style="{width: '520px'}" header="用户信息" :modal="true" class="p-fluid">
      <div class="p-field">
        <label for="Username">用户名: <span class="p-invalid" v-if="!isAddOperation">{{userInfo.Username}}</span></label>
        <InputText id="Username" v-model.trim="userInfo.Username" required="true" autofocus
                   :class="{'p-invalid': submitted && !userInfo.Username}" v-if="isAddOperation"/>
        <small class="p-invalid" v-if="submitted && !userInfo.Username">**名称必须填写**</small>
      </div>

      <div class="p-field">
        <label class="p-mb-3">角色:</label>
        <div class="p-formgrid p-grid">
          <div class="p-field-radiobutton p-col-6">
            <RadioButton id="category1" name="category" value="admin" v-model="userInfo.Role" :class="{'p-invalid': submitted && !userInfo.Role}"/>
            <label for="category1">管理员</label>
            <RadioButton id="category2" name="category" value="user" v-model="userInfo.Role" :class="{'p-invalid': submitted && !userInfo.Role}"/>
            <label for="category2">普通用户</label>
          </div>
        </div>
        <small class="p-invalid" v-if="submitted && !userInfo.Role">**角色必须填写**</small>
      </div>

      <div class="p-field">
        <label for="Password">密码:</label>
        <InputText type="password" id="Password" v-model.trim="userInfo.Password" required="true" autofocus
                   :class="{'p-invalid': submitted && !userInfo.Password}"/>
        <small class="p-invalid" v-if="submitted && !userInfo.Password">**密码必须填写**</small>
      </div>

      <div class="p-field">
        <label for="CPassword">确认密码:</label>
        <InputText type="password" id="CPassword" v-model.trim="cPassword" required="true" autofocus
                   :class="{'p-invalid': submitted && userInfo.Password !== cPassword}"/>
        <small class="p-invalid" v-if="submitted && userInfo.Password !== cPassword">**两次密码输入不一致**</small>
      </div>
      <template #footer>
        <Button label="取消" icon="pi pi-times" class="p-button-text" @click="hideDialog"/>
        <Button label="保存" icon="pi pi-check" @click="saveUser"/>
      </template>
    </Dialog>

    <Dialog v-model:visible="isDeleteUserDialogOpen" :style="{width: '420px'}" header="确认" :modal="true">
      <div class="confirmation-content">
        <i class="pi pi-exclamation-triangle p-mr-3" style="font-size: 2rem"/>
        <span v-if="userInfo">你确认要删除 <b>{{ userInfo.Username }}</b>?</span>
      </div>
      <template #footer>
        <Button label="否" icon="pi pi-times" class="p-button-text" @click="isDeleteUserDialogOpen = false"/>
        <Button label="是" icon="pi pi-check" class="p-button-danger" @click="deleteUser"/>
      </template>
    </Dialog>
    <Dialog v-model:visible="tipDisplay" header="用户管理提示">{{ tipMessage }}</Dialog>
  </div>
</template>

<script>
import UserService from '../api/user_mgmt.ts';

export default {
  data() {
    return {
      userInfoList: null,
      loading: true,
      filters: {global: {value: null, matchMode: "contains"}},
      userInfo: {},
      cPassword: "",
      isNewUserDialogOpen: false,
      submitted: false,
      tipDisplay: false,
      tipMessage: "",
      isDeleteUserDialogOpen: false,
      isAddOperation: true
    }
  },
  userService: null,
  created() {
    this.userService = new UserService();
  },
  mounted() {
    this.userService.getUserList("", 100, 0).then(data => this.userInfoList = data);
    this.loading = false;
  },
  methods: {
    addUserDialog() {
      this.userInfo = {"Role": "user"};
      this.submitted = false;
      this.isNewUserDialogOpen = true;
      this.isAddOperation = true;
    },
    hideDialog() {
      this.isNewUserDialogOpen = false;
      this.submitted = false;
    },
    async saveUser() {
      this.submitted = true;
      if (this.userInfo.Username && this.userInfo.Role && this.cPassword !== "" && this.userInfo.Password === this.cPassword) {
        let res = ""
        if (this.isAddOperation) {
          res = await this.userService.addUser(this.userInfo);
        } else {
          res = await this.userService.updateUser(this.userInfo)
        }

        if ((typeof res == "string") && (res.indexOf("err:") === 0)) {
          this.tipDisplay = true;
          this.tipMessage = "操作失败，请检查输入信息！";
        } else {
          this.isNewUserDialogOpen = false;
          if (!this.isAddOperation) {
            this.userInfoList = this.userInfoList.filter(val => val.Username !== this.userInfo.Username);
          }
          this.userInfoList.push(this.userInfo)
          this.userInfoList.sort(function(a, b){return a.Username.localeCompare(b.Username)})
          this.userInfo = {};
          this.cPassword = "";
        }
      }
    },

    openDeleteUserDialog(userInfo) {
      this.userInfo = userInfo.data;
      this.isDeleteUserDialogOpen = true;
    },
    async deleteUser() {
      this.isDeleteUserDialogOpen = false;
      let res = await this.userService.deleteUser(this.userInfo)
      if ((typeof res == "string") && (res.indexOf("err:") === 0)) {
        this.tipDisplay = true;
        this.tipMessage = "删除失败！";
      } else {
        this.userInfoList = this.userInfoList.filter(val => val.Username !== this.userInfo.Username);
        this.userInfo = {};
      }
    },

    openUpdateUserDialog(userInfo) {
      this.isAddOperation = false
      this.userInfo = {...userInfo.data};
      this.submitted = false;
      this.isNewUserDialogOpen = true;
    }
  }
}
</script>
